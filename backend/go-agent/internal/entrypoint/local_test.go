package entrypoint

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalEndToEnd(t *testing.T) {
	workspace := t.TempDir()
	cfgPath := filepath.Join("..", "..", "..", "..", "config", "roles.toml")
	app, err := NewLocal(LocalOptions{
		ConfigPath: cfgPath,
		Workspace:  workspace,
		Confirm:    func(string) bool { return true },
	})
	if err != nil {
		t.Fatalf("NewLocal: %v", err)
	}

	hello, err := app.Handle(context.Background(), "hello")
	if err != nil {
		t.Fatalf("hello: %v", err)
	}
	if hello.Action != "answer" {
		t.Fatalf("hello action = %q", hello.Action)
	}

	flow, err := app.Handle(context.Background(), "look up secure agents on the web and save a summary to out.txt")
	if err != nil {
		t.Fatalf("flow: %v", err)
	}
	if flow.Action != "orchestrated" {
		t.Fatalf("flow action = %q", flow.Action)
	}
	if _, err := os.Stat(filepath.Join(workspace, "out.txt")); err != nil {
		t.Fatalf("expected output file: %v", err)
	}
}
