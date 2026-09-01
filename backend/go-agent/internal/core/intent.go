package core

import (
	"regexp"
	"strings"
)

var (
	webKeywords   = []string{"search", "web", "look up", "lookup", "fetch"}
	writeKeywords = []string{"file", "write", "save"}
)

// ParseIntent extracts orchestration intent from a user message (stub NLP for MVP).
func ParseIntent(message string) Intent {
	lower := strings.ToLower(message)
	intent := Intent{
		FilePath: "summary.txt",
	}

	for _, kw := range webKeywords {
		if strings.Contains(lower, kw) {
			intent.NeedsWebFetch = true
			break
		}
	}
	for _, kw := range writeKeywords {
		if strings.Contains(lower, kw) {
			intent.NeedsFileWrite = true
			break
		}
	}

	intent.Query = extractQuery(message)
	if path := extractFilePath(message); path != "" {
		intent.FilePath = path
	}

	return intent
}

func extractQuery(message string) string {
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)look up\s+(.+?)\s+on the web`),
		regexp.MustCompile(`(?i)search(?:\s+the web)?\s+for\s+(.+)`),
		regexp.MustCompile(`(?i)fetch\s+(.+?)\s+from`),
	}
	for _, p := range patterns {
		if m := p.FindStringSubmatch(message); len(m) > 1 {
			return strings.TrimSpace(strings.TrimRight(m[1], ".!?"))
		}
	}
	return strings.TrimSpace(message)
}

func extractFilePath(message string) string {
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)(?:to|into)\s+([a-zA-Z0-9_./-]+\.(?:txt|md|json))`),
		regexp.MustCompile(`(?i)file\s+([a-zA-Z0-9_./-]+\.(?:txt|md|json))`),
	}
	for _, p := range patterns {
		if m := p.FindStringSubmatch(message); len(m) > 1 {
			return strings.TrimSpace(m[1])
		}
	}
	return ""
}

// NeedsEscalation returns true when the message should leave the chat role.
func NeedsEscalation(message string) bool {
	lower := strings.ToLower(message)
	for _, kw := range []string{"search", "web", "file", "write", "email", "calendar", "look up", "lookup", "save", "fetch"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
