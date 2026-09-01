package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/agentrunner"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/artifacts"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/audit"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/config"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/core"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/net"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/policy"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/sandbox"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/tools"
)

func testService(t *testing.T, workspace string, confirm ConfirmFunc) *Service {
	t.Helper()
	cfgPath := filepath.Join("..", "..", "..", "..", "config", "roles.toml")
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	store := artifacts.NewMemoryStore()
	gateway := net.NewAllowlistGateway()
	untrustedProfile, _ := cfg.ProfileByName("untrusted-unprivileged")
	reg := tools.NewRegistry(
		&tools.WebFetch{Gateway: gateway, Egress: untrustedProfile.Egress, Store: store},
		&tools.FSWrite{Workspace: workspace},
	)
	runner := agentrunner.NewRunner(reg, store)
	sink := audit.NewMemorySink()
	provider := sandbox.NewDevProvider(cfg, runner, sink)
	return &Service{
		Cfg:     cfg,
		Policy:  policy.NewEngine(cfg),
		Sandbox: provider,
		Audit:   sink,
		Confirm: confirm,
	}
}

func TestHandleEscalationWebAndFileApproved(t *testing.T) {
	workspace := t.TempDir()
	svc := testService(t, workspace, func(string) bool { return true })

	msg := "look up secure agents on the web and save a summary to notes.txt"
	result, err := svc.HandleEscalation(context.Background(), msg)
	if err != nil {
		t.Fatalf("HandleEscalation: %v", err)
	}
	if result.Action != core.ActionOrchestrated {
		t.Fatalf("action = %q", result.Action)
	}
	if result.Artifact == nil {
		t.Fatal("expected artifact")
	}
	if len(result.Jobs) != 2 {
		t.Fatalf("jobs = %d, want 2", len(result.Jobs))
	}
	written, err := os.ReadFile(filepath.Join(workspace, "notes.txt"))
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if !contains(string(written), "secure agents") {
		t.Fatalf("file content = %q", string(written))
	}
}

func TestHandleEscalationConfirmationDenied(t *testing.T) {
	workspace := t.TempDir()
	svc := testService(t, workspace, func(string) bool { return false })

	msg := "look up secure agents on the web and save a summary to notes.txt"
	result, err := svc.HandleEscalation(context.Background(), msg)
	if err != nil {
		t.Fatalf("HandleEscalation: %v", err)
	}
	if result.Action != core.ActionConfirmationDenied {
		t.Fatalf("action = %q", result.Action)
	}
	if _, err := os.Stat(filepath.Join(workspace, "notes.txt")); !os.IsNotExist(err) {
		t.Fatal("file should not exist when confirmation denied")
	}
}

func TestHandleEscalationPrivilegedWriteFailure(t *testing.T) {
	workspace := t.TempDir()
	if err := os.Chmod(workspace, 0o555); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	svc := testService(t, workspace, func(string) bool { return true })

	msg := "look up secure agents on the web and save a summary to notes.txt"
	result, err := svc.HandleEscalation(context.Background(), msg)
	if err != nil {
		t.Fatalf("HandleEscalation: %v", err)
	}
	if result.Action != core.ActionFailed {
		t.Fatalf("action = %q, want failed", result.Action)
	}
	if len(result.Jobs) != 2 || result.Jobs[1].Success {
		t.Fatalf("expected failed privileged job, jobs=%+v", result.Jobs)
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && stringIndex(s, sub) >= 0)
}

func stringIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
