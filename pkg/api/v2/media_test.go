package api_test

import (
	"database/sql"
	"mime/multipart"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

// Unit tests for APIv2 media types.

//=============================================================================
// Media Types
//=============================================================================

// TestMediaValidate verifies media create and update validation rules.
func TestMediaValidate(t *testing.T) {
	t.Run("validate calls dto read only checks", func(t *testing.T) {
		media := &api.Media{
			DTO:         api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
			Name:        "Test Media",
			Description: "Test Description",
			ContentType: "application/octet-stream",
			File:        &multipart.FileHeader{Filename: "test.bin"},
		}
		validation.RequireValidationFields(t, media.Validate(http.MethodPost, ulid.Null), "id", "created", "modified")
	})

	t.Run("create requires file", func(t *testing.T) {
		media := &api.Media{ContentType: "application/octet-stream", Name: "test.bin"}
		validation.RequireValidationFields(t, media.Validate(http.MethodPost, ulid.Null), "file")
	})

	t.Run("create accepts filename from upload", func(t *testing.T) {
		media := &api.Media{
			ContentType: "application/octet-stream",
			File:        &multipart.FileHeader{Filename: "uploaded.bin"},
		}
		require.NoError(t, media.Validate(http.MethodPost, ulid.Null))
		require.Equal(t, "uploaded.bin", media.Name)
	})

	t.Run("update requires name without id", func(t *testing.T) {
		for _, method := range []string{http.MethodPut, http.MethodPatch} {
			t.Run(method, func(t *testing.T) {
				id := ulid.Null
				media := &api.Media{
					Description: "Test Description",
					ContentType: "application/octet-stream",
				}
				validation.RequireValidationFields(t, media.Validate(method, id), "name")
			})
		}
	})

	t.Run("update does not require name with id", func(t *testing.T) {
		for _, method := range []string{http.MethodPut, http.MethodPatch} {
			t.Run(method, func(t *testing.T) {
				id := ulid.Make()
				media := &api.Media{
					Description: "Test Description",
					ContentType: "application/octet-stream",
				}
				require.NoError(t, media.Validate(method, id))
			})
		}
	})

	t.Run("file not allowed on update", func(t *testing.T) {
		for _, method := range []string{http.MethodPut, http.MethodPatch} {
			t.Run(method, func(t *testing.T) {
				id := ulid.Make()
				media := &api.Media{
					Name:        "Test Media",
					Description: "Test Description",
					ContentType: "application/octet-stream",
					File:        &multipart.FileHeader{Filename: "test.bin"},
				}
				validation.RequireValidationFields(t, media.Validate(method, id), "file")
			})
		}
	})

	t.Run("successful update", func(t *testing.T) {
		for _, method := range []string{http.MethodPut, http.MethodPatch} {
			t.Run(method, func(t *testing.T) {
				id := ulid.Make()
				media := &api.Media{
					Name:        "Test Media",
					Description: "Test Description",
					ContentType: "application/octet-stream",
				}
				require.NoError(t, media.Validate(method, id))
			})
		}
	})
}

//=============================================================================
// Media Conversions
//=============================================================================

// TestMediaModelRoundTrip verifies store-to-API conversion and back for core media fields.
func TestMediaModelRoundTrip(t *testing.T) {
	prevOrigin := api.GetOrigin().String()
	require.NoError(t, api.SetOrigin("https://endeavor.example.com"))
	t.Cleanup(func() { require.NoError(t, api.SetOrigin(prevOrigin)) })

	store := &models.Media{
		Name:          "Test Media",
		Description:   sql.NullString{String: "Test Description", Valid: true},
		URI:           "https://example.com/test.bin",
		ContentType:   "application/octet-stream",
		FileSize:      100,
		Checksum:      []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a},
		CreatedBy:     ulid.NullULID{ULID: ulid.Make(), Valid: true},
		ConvertedFrom: ulid.NullULID{ULID: ulid.Make(), Valid: true},
	}
	store.ID = ulid.Make()
	store.Created = fields.TimeNow()
	store.Modified = store.Created
	out := api.NewMedia(store)
	require.Equal(t, store.ID, out.ID)
	require.Equal(t, "https://endeavor.example.com/v2/media/"+store.ID.String()+"/download/Test%20Media", out.DownloadURL)
	require.Equal(t, "/v2/media/"+store.ID.String(), out.URL())
}

func TestMediaURL(t *testing.T) {
	require.Equal(t, "#undef", (*api.Media)(nil).URL())
	require.Equal(t, "#undef", (&api.Media{}).URL())
}

func TestMediaModelRoundTripNullableFields(t *testing.T) {
	t.Run("Description", func(t *testing.T) {
		store := &models.Media{
			Name:        "Test Media",
			Description: sql.NullString{String: "Test Description", Valid: true},
			URI:         "https://example.com/test.bin",
			ContentType: "application/octet-stream",
			FileSize:    100,
			Checksum:    []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a},
		}
		store.ID = ulid.Make()
		store.Created = fields.TimeNow()
		store.Modified = store.Created
		out := api.NewMedia(store)
		require.Equal(t, store.Description.String, out.Description)
	})

	t.Run("CreatedBy", func(t *testing.T) {
		store := &models.Media{
			Name:        "Test Media",
			Description: sql.NullString{String: "Test Description", Valid: true},
			URI:         "https://example.com/test.bin",
			ContentType: "application/octet-stream",
			FileSize:    100,
			Checksum:    []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a},
			CreatedBy:   ulid.NullULID{ULID: ulid.Make(), Valid: true},
		}
		store.ID = ulid.Make()
		store.Created = fields.TimeNow()
		store.Modified = store.Created
		out := api.NewMedia(store)
		require.Equal(t, store.CreatedBy.ULID, out.CreatedBy)
	})

	t.Run("ConvertedFrom", func(t *testing.T) {
		store := &models.Media{
			Name:          "Test Media",
			Description:   sql.NullString{String: "Test Description", Valid: true},
			URI:           "https://example.com/test.bin",
			ContentType:   "application/octet-stream",
			FileSize:      100,
			Checksum:      []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a},
			ConvertedFrom: ulid.NullULID{ULID: ulid.Make(), Valid: true},
		}
		store.ID = ulid.Make()
		store.Created = fields.TimeNow()
		store.Modified = store.Created
		out := api.NewMedia(store)
		require.Equal(t, store.ConvertedFrom.ULID, out.ConvertedFrom)
	})
}

//=============================================================================
// Media List Wrappers
//=============================================================================

// TestMediaListWrapper verifies paginated media list response construction.
func TestMediaListWrapper(t *testing.T) {
	query := &paging.PageQuery{PageSize: 1, Offset: 1}
	list := api.NewMediaList([]*models.Media{
		{Name: "Test Media", Description: sql.NullString{String: "Test Description", Valid: true}, URI: "https://example.com/test.bin", ContentType: "application/octet-stream", FileSize: 100, Checksum: []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a}, CreatedBy: ulid.NullULID{ULID: ulid.Make(), Valid: true}, ConvertedFrom: ulid.NullULID{ULID: ulid.Make(), Valid: true}},
	}, query)
	require.NotNil(t, list.Page)
	require.Equal(t, 1, list.Page.PageSize)
	require.Equal(t, 1, list.Page.Offset)
	require.Len(t, list.Media, 1)
}
