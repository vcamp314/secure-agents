package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/artifacts"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/net"
)

// Tool is a capability unit executed inside a sandbox with declared permissions.
type Tool interface {
	Name() string
	Run(ctx context.Context, input string) (string, error)
}

// Registry holds registered tools.
type Registry struct {
	tools map[string]Tool
}

func NewRegistry(items ...Tool) *Registry {
	r := &Registry{tools: make(map[string]Tool)}
	for _, t := range items {
		r.tools[t.Name()] = t
	}
	return r
}

func (r *Registry) Get(name string) (Tool, error) {
	t, ok := r.tools[name]
	if !ok {
		return nil, fmt.Errorf("tools: unknown tool %q", name)
	}
	return t, nil
}

// WebFetch fetches public web content (stub for MVP; enforces egress).
type WebFetch struct {
	Gateway net.EgressGateway
	Egress  string
	Store   artifacts.Store
}

func (w *WebFetch) Name() string { return "web_fetch" }

func (w *WebFetch) Run(ctx context.Context, input string) (string, error) {
	_ = ctx
	url := "https://example.com/search?q=" + strings.ReplaceAll(input, " ", "+")
	host, err := net.HostFromURL(url)
	if err != nil {
		return "", err
	}
	if err := w.Gateway.Allow(w.Egress, host); err != nil {
		return "", err
	}
	summary := fmt.Sprintf("Summary of %q from example.com (stub fetch).", input)
	raw := fmt.Sprintf("<html>untrusted raw content for %s</html>", input)
	ref, err := w.Store.Put("web_fetch", summary, raw)
	if err != nil {
		return "", err
	}
	return ref.ID, nil
}

// FSRead reads a file within the workspace mount.
type FSRead struct {
	Workspace string
}

func (f *FSRead) Name() string { return "fs_read" }

func (f *FSRead) Run(ctx context.Context, input string) (string, error) {
	_ = ctx
	path, err := resolveWorkspacePath(f.Workspace, input)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// FSWrite writes a file within the workspace mount.
type FSWrite struct {
	Workspace string
}

func (f *FSWrite) Name() string { return "fs_write" }

func (f *FSWrite) Run(ctx context.Context, input string) (string, error) {
	_ = ctx
	lines := strings.SplitN(strings.TrimSpace(input), "\n", 2)
	if len(lines) < 2 {
		return "", fmt.Errorf("fs_write: expected path and content lines")
	}
	path, err := resolveWorkspacePath(f.Workspace, strings.TrimSpace(lines[0]))
	if err != nil {
		return "", err
	}
	content := strings.TrimSpace(lines[1])
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && filepath.Dir(path) != "." {
		return "", err
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("wrote %d bytes to %s", len(content), path), nil
}

// MemoryRead is a stub memory tool for chat.
type MemoryRead struct{}

func (m *MemoryRead) Name() string { return "memory_read" }

func (m *MemoryRead) Run(ctx context.Context, input string) (string, error) {
	_ = ctx
	_ = input
	return "", fmt.Errorf("memory_read: no persisted memory in MVP")
}

// Escalate signals orchestration (chat role only).
type Escalate struct{}

func (e *Escalate) Name() string { return "escalate" }

func (esc *Escalate) Run(ctx context.Context, input string) (string, error) {
	_ = ctx
	return input, nil
}

func resolveWorkspacePath(workspace, userPath string) (string, error) {
	clean := filepath.Clean(userPath)
	if filepath.IsAbs(clean) {
		return "", fmt.Errorf("fs: absolute paths not allowed")
	}
	if strings.HasPrefix(clean, "..") {
		return "", fmt.Errorf("fs: path escapes workspace")
	}
	full := filepath.Join(workspace, clean)
	absWorkspace, err := filepath.Abs(workspace)
	if err != nil {
		return "", err
	}
	absFull, err := filepath.Abs(full)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absFull, absWorkspace+string(os.PathSeparator)) && absFull != absWorkspace {
		return "", fmt.Errorf("fs: path escapes workspace")
	}
	return absFull, nil
}
