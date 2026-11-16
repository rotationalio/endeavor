package tools_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

func TestListMediaTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	media := []*models.Media{
		{
			BaseModel:   tidal.BaseModel{ID: ulid.Make()},
			ContentType: "image/png",
			Modality:    modality.Image,
			CreatedBy:   ulid.NullULID{ULID: ulid.Make(), Valid: true},
		},
		{
			BaseModel:   tidal.BaseModel{ID: ulid.Make()},
			ContentType: "image/jpeg",
			Modality:    modality.Image,
			CreatedBy:   ulid.NullULID{ULID: ulid.Make(), Valid: true},
		},
	}

	backend.OnListMedia = func(filter.ListFilter) (tidal.Cursor[*models.Media], error) {
		return mock.SliceCursor(media), nil
	}

	in := tools.ListMediaInput{
		Query: &api.MediaListQuery{
			Modality: modality.Image,
		},
	}

	data, err := json.Marshal(in)
	require.NoError(t, err)
	result, err := tools.ListMediaTool(st).Handler(context.Background(), data)
	require.NoError(t, err)

	var out api.MediaList
	require.NoError(t, json.Unmarshal(result, &out))
	for i, m := range out.Media {
		require.Equal(t, media[i].ID, m.ID)
		require.Equal(t, media[i].ContentType, m.ContentType)
		require.Equal(t, media[i].Modality, m.Modality)
		require.Equal(t, media[i].CreatedBy.ULID, m.CreatedBy)
	}
}
