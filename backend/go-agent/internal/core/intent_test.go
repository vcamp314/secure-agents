package core

import (
	"strings"
	"testing"
)

func TestParseIntentWebAndFile(t *testing.T) {
	intent := ParseIntent("look up secure agents on the web and save a summary to notes.txt")
	if !intent.NeedsWebFetch {
		t.Fatal("expected NeedsWebFetch")
	}
	if !intent.NeedsFileWrite {
		t.Fatal("expected NeedsFileWrite")
	}
	if intent.FilePath != "notes.txt" {
		t.Fatalf("FilePath = %q, want notes.txt", intent.FilePath)
	}
	if !strings.Contains(intent.Query, "secure agents") {
		t.Fatalf("Query = %q", intent.Query)
	}
}

func TestNeedsEscalation(t *testing.T) {
	if NeedsEscalation("hello there") {
		t.Fatal("hello should not escalate")
	}
	if !NeedsEscalation("please search the web") {
		t.Fatal("search should escalate")
	}
}
