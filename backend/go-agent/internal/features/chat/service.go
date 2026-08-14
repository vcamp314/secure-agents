package chat

import (
	"strings"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/config"
)

// Response is the shared CLI JSON contract (same fields as the Rust twin).
type Response struct {
	Impl    string `json:"impl"`
	Role    string `json:"role"`
	Profile string `json:"profile"`
	Action  string `json:"action"`
	Reply   string `json:"reply"`
}

// Handle applies the stub chat policy: answer from memory-like path, or escalate.
func Handle(cfg *config.File, message string) (Response, error) {
	role, err := cfg.ChatRole()
	if err != nil {
		return Response{}, err
	}
	action := "answer"
	reply := "Stub chat reply: handled without tools."
	if needsEscalation(message) {
		action = "escalate"
		reply = "Stub chat ack: looking that up via orchestration."
	}
	return Response{
		Impl:    "go",
		Role:    "chat",
		Profile: role.Profile,
		Action:  action,
		Reply:   reply,
	}, nil
}

func needsEscalation(message string) bool {
	lower := strings.ToLower(message)
	for _, kw := range []string{"search", "web", "file", "write", "email", "calendar"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
