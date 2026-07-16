package api_test

// Unit tests for APIv2 model types.

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Model Conversions
//=============================================================================

// TestModelConverstion verifies store-to-API conversion for core model fields.
func TestModelConverstion(t *testing.T) {
	providerID := ulid.Make()
	licenseID := ulid.Make()
	store := &models.Model{
		Name: "gpt-4",
		Slug: "gpt-4",
	}
	store.ID = ulid.Make()
	store.ProviderID = ulid.NullULID{ULID: providerID, Valid: true}
	store.LicenseID = ulid.NullULID{ULID: licenseID, Valid: true}

	out := api.NewModel(store)
	require.Equal(t, providerID, out.ProviderID)
	require.Equal(t, licenseID, out.LicenseID)
}

//=============================================================================
// Model List Wrappers
//=============================================================================

// TestModelListWrapper verifies paginated model list response construction.
func TestModelListWrapper(t *testing.T) {
	query := &paging.PageQuery{PageSize: 2, Offset: 0}
	list := api.NewModelList([]*models.Model{{Name: "gpt-4"}, {Name: "gpt-4.1"}}, query)

	require.NotNil(t, list.Page)
	require.Equal(t, 2, list.Page.PageSize)
	require.Equal(t, 0, list.Page.Offset)
	require.Len(t, list.Models, 2)
}
