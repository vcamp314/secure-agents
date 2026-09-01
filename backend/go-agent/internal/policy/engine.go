package policy

import (
	"fmt"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/config"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/core"
)

// Engine enforces trust-flow, tool grants, and confirmation requirements.
type Engine struct {
	cfg *config.File
}

func NewEngine(cfg *config.File) *Engine {
	return &Engine{cfg: cfg}
}

// ValidateJobSpec ensures a job references an allowed role/profile/tool combination.
func (e *Engine) ValidateJobSpec(spec core.JobSpec) error {
	role, err := e.cfg.RoleByName(spec.Role)
	if err != nil {
		return err
	}
	if role.Profile != spec.Profile {
		return fmt.Errorf("policy: role %q profile mismatch", spec.Role)
	}
	profile, err := e.cfg.ProfileByName(spec.Profile)
	if err != nil {
		return err
	}
	for _, tool := range spec.Tools {
		if !toolAllowed(tool, role.Tools, profile.AllowedTools) {
			return fmt.Errorf("policy: tool %q not granted to role %q", tool, spec.Role)
		}
	}
	return nil
}

func toolAllowed(tool string, roleTools, profileTools []string) bool {
	inRole := false
	inProfile := false
	for _, t := range roleTools {
		if t == tool {
			inRole = true
			break
		}
	}
	for _, t := range profileTools {
		if t == tool {
			inProfile = true
			break
		}
	}
	return inRole && inProfile
}

// MayPassToControlPlane returns false when untrusted content must not become orchestrator input.
func (e *Engine) MayPassToControlPlane(artifact core.ArtifactRef) bool {
	// Only the safe summary may reach user-facing display; raw content never becomes control input.
	return artifact.Summary != "" && artifact.ID != ""
}

// NeedsConfirmation reports whether a privileged tool requires human approval.
func (e *Engine) NeedsConfirmation(profileName, tool string) (bool, error) {
	profile, err := e.cfg.ProfileByName(profileName)
	if err != nil {
		return false, err
	}
	return profile.ToolRequiresConfirmation(tool), nil
}

// PrivilegedContentInput builds the sanitized input for privileged workers.
// Only artifact summary and user-approved metadata — never raw untrusted bytes.
func PrivilegedContentInput(artifact core.ArtifactRef, filePath string) string {
	return fmt.Sprintf("Write a summary file at %s using this approved summary only:\n%s", filePath, artifact.Summary)
}
