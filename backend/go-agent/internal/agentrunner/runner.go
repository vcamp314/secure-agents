package agentrunner

import (
	"context"
	"fmt"
	"time"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/artifacts"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/core"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/tools"
)

// Runner is the generic in-sandbox process: binds granted tools + model, runs the loop.
type Runner struct {
	Tools *tools.Registry
	Store artifacts.Store
}

func NewRunner(reg *tools.Registry, store artifacts.Store) *Runner {
	return &Runner{Tools: reg, Store: store}
}

// Execute runs a JobSpec with only the granted tools.
func (r *Runner) Execute(ctx context.Context, spec core.JobSpec) (core.JobResult, error) {
	jobID := spec.ID
	if jobID == "" {
		jobID = fmt.Sprintf("job-%d", time.Now().UnixNano())
	}

	var toolCalls []core.ToolCall
	result := core.JobResult{JobID: jobID, Success: true}

	for _, toolName := range spec.Tools {
		tool, err := r.Tools.Get(toolName)
		if err != nil {
			return core.JobResult{JobID: jobID, Success: false, Error: err.Error()}, nil
		}
		out, err := tool.Run(ctx, spec.Input)
		if err != nil {
			return core.JobResult{JobID: jobID, Success: false, Error: err.Error(), ToolCalls: toolCalls}, nil
		}
		toolCalls = append(toolCalls, core.ToolCall{Tool: toolName, Input: spec.Input, Output: out})
		result.Output = out

		if toolName == "web_fetch" && out != "" {
			ref, err := r.Store.GetRef(out)
			if err == nil {
				result.Artifact = &ref
			}
		}
	}

	result.ToolCalls = toolCalls
	return result, nil
}

// BuildInput formats fs_write input from sanitized privileged content.
func BuildFSWriteInput(filePath, content string) string {
	return fmt.Sprintf("%s\n%s", filePath, content)
}
