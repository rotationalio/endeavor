package operations

import (
	"context"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Applies catalog filters and pagination before converting models to API responses.
func ListModels(ctx context.Context, st *store.Store, in *api.ModelListQuery) (*api.ModelList, error) {
	if in == nil {
		in = &api.ModelListQuery{}
	}

	if err := in.PageQuery.Validate(); err != nil {
		return nil, err
	}

	models, err := st.ListModels(ctx, in.Filter("-created"))
	if err != nil {
		return nil, errors.Fmt("list models: %w", err)
	}

	return api.NewModelList(models, &in.PageQuery), nil
}
