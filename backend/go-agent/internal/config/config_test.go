package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRolesTOML(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "config", "roles.toml")
	if _, err := os.Stat(path); err != nil {
		t.Skipf("shared config not found at %s: %v", path, err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	chat, err := f.ChatRole()
	if err != nil {
		t.Fatalf("ChatRole: %v", err)
	}
	if chat.Profile != "no-privilege" {
		t.Fatalf("chat.profile = %q, want no-privilege", chat.Profile)
	}
	if len(chat.Tools) == 0 {
		t.Fatal("chat.tools empty")
	}
}
