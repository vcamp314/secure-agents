package net

import (
	"fmt"
	"net/url"
	"strings"
)

// EgressGateway enforces per-profile network allowlists (fail-closed).
type EgressGateway interface {
	Allow(profileEgress, host string) error
}

// AllowlistGateway implements gateway:* egress profiles from config.
type AllowlistGateway struct {
	webHosts      map[string]struct{}
	trustedHosts  map[string]struct{}
}

func NewAllowlistGateway() *AllowlistGateway {
	return &AllowlistGateway{
		webHosts: map[string]struct{}{
			"example.com": {},
			"www.example.com": {},
		},
		trustedHosts: map[string]struct{}{
			"localhost": {},
			"127.0.0.1": {},
		},
	}
}

func (g *AllowlistGateway) Allow(profileEgress, host string) error {
	host = strings.ToLower(strings.TrimSpace(host))
	switch profileEgress {
	case "none", "":
		return fmt.Errorf("net: egress denied for profile (none)")
	case "gateway:web-allowlist":
		if _, ok := g.webHosts[host]; ok {
			return nil
		}
		return fmt.Errorf("net: host %q not on web allowlist", host)
	case "gateway:trusted-target-only":
		if _, ok := g.trustedHosts[host]; ok {
			return nil
		}
		return fmt.Errorf("net: host %q not on trusted allowlist", host)
	default:
		return fmt.Errorf("net: unknown egress profile %q", profileEgress)
	}
}

// HostFromURL extracts the hostname for egress checks.
func HostFromURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if u.Host == "" {
		return "", fmt.Errorf("net: missing host in %q", raw)
	}
	host := u.Hostname()
	if host == "" {
		return "", fmt.Errorf("net: missing hostname in %q", raw)
	}
	return host, nil
}
