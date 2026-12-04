package operations

import (
	"context"
	"net/http"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

// Create a schema from the API request.
func CreateSchema(ctx context.Context, st *store.Store, in *api.Schema) (out *api.Schema, err error) {
	var (
		schema *models.Schema
	)

	if err = in.ReadFile(); err != nil {
		return nil, err
	}

	if err = in.Validate(http.MethodPost); err != nil {
		return nil, err
	}

	if schema, err = in.Model(); err != nil {
		return nil, err
	}

	if err = st.CreateSchema(ctx, schema); err != nil {
		return nil, err
	}

	return api.NewSchema(schema), nil
}
