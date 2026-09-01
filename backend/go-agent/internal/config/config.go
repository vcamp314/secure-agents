package config

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// File is the on-disk roles.toml shape shared with the Rust twin.
type File struct {
	Profile map[string]Profile `toml:"profile"`
	Role    map[string]Role    `toml:"role"`
}

type Profile struct {
	Isolation            string   `toml:"isolation"`
	Egress               string   `toml:"egress"`
	AllowedTools         []string `toml:"allowed_tools"`
	RequiresConfirmation []string `toml:"requires_confirmation"`
	Mounts               []string `toml:"mounts"`
}

type Role struct {
	Profile string   `toml:"profile"`
	Tools   []string `toml:"tools"`
}

// Load reads and validates roles.toml from path.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var f File
	if err := toml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := f.Validate(); err != nil {
		return nil, err
	}
	return &f, nil
}

// Validate ensures required roles exist and reference known profiles.
func (f *File) Validate() error {
	if f.Role == nil || len(f.Role) == 0 {
		return fmt.Errorf("config: no roles defined")
	}
	required := []string{"chat", "orchestrator", "untrusted-worker", "privileged-worker"}
	for _, name := range required {
		if _, ok := f.Role[name]; !ok {
			return fmt.Errorf("config: missing role.%s", name)
		}
	}
	chat := f.Role["chat"]
	if chat.Profile == "" {
		return fmt.Errorf("config: role.chat missing profile")
	}
	if chat.Profile != "control-plane" {
		if f.Profile == nil {
			return fmt.Errorf("config: no profiles defined")
		}
		if _, ok := f.Profile[chat.Profile]; !ok {
			return fmt.Errorf("config: role.chat references unknown profile %q", chat.Profile)
		}
	}
	for name, role := range f.Role {
		if role.Profile == "control-plane" {
			continue
		}
		if f.Profile == nil {
			return fmt.Errorf("config: no profiles defined")
		}
		if _, ok := f.Profile[role.Profile]; !ok {
			return fmt.Errorf("config: role.%s references unknown profile %q", name, role.Profile)
		}
	}
	return nil
}

// ChatRole returns the chat role definition.
func (f *File) ChatRole() (Role, error) {
	r, ok := f.Role["chat"]
	if !ok {
		return Role{}, fmt.Errorf("config: missing role.chat")
	}
	return r, nil
}

// RoleByName returns a role by name.
func (f *File) RoleByName(name string) (Role, error) {
	r, ok := f.Role[name]
	if !ok {
		return Role{}, fmt.Errorf("config: missing role.%s", name)
	}
	return r, nil
}

// ProfileByName returns a profile by name.
func (f *File) ProfileByName(name string) (Profile, error) {
	p, ok := f.Profile[name]
	if !ok {
		return Profile{}, fmt.Errorf("config: missing profile.%s", name)
	}
	return p, nil
}

// ToolRequiresConfirmation reports whether a tool needs human approval for a profile.
func (p Profile) ToolRequiresConfirmation(tool string) bool {
	for _, t := range p.RequiresConfirmation {
		if t == tool {
			return true
		}
	}
	return false
}
