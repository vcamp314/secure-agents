package net

import "testing"

func TestAllowlistWebEgress(t *testing.T) {
	gw := NewAllowlistGateway()
	if err := gw.Allow("gateway:web-allowlist", "example.com"); err != nil {
		t.Fatalf("expected allow: %v", err)
	}
	if err := gw.Allow("gateway:web-allowlist", "evil.com"); err == nil {
		t.Fatal("expected deny for evil.com")
	}
	if err := gw.Allow("none", "example.com"); err == nil {
		t.Fatal("expected deny for none egress")
	}
}
