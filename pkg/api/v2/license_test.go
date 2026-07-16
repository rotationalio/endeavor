package api_test

// Unit tests for APIv2 license types.

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// License Conversions
//=============================================================================

// TestLicenseFromModel verifies store-to-API conversion for license fields.
func TestLicenseFromModel(t *testing.T) {
	store := &models.License{
		Name:     "MIT",
		Slug:     "mit",
		License:  sql.NullString{String: "MIT text", Valid: true},
		Category: "permissive",
	}
	store.ID = ulid.Make()

	out := api.NewLicense(store)
	require.Equal(t, "MIT text", out.License)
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
