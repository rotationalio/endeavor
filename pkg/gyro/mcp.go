package gyro

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/ulid"
)

// ToolSelections loads trusted persisted selections for application executions.
type ToolSelections interface {
	ExperimentTools(context.Context, ulid.ULID) ([]mcp.ToolID, error)
	ReleaseTools(context.Context, ulid.ULID) ([]mcp.ToolID, error)
}

// MCPDependencies supplies the application adapters used for MCP execution.
type MCPDependencies struct {
	Selections ToolSelections
	Tools      mcp.ToolLoader
	Usage      mcp.UsageRecorder
}
