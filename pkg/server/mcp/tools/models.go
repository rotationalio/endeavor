package tools

import (
	"context"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Exposes selectable models and their stable IDs to MCP clients.
func ListModelsTool(st *store.Store) Tool {
	tool := typedTool(ListModelsToolName, "List available models.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in api.ModelListQuery) (*api.ModelList, error) {
			out, err := operations.ListModels(ctx, st, &in)
			return out, safeOperationError("invalid list_models arguments", err)
		},
		nil,
	)
	tool.InputSchema = omitInputSchemaProperties(tool.InputSchema, "selected_model_id")
	return tool
}
