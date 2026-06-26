package api_test

// Unit tests for APIv2 license types.

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// License Validation
//=============================================================================

// TestLicenseValidate verifies license create and update validation rules.
func TestLicenseValidate(t *testing.T) {
	t.Run("create requires name", func(t *testing.T) {
		errtest.RequireValidationFields(t, (&api.License{}).Validate(true), "name")
	})

	t.Run("create rejects read only fields", func(t *testing.T) {
		l := &api.License{
			ID:       ulid.Make(),
			Name:     "MIT",
			Created:  time.Now(),
			Modified: time.Now(),
		}
		err := l.Validate(true)
		errtest.RequireValidationFields(t, err, "id", "created", "modified")
	})

	t.Run("update requires id", func(t *testing.T) {
		errtest.RequireValidationFields(t, (&api.License{Name: "MIT"}).Validate(false), "id")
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
	require.True(t, suite.EqualLicense(store, back))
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
