package chat

import (
	"context"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/config"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/core"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/orchestrator"
)

// Response is the shared CLI JSON contract (same fields as the Rust twin).
type Response struct {
	Impl         string              `json:"impl"`
	Role         string              `json:"role"`
	Profile      string              `json:"profile"`
	Action       string              `json:"action"`
	Reply        string              `json:"reply"`
	Artifact     *core.ArtifactRef   `json:"artifact,omitempty"`
	Confirmation *core.Confirmation  `json:"confirmation,omitempty"`
	Jobs         []core.JobResult    `json:"jobs,omitempty"`
}

// Orchestrator handles escalated requests (optional for stub-only mode).
type Orchestrator interface {
	HandleEscalation(ctx context.Context, message string) (orchestrator.FlowResult, error)
}

// Service applies chat policy and delegates escalation to orchestration.
type Service struct {
	cfg  *config.File
	orch Orchestrator
}

func NewService(cfg *config.File, orch Orchestrator) *Service {
	return &Service{cfg: cfg, orch: orch}
}

// Handle applies chat policy: answer from memory-like path, or escalate.
func (s *Service) Handle(ctx context.Context, message string) (Response, error) {
	role, err := s.cfg.ChatRole()
	if err != nil {
		return Response{}, err
	}

	if !core.NeedsEscalation(message) {
		return Response{
			Impl:    "go",
			Role:    "chat",
			Profile: role.Profile,
			Action:  core.ActionAnswer,
			Reply:   "Stub chat reply: handled without tools.",
		}, nil
	}

	if s.orch == nil {
		return Response{
			Impl:    "go",
			Role:    "chat",
			Profile: role.Profile,
			Action:  core.ActionEscalate,
			Reply:   "Stub chat ack: looking that up via orchestration.",
		}, nil
	}

	flow, err := s.orch.HandleEscalation(ctx, message)
	if err != nil {
		return Response{}, err
	}

	return Response{
		Impl:         "go",
		Role:         "chat",
		Profile:      role.Profile,
		Action:       flow.Action,
		Reply:        flow.Reply,
		Artifact:     flow.Artifact,
		Confirmation: flow.Confirmation,
		Jobs:         flow.Jobs,
	}, nil
}

// Handle is a package-level helper for tests without orchestrator wiring.
func Handle(cfg *config.File, message string) (Response, error) {
	return NewService(cfg, nil).Handle(context.Background(), message)
}
