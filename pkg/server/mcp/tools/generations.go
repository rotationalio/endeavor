package tools

import (
	"context"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
)

// Carries the ULID required to retrieve generation details.
type GetGenerationInput struct {
	GenerationID ulid.ULID `json:"generation_id" jsonschema:"ULID of the generation to retrieve."`
}

// Exposes generation output and adjacent IDs through MCP.
func GetGenerationTool(st *store.Store) Tool {
	return typedTool(GetGenerationToolName, "Get a generation by ID, including its output and adjacent generation IDs.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in GetGenerationInput) (*api.Generation, error) {
			out, err := operations.GetGeneration(ctx, st, in.GenerationID)
			return out, safeOperationError("invalid get_generation arguments", err)
		},
		nil,
	)
}

// Exposes output records with optional experiment/release filters and pagination.
func ListGenerationsTool(st *store.Store) Tool {
	tool := typedTool(ListGenerationsToolName, "List generations, optionally filtered by experiment or release, but not both.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in api.GenerationListQuery) (*api.GenerationList, error) {
			out, err := operations.ListGenerations(ctx, st, &in)
			return out, safeOperationError("invalid list_generations arguments", err)
		},
		nil,
	)
	tool.InputSchema = allowAtMostOneInputSchemaProperties(tool.InputSchema, "experiment_id", "release_id")
	return tool
}
