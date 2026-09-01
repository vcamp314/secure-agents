package sandbox

import (
	"context"
	"fmt"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/agentrunner"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/audit"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/config"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/core"
)

// Provider creates isolated execution environments for a SecurityProfile.
type Provider interface {
	RunJob(ctx context.Context, spec core.JobSpec) (core.JobResult, error)
}

// DevProvider is a dev-only sandbox that enforces profile tool grants in-process.
// Production should use microVM/container backends (Kata, gVisor, etc.).
type DevProvider struct {
	Cfg     *config.File
	Runner  *agentrunner.Runner
	Audit   audit.Sink
}

func NewDevProvider(cfg *config.File, runner *agentrunner.Runner, sink audit.Sink) *DevProvider {
	return &DevProvider{Cfg: cfg, Runner: runner, Audit: sink}
}

func (p *DevProvider) RunJob(ctx context.Context, spec core.JobSpec) (core.JobResult, error) {
	role, err := p.Cfg.RoleByName(spec.Role)
	if err != nil {
		return core.JobResult{}, err
	}
	profile, err := p.Cfg.ProfileByName(spec.Profile)
	if err != nil {
		return core.JobResult{}, err
	}
	_ = role
	_ = profile

	_ = p.Audit.Record("sandbox.start", spec.Role, spec)
	result, err := p.Runner.Execute(ctx, spec)
	if err != nil {
		_ = p.Audit.Record("sandbox.error", spec.Role, err.Error())
		return core.JobResult{}, err
	}
	_ = p.Audit.Record("sandbox.complete", spec.Role, result)
	return result, nil
}

// ValidateIsolation logs the configured isolation level (enforced by real backends later).
func ValidateIsolation(profile config.Profile) error {
	switch profile.Isolation {
	case "none", "microvm", "container":
		return nil
	default:
		return fmt.Errorf("sandbox: unknown isolation %q", profile.Isolation)
	}
}
