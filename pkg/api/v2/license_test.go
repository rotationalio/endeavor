package api_test

// Unit tests for APIv2 license types.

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
	"go.rtnl.ai/ulid"
)

//=============================================================================
// License Validation
//=============================================================================

// TestLicenseValidate verifies license create and update validation rules.
func TestLicenseValidate(t *testing.T) {
	t.Run("validate calls dto read only checks", func(t *testing.T) {
		l := &api.License{
			DTO:  api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
			Name: "MIT",
		}
		errtest.RequireValidationFields(t, l.Validate(http.MethodPost), "id", "created", "modified")
	})

	t.Run("create requires name", func(t *testing.T) {
		errtest.RequireValidationFields(t, (&api.License{}).Validate(http.MethodPost), "name")
	})
}

//=============================================================================
// License Conversions
//=============================================================================

// TestLicenseModelRoundTrip verifies store-to-API conversion and back for license fields.
func TestLicenseModelRoundTrip(t *testing.T) {
	store := &models.License{
		Name:     "MIT",
		Slug:     "mit",
		License:  sql.NullString{String: "MIT text", Valid: true},
		Category: "permissive",
	}
	store.ID = ulid.Make()

	out := api.NewLicense(store)
	require.Equal(t, "MIT text", out.License)

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, store.Equal(back))
}

//=============================================================================
// License List Wrappers
//=============================================================================

// TestLicenseListWrapper verifies paginated license list response construction.
func TestLicenseListWrapper(t *testing.T) {
	query := &paging.PageQuery{PageSize: 10, Offset: 3}
	list := api.NewLicenseList([]*models.License{{Name: "MIT"}}, query)

	require.NotNil(t, list.Page)
	require.Equal(t, 10, list.Page.PageSize)
	require.Equal(t, 3, list.Page.Offset)
	require.Len(t, list.Licenses, 1)
}
