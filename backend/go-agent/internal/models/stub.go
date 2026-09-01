package models

import (
	"context"
	"fmt"
	"strings"
)

// Provider talks to an LLM with optional tool-calling fallback.
type Provider interface {
	Complete(ctx context.Context, prompt string, tools []string) (string, []SuggestedToolCall, error)
}

// SuggestedToolCall is a model-suggested tool invocation (fallback adapter output).
type SuggestedToolCall struct {
	Tool  string
	Input string
}

// StubProvider is a deterministic model for MVP tests without Ollama.
type StubProvider struct{}

func (s *StubProvider) Complete(ctx context.Context, prompt string, tools []string) (string, []SuggestedToolCall, error) {
	_ = ctx
	lower := strings.ToLower(prompt)
	for _, tool := range tools {
		switch tool {
		case "web_fetch":
			if strings.Contains(lower, "fetch") || strings.Contains(lower, "search") || strings.Contains(lower, "web") {
				return "", []SuggestedToolCall{{Tool: "web_fetch", Input: prompt}}, nil
			}
		case "fs_write":
			if strings.Contains(lower, "write") || strings.Contains(lower, "save") || strings.Contains(lower, "summary") {
				return "", []SuggestedToolCall{{Tool: "fs_write", Input: prompt}}, nil
			}
		}
	}
	return fmt.Sprintf("Stub model reply for: %s", truncate(prompt, 80)), nil, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
