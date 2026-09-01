package policy

import (
	"testing"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/config"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/core"
)

func TestValidateJobSpecGrants(t *testing.T) {
	cfg := &config.File{
		Profile: map[string]config.Profile{
			"untrusted-unprivileged": {AllowedTools: []string{"web_fetch"}},
		},
		Role: map[string]config.Role{
			"untrusted-worker": {Profile: "untrusted-unprivileged", Tools: []string{"web_fetch"}},
		},
	}
	engine := NewEngine(cfg)
	spec := core.JobSpec{
		Role:    "untrusted-worker",
		Profile: "untrusted-unprivileged",
		Tools:   []string{"web_fetch"},
		Input:   "test",
	}
	if err := engine.ValidateJobSpec(spec); err != nil {
		t.Fatalf("ValidateJobSpec: %v", err)
	}
	spec.Tools = []string{"fs_write"}
	if err := engine.ValidateJobSpec(spec); err == nil {
		t.Fatal("expected policy error for fs_write on untrusted worker")
	}
}
