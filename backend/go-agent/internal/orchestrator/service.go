package orchestrator

import (
	"context"
	"fmt"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/agentrunner"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/audit"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/config"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/core"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/policy"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/sandbox"
)

// ConfirmFunc is called before privileged actions; returns true if approved.
type ConfirmFunc func(desc string) bool

// Service is the trusted control-plane: routes, schedules jobs, drives confirmation.
type Service struct {
	Cfg      *config.File
	Policy   *policy.Engine
	Sandbox  sandbox.Provider
	Audit    audit.Sink
	Confirm  ConfirmFunc
}

// FlowResult is the outcome of an orchestrated request.
type FlowResult struct {
	Action       string           `json:"action"`
	Reply        string           `json:"reply"`
	Artifact     *core.ArtifactRef `json:"artifact,omitempty"`
	Confirmation *core.Confirmation `json:"confirmation,omitempty"`
	Jobs         []core.JobResult `json:"jobs,omitempty"`
}

// HandleEscalation runs the MVP trust-boundary flow for escalated user requests.
func (s *Service) HandleEscalation(ctx context.Context, message string) (FlowResult, error) {
	intent := core.ParseIntent(message)
	_ = s.Audit.Record("orchestrator.intent", "orchestrator", intent)

	var jobs []core.JobResult
	var artifact *core.ArtifactRef

	if intent.NeedsWebFetch {
		untrustedRole, err := s.Cfg.RoleByName("untrusted-worker")
		if err != nil {
			return FlowResult{}, err
		}
		spec := core.JobSpec{
			Role:    "untrusted-worker",
			Profile: untrustedRole.Profile,
			Tools:   []string{"web_fetch"},
			Input:   intent.Query,
		}
		if err := s.Policy.ValidateJobSpec(spec); err != nil {
			return FlowResult{}, err
		}
		result, err := s.Sandbox.RunJob(ctx, spec)
		if err != nil {
			return FlowResult{}, err
		}
		jobs = append(jobs, result)
		if failed, flow := failedJobResult(result, jobs, artifact, nil); failed {
			return flow, nil
		}
		if result.Artifact != nil {
			artifact = result.Artifact
			if !s.Policy.MayPassToControlPlane(*artifact) {
				return FlowResult{}, fmt.Errorf("orchestrator: invalid artifact for display")
			}
		}
	}

	if !intent.NeedsFileWrite {
		reply := "Orchestration complete."
		if artifact != nil {
			reply = fmt.Sprintf("Fetched summary (artifact %s): %s", artifact.ID, artifact.Summary)
		}
		return FlowResult{
			Action:   core.ActionOrchestrated,
			Reply:    reply,
			Artifact: artifact,
			Jobs:     jobs,
		}, nil
	}

	if artifact == nil {
		return FlowResult{}, fmt.Errorf("orchestrator: file write requires prior untrusted fetch artifact")
	}

	privRole, err := s.Cfg.RoleByName("privileged-worker")
	if err != nil {
		return FlowResult{}, err
	}
	needsConfirm, err := s.Policy.NeedsConfirmation(privRole.Profile, "fs_write")
	if err != nil {
		return FlowResult{}, err
	}

	desc := fmt.Sprintf("Write file %q with approved summary from artifact %s", intent.FilePath, artifact.ID)
	var confirmation *core.Confirmation
	if needsConfirm {
		approved := false
		if s.Confirm != nil {
			approved = s.Confirm(desc)
		}
		confirmation = &core.Confirmation{
			ID:          fmt.Sprintf("confirm-%s", artifact.ID),
			Action:      "fs_write",
			Description: desc,
			Approved:    approved,
		}
		_ = s.Audit.Record("orchestrator.confirmation", "orchestrator", confirmation)
		if !approved {
			return FlowResult{
				Action:       core.ActionConfirmationDenied,
				Reply:        "Privileged file write denied by user.",
				Artifact:     artifact,
				Confirmation: confirmation,
				Jobs:         jobs,
			}, nil
		}
	}

	sanitizedInput := agentrunner.BuildFSWriteInput(intent.FilePath, artifact.Summary)
	spec := core.JobSpec{
		Role:    "privileged-worker",
		Profile: privRole.Profile,
		Tools:   []string{"fs_write"},
		Input:   sanitizedInput,
		Metadata: map[string]string{
			"file_path":   intent.FilePath,
			"artifact_id": artifact.ID,
		},
	}
	if err := s.Policy.ValidateJobSpec(spec); err != nil {
		return FlowResult{}, err
	}
	privResult, err := s.Sandbox.RunJob(ctx, spec)
	if err != nil {
		return FlowResult{}, err
	}
	jobs = append(jobs, privResult)
	if failed, flow := failedJobResult(privResult, jobs, artifact, confirmation); failed {
		return flow, nil
	}

	reply := fmt.Sprintf("Saved summary to %s. %s", intent.FilePath, privResult.Output)
	return FlowResult{
		Action:       core.ActionOrchestrated,
		Reply:        reply,
		Artifact:     artifact,
		Confirmation: confirmation,
		Jobs:         jobs,
	}, nil
}

func failedJobResult(result core.JobResult, jobs []core.JobResult, artifact *core.ArtifactRef, confirmation *core.Confirmation) (bool, FlowResult) {
	if result.Success {
		return false, FlowResult{}
	}
	return true, failedJobResultFromJobs(jobs, artifact, confirmation)
}

func failedJobResultFromJobs(jobs []core.JobResult, artifact *core.ArtifactRef, confirmation *core.Confirmation) FlowResult {
	reply := "Orchestration failed."
	if len(jobs) > 0 {
		last := jobs[len(jobs)-1]
		if last.Error != "" {
			reply = fmt.Sprintf("Job failed: %s", last.Error)
		}
	}
	return FlowResult{
		Action:       core.ActionFailed,
		Reply:        reply,
		Artifact:     artifact,
		Confirmation: confirmation,
		Jobs:         jobs,
	}
}
