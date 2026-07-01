package api_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Unit tests for APIv2 environment types.

//=============================================================================
// Environment Validation
//=============================================================================

// TestEnvironmentValidate verifies environment create and update validation rules.
func TestEnvironmentValidate(t *testing.T) {
	t.Run("create rejects read only fields", func(t *testing.T) {
		e := &api.Environment{
			ID: ulid.Make(),
			Provider: &api.Provider{
				Name: "Test Provider",
			},
			Name:        "Test Environment",
			Slug:        "test-environment",
			Description: "Test Description",
			Version:     "1.0.0",
			Region:      1,
			Created:     time.Now(),
			Modified:    time.Now(),
		}
		err := e.Validate(true)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 4)
	})

	t.Run("update requires provider", func(t *testing.T) {
		e := &api.Environment{
			Name:        "Test Environment",
			Slug:        "test-environment",
			Description: "Test Description",
			Version:     "1.0.0",
			Region:      1,
		}
		require.Error(t, e.Validate(false))
	})

	t.Run("successful update with provider", func(t *testing.T) {
		e := &api.Environment{
			Provider: &api.Provider{
				ID: ulid.Make(),
			},
			Name:        "Test Environment",
			Slug:        "test-environment",
			Description: "Test Description",
			Version:     "1.0.0",
			Region:      1,
		}
		require.NoError(t, e.Validate(false))
	})

	// TODO: Provider validation
}

//=============================================================================
// Environment Conversions
//=============================================================================

// TestEnvironmentModelRoundTrip verifies store-to-API conversion and back for core environment fields.
func TestEnvironmentModelRoundTrip(t *testing.T) {
	store := &models.Environment{
		Provider: &models.Provider{
			Name: "Test Provider",
		},
		Name:        "Test Environment",
		Slug:        "test-environment",
		Description: sql.NullString{String: "Test Description", Valid: true},
		Version:     sql.NullString{String: "1.0.0", Valid: true},
		Region:      sql.NullInt16{Int16: 1, Valid: true},
	}
	store.ID = ulid.Make()
	store.Created = fields.TimeNow()
	store.Modified = store.Created
	out := api.NewEnvironment(store)
	require.Equal(t, store.ID, out.ID)
}

func TestEnvironmentModelRoundTripNullableFields(t *testing.T) {
	t.Run("Description", func(t *testing.T) {
		store := &models.Environment{
			Provider: &models.Provider{
				Name: "Test Provider",
			},
			Name:        "Test Environment",
			Slug:        "test-environment",
			Description: sql.NullString{String: "Test Description", Valid: true},
			Version:     sql.NullString{String: "1.0.0", Valid: true},
			Region:      sql.NullInt16{Int16: 1, Valid: true},
		}
		store.ID = ulid.Make()
		store.Created = fields.TimeNow()
		store.Modified = store.Created
		out := api.NewEnvironment(store)
		require.Equal(t, store.Description.String, out.Description)
		back, err := out.Model()
		require.NoError(t, err)
		require.True(t, store.Equal(back))
	})

	t.Run("Version", func(t *testing.T) {
		store := &models.Environment{
			Provider: &models.Provider{
				Name: "Test Provider",
			},
			Name:        "Test Environment",
			Slug:        "test-environment",
			Description: sql.NullString{String: "Test Description", Valid: true},
			Version:     sql.NullString{String: "1.0.0", Valid: true},
			Region:      sql.NullInt16{Int16: 1, Valid: true},
		}
		store.ID = ulid.Make()
		store.Created = fields.TimeNow()
		store.Modified = store.Created
		out := api.NewEnvironment(store)
		require.Equal(t, store.Version.String, out.Version)
		back, err := out.Model()
		require.NoError(t, err)
		require.True(t, store.Equal(back))
	})

	t.Run("Region", func(t *testing.T) {
		store := &models.Environment{
			Provider: &models.Provider{
				Name: "Test Provider",
			},
			Name:        "Test Environment",
			Slug:        "test-environment",
			Description: sql.NullString{String: "Test Description", Valid: true},
		}
		store.ID = ulid.Make()
		store.Created = fields.TimeNow()
		store.Modified = store.Created
		out := api.NewEnvironment(store)
		require.Equal(t, store.Region.Int16, out.Region)
		back, err := out.Model()
		require.NoError(t, err)
		require.True(t, store.Equal(back))
	})
}

//=============================================================================
// Environment List Wrappers
//=============================================================================

// TestEnvironmentListWrapper verifies paginated environment list response construction.
func TestEnvironmentListWrapper(t *testing.T) {
	query := &paging.PageQuery{PageSize: 1, Offset: 1}
	list := api.NewEnvironmentList([]*models.Environment{
		{Provider: &models.Provider{Name: "Test Provider"}, Name: "Test Environment", Slug: "test-environment", Description: sql.NullString{String: "Test Description", Valid: true}, Version: sql.NullString{String: "1.0.0", Valid: true}, Region: sql.NullInt16{Int16: 1, Valid: true}},
	}, query)
	require.NotNil(t, list.Page)
	require.Equal(t, 1, list.Page.PageSize)
	require.Equal(t, 1, list.Page.Offset)
	require.Len(t, list.Environments, 1)
}
