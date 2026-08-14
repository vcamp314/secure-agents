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
	Isolation    string   `toml:"isolation"`
	AllowedTools []string `toml:"allowed_tools"`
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
	chat, ok := f.Role["chat"]
	if !ok {
		return fmt.Errorf("config: missing role.chat")
	}
	if chat.Profile == "" {
		return fmt.Errorf("config: role.chat missing profile")
	}
	// control-plane may be declared only on the role; profiles map is optional for it.
	if chat.Profile != "control-plane" {
		if f.Profile == nil {
			return fmt.Errorf("config: no profiles defined")
		}
		if _, ok := f.Profile[chat.Profile]; !ok {
			return fmt.Errorf("config: role.chat references unknown profile %q", chat.Profile)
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
