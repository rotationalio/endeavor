package adapter

import (
	"context"
	stderrors "errors"

	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

var (
	_ mcp.ToolStore     = (*Storage)(nil)
	_ mcp.UsageRecorder = (*Storage)(nil)
)

// LoadTools loads the selected tools records.
func (s *Storage) LoadTools(ctx context.Context, ids []mcp.ToolID) ([]mcp.ToolRecord, error) {
	// TODO(MCP): load records and schema associations in Stage 2.
	return nil, stderrors.ErrUnsupported
}

// ExperimentTools loads an experiment's selected tool IDs.
func (s *Storage) ExperimentTools(ctx context.Context, id ulid.ULID) ([]mcp.ToolID, error) {
	// TODO(MCP): query experiment tool associations in Stage 2.
	return nil, stderrors.ErrUnsupported
}

// ReleaseTools loads a release's selected tool IDs.
func (s *Storage) ReleaseTools(ctx context.Context, id ulid.ULID) ([]mcp.ToolID, error) {
	// TODO(MCP): query release tool associations in Stage 2.
	return nil, stderrors.ErrUnsupported
}

// RecordToolUsage saves tool usage for MCP servers atomically.
func (s *Storage) RecordToolUsage(ctx context.Context, usage []mcp.ToolUsage) error {
	// TODO(MCP): translate deltas and reuse usage transactions in Stage 2.
	return stderrors.ErrUnsupported
}

// toolRecord translates a persisted tool and its configured server into the
// neutral runtime contract.
func toolRecord(tool *models.MCPTool, integration *models.Integration) (mcp.ToolRecord, error) {
	// TODO(MCP): translate eligible records and copied schemas in Stage 2.
	return mcp.ToolRecord{}, stderrors.ErrUnsupported
}
