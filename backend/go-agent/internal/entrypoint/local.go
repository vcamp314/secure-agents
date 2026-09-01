package entrypoint

import (
	"context"
	"path/filepath"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/agentrunner"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/artifacts"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/audit"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/config"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/features/chat"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/net"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/orchestrator"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/policy"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/sandbox"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/tools"
)

// LocalOptions configures the all-in-one local entrypoint.
type LocalOptions struct {
	ConfigPath string
	Workspace  string
	AuditPath  string
	Confirm    orchestrator.ConfirmFunc
}

// App wires shared services for local all-in-one deployment.
type App struct {
	Cfg          *config.File
	Chat         *chat.Service
	Orchestrator *orchestrator.Service
	Audit        audit.Sink
}

// NewLocal stands up chat + orchestrator + workers for a single process (MVP).
func NewLocal(opts LocalOptions) (*App, error) {
	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		return nil, err
	}

	workspace := opts.Workspace
	if workspace == "" {
		workspace = filepath.Join(".", "workspace")
	}

	var sink audit.Sink
	sink = audit.NewMemorySink()
	if opts.AuditPath != "" {
		sink = audit.NewFileSink(opts.AuditPath)
	}

	store := artifacts.NewMemoryStore()
	gateway := net.NewAllowlistGateway()

	untrustedProfile, _ := cfg.ProfileByName("untrusted-unprivileged")
	webFetch := &tools.WebFetch{Gateway: gateway, Egress: untrustedProfile.Egress, Store: store}
	fsRead := &tools.FSRead{Workspace: workspace}
	fsWrite := &tools.FSWrite{Workspace: workspace}
	reg := tools.NewRegistry(webFetch, fsRead, fsWrite, &tools.MemoryRead{}, &tools.Escalate{})

	runner := agentrunner.NewRunner(reg, store)
	sandboxProvider := sandbox.NewDevProvider(cfg, runner, sink)
	policyEngine := policy.NewEngine(cfg)

	orch := &orchestrator.Service{
		Cfg:     cfg,
		Policy:  policyEngine,
		Sandbox: sandboxProvider,
		Audit:   sink,
		Confirm: opts.Confirm,
	}

	chatSvc := chat.NewService(cfg, orch)

	return &App{
		Cfg:          cfg,
		Chat:         chatSvc,
		Orchestrator: orch,
		Audit:        sink,
	}, nil
}

// Handle processes a user message through chat (and orchestration when needed).
func (a *App) Handle(ctx context.Context, message string) (chat.Response, error) {
	return a.Chat.Handle(ctx, message)
}
