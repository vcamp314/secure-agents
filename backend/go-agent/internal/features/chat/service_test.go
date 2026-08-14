package chat

import (
	"testing"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/config"
)

func TestHandleAnswerVsEscalate(t *testing.T) {
	cfg := &config.File{
		Profile: map[string]config.Profile{
			"no-privilege": {Isolation: "none", AllowedTools: []string{"memory_read", "escalate"}},
		},
		Role: map[string]config.Role{
			"chat": {Profile: "no-privilege", Tools: []string{"memory_read", "escalate"}},
		},
	}

	ans, err := Handle(cfg, "hello there")
	if err != nil {
		t.Fatal(err)
	}
	if ans.Action != "answer" || ans.Impl != "go" || ans.Role != "chat" {
		t.Fatalf("unexpected answer response: %+v", ans)
	}

	esc, err := Handle(cfg, "please search the web for X")
	if err != nil {
		t.Fatal(err)
	}
	if esc.Action != "escalate" {
		t.Fatalf("action = %q, want escalate", esc.Action)
	}
}
