package api_test

import (
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Unit tests for APIv2 environment types.

//=============================================================================
// Environment Validation
//=============================================================================

// TestEnvironmentValidate verifies environment create and update validation rules.
func TestEnvironmentValidate(t *testing.T) {
	t.Run("validate calls dto read only checks", func(t *testing.T) {
		p := &api.Provider{}
		p.ID = ulid.Make()
		e := &api.Environment{
			DTO:         api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
			Provider:    p,
			Name:        "Test Environment",
			Slug:        "test-environment",
			Description: "Test Description",
			Version:     "1.0.0",
			Region:      1,
		}
		errtest.RequireValidationFields(t, e.Validate(http.MethodPost), "id", "created", "modified")
	})

	t.Run("create requires name and slug", func(t *testing.T) {
		p := &api.Provider{}
		p.ID = ulid.Make()
		e := &api.Environment{Provider: p}
		errtest.RequireValidationFields(t, e.Validate(http.MethodPost), "name", "slug")
	})

	t.Run("create succeeds without provider", func(t *testing.T) {
		e := &api.Environment{
			Name:        "Test Environment",
			Slug:        "test-environment",
			Description: "Test Description",
			Version:     "1.0.0",
			Region:      1,
		}
		require.NoError(t, e.Validate(http.MethodPost))
	})

	t.Run("update succeeds without provider", func(t *testing.T) {
		e := &api.Environment{
			Name:        "Test Environment",
			Slug:        "test-environment",
			Description: "Test Description",
			Version:     "1.0.0",
			Region:      1,
		}
		require.NoError(t, e.Validate(http.MethodPut))
	})

	t.Run("provider id is required when provider is set", func(t *testing.T) {
		e := &api.Environment{
			Provider: &api.Provider{},
			Name:     "Test Environment",
			Slug:     "test-environment",
		}
		errtest.RequireValidationFields(t, e.Validate(http.MethodPost), "provider.id")
	})

	t.Run("successful update with provider", func(t *testing.T) {
		p := &api.Provider{}
		p.ID = ulid.Make()
		e := &api.Environment{
			Provider:    p,
			Name:        "Test Environment",
			Slug:        "test-environment",
			Description: "Test Description",
			Version:     "1.0.0",
			Region:      1,
		}
		require.NoError(t, e.Validate(http.MethodPut))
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

		out := api.NewEnvironment(store)
		require.Equal(t, store.Region.Int16, out.Region)
		back, err := out.Model()
		require.NoError(t, err)
		require.True(t, store.Equal(back))
	})
}

// TestEnvironmentPatchMerge verifies that PATCH changes only fields included
// in the request and can promote an environment to the default.
func TestEnvironmentPatchMerge(t *testing.T) {
	current := &models.Environment{
		Name:        "Production",
		Slug:        "production",
		Description: sql.NullString{String: "Live", Valid: true},
		Version:     sql.NullString{String: "1.0.0", Valid: true},
		Region:      sql.NullInt16{Int16: 1, Valid: true},
		IsDefault:   false,
	}
	newName := "Staging"
	makeDefault := true
	patch := &api.EnvironmentPatch{Name: &newName, IsDefault: &makeDefault}

	patch.Merge(current)

	require.Equal(t, "Staging", current.Name)
	require.Equal(t, "production", current.Slug)
	require.Equal(t, "Live", current.Description.String)
	require.Equal(t, int16(1), current.Region.Int16)
	require.True(t, current.IsDefault)
}

func TestEnvironmentPatchValidate(t *testing.T) {
	t.Run("requires a field", func(t *testing.T) {
		errtest.RequireValidationFields(t, (&api.EnvironmentPatch{}).Validate(), "environment")
	})

	t.Run("allows default-only patch", func(t *testing.T) {
		makeDefault := true
		require.NoError(t, (&api.EnvironmentPatch{IsDefault: &makeDefault}).Validate())
	})

	t.Run("rejects clearing default", func(t *testing.T) {
		clearDefault := false
		errtest.RequireValidationFields(t, (&api.EnvironmentPatch{IsDefault: &clearDefault}).Validate(), "is_default")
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
