package core

import "time"

// Action names used in the CLI JSON contract and orchestration flow.
const (
	ActionAnswer              = "answer"
	ActionEscalate            = "escalate"
	ActionOrchestrated        = "orchestrated"
	ActionConfirmationNeeded  = "confirmation_needed"
	ActionConfirmationDenied  = "confirmation_denied"
	ActionFailed              = "failed"
)

// MessageKind classifies structured inter-role messages.
type MessageKind string

const (
	MessageKindUserRequest   MessageKind = "user_request"
	MessageKindEscalation    MessageKind = "escalation"
	MessageKindJobResult     MessageKind = "job_result"
	MessageKindArtifact      MessageKind = "artifact"
	MessageKindConfirmation  MessageKind = "confirmation"
	MessageKindAudit         MessageKind = "audit"
)

// Message is a schema-validated, structured unit passed between roles.
type Message struct {
	ID        string      `json:"id"`
	Kind      MessageKind `json:"kind"`
	FromRole  string      `json:"from_role"`
	ToRole    string      `json:"to_role"`
	Payload   Payload     `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
}

// Payload holds typed message content.
type Payload struct {
	Text         string       `json:"text,omitempty"`
	JobSpec      *JobSpec     `json:"job_spec,omitempty"`
	Result       *JobResult   `json:"result,omitempty"`
	Artifact     *ArtifactRef `json:"artifact,omitempty"`
	Confirmation *Confirmation `json:"confirmation,omitempty"`
}

// JobSpec describes work for a disposable agent instance.
type JobSpec struct {
	ID       string            `json:"id"`
	Role     string            `json:"role"`
	Profile  string            `json:"profile"`
	Tools    []string          `json:"tools"`
	Input    string            `json:"input"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// JobResult is emitted by agent-runner after executing a JobSpec.
type JobResult struct {
	JobID      string       `json:"job_id"`
	Success    bool         `json:"success"`
	Output     string       `json:"output,omitempty"`
	Error      string       `json:"error,omitempty"`
	Artifact   *ArtifactRef `json:"artifact,omitempty"`
	ToolCalls  []ToolCall   `json:"tool_calls,omitempty"`
}

// ToolCall records a single tool invocation during a job.
type ToolCall struct {
	Tool   string `json:"tool"`
	Input  string `json:"input"`
	Output string `json:"output"`
}

// ArtifactRef exposes only ID and safe summary — never raw untrusted bytes to control plane.
type ArtifactRef struct {
	ID      string `json:"id"`
	Summary string `json:"summary"`
	Kind    string `json:"kind"`
}

// Confirmation describes a human approval gate for privileged actions.
type Confirmation struct {
	ID          string `json:"id"`
	Action      string `json:"action"`
	Description string `json:"description"`
	Approved    bool   `json:"approved"`
}

// Intent is a parsed user request used by the orchestrator (stub NLP for MVP).
type Intent struct {
	NeedsWebFetch bool   `json:"needs_web_fetch"`
	NeedsFileWrite bool  `json:"needs_file_write"`
	Query         string `json:"query"`
	FilePath      string `json:"file_path"`
}
