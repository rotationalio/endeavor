package tools

import (
	"context"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
)

// ListMediaInput lists media with optional filters.
type ListMediaInput struct {
	Query *api.MediaListQuery `json:"query,omitempty" jsonschema:"Optional query parameters for filtering media."`
}

// ListMediaTool registers the API-backed media list operation.
func ListMediaTool(st *store.Store) Tool {
	return typedTool(ListMediaToolName, "List media.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in ListMediaInput) (*api.MediaList, error) {
			out, err := operations.ListMedia(ctx, st, in.Query)
			return out, safeOperationError("invalid list_media arguments", err)
		},
		nil,
	)
}
