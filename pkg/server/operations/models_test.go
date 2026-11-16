package operations_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Checks API conversion and default and requested page sizes.
func TestListModels(t *testing.T) {
	// Arrange one model result for both pagination cases.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	modelID := ulid.Make()
	backend.OnListModels = func(filter.ListFilter) (tidal.Cursor[*models.Model], error) {
		return mock.SliceCursor([]*models.Model{{BaseModel: tidal.BaseModel{ID: modelID}, Name: "Example model"}}), nil
	}

	for _, test := range []struct {
		name         string
		pageSize     int
		wantPageSize int
	}{
		{name: "default page size", wantPageSize: 25},
		{name: "requested page size", pageSize: 5, wantPageSize: 5},
	} {
		t.Run(test.name, func(t *testing.T) {
			out, err := operations.ListModels(context.Background(), st, &api.ModelListQuery{
				PageQuery: paging.PageQuery{PageSize: test.pageSize},
			})
			// Verify the response metadata and model identity.
			require.NoError(t, err)
			require.Equal(t, test.wantPageSize, out.Page.PageSize)
			require.Len(t, out.Models, 1)
			require.Equal(t, modelID, out.Models[0].ID)
			require.Equal(t, "Example model", out.Models[0].Name)
		})
	}
}
