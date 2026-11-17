package tools

import (
	"context"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
)

// ListMediaTool registers the API-backed media list operation.
func ListMediaTool(st *store.Store) Tool {
	return typedTool(ListMediaToolName, "List media.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in api.MediaListQuery) (*api.MediaList, error) {
			out, err := operations.ListMedia(ctx, st, &in)
			return out, safeOperationError("invalid list_media arguments", err)
		},
		nil,
	)
}
