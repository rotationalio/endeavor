package api_test

// Unit tests for APIv2 model types.

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Model Validation
//=============================================================================

// TestModelValidate verifies model create and update validation rules.
func TestModelValidate(t *testing.T) {
	t.Run("create requires provider id and name", func(t *testing.T) {
		err := (&api.Model{}).Validate(true)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 2)
	})

	t.Run("create rejects read only fields", func(t *testing.T) {
		m := &api.Model{
			ID:         ulid.Make(),
			ProviderID: ulid.Make(),
			Name:       "gpt-4",
			UsageID:    ulid.Make(),
			Created:    time.Now(),
			Modified:   time.Now(),
		}
		err := m.Validate(true)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 4)
	})

	t.Run("update requires id", func(t *testing.T) {
		m := &api.Model{
			ProviderID: ulid.Make(),
			Name:       "gpt-4",
		}
		require.Error(t, m.Validate(false))
	})
}

//=============================================================================
// Model Conversions
//=============================================================================

// TestModelModelRoundTrip verifies store-to-API conversion and back for core model fields.
func TestModelModelRoundTrip(t *testing.T) {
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

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, suite.EqualModel(store, back))
}

// TestModelModelRoundTripNullableFields verifies optional model fields round-trip correctly.
func TestModelModelRoundTripNullableFields(t *testing.T) {
	t.Run("OptionalScalarsAndJSON", func(t *testing.T) {
		published := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
		inputModality := modality.Text | modality.Image
		contextSize := int32(8192)
		inputCost := 0.01
		moderated := true

		store := &models.Model{
			Name:          "gpt-4",
			Slug:          "gpt-4",
			Description:   sql.NullString{String: "desc", Valid: true},
			Links:         fields.NullJSONB{JSONB: fields.JSONB(`["https://example.com"]`), Valid: true},
			Author:        sql.NullString{String: "OpenAI", Valid: true},
			Published:     sql.NullTime{Time: published, Valid: true},
			InputModality: sql.NullInt16{Int16: int16(inputModality), Valid: true},
			ContextSize:   sql.NullInt32{Int32: contextSize, Valid: true},
			InputCost:     sql.NullFloat64{Float64: inputCost, Valid: true},
			IsModerated:   sql.NullBool{Bool: moderated, Valid: true},
			Architecture:  fields.NullJSONB{JSONB: fields.JSONB(`{"type":"transformer"}`), Valid: true},
		}
		store.ID = ulid.Make()
		store.ProviderID = ulid.NullULID{ULID: ulid.Make(), Valid: true}

		out := api.NewModel(store)
		require.Equal(t, "desc", out.Description)
		require.JSONEq(t, `["https://example.com"]`, string(out.Links))
		require.Equal(t, "OpenAI", out.Author)
		require.Equal(t, published, out.Published)
		require.Equal(t, inputModality, out.InputModality)
		require.NotNil(t, out.ContextSize)
		require.Equal(t, contextSize, *out.ContextSize)
		require.NotNil(t, out.InputCost)
		require.InDelta(t, inputCost, *out.InputCost, 0.0001)
		require.NotNil(t, out.IsModerated)
		require.True(t, *out.IsModerated)

		back, err := out.Model()
		require.NoError(t, err)
		require.True(t, suite.EqualModel(store, back))
	})

	t.Run("OmitsUnsetOptionalFields", func(t *testing.T) {
		store := &models.Model{Name: "bare", Slug: "bare"}
		store.ID = ulid.Make()
		store.ProviderID = ulid.NullULID{ULID: ulid.Make(), Valid: true}

		out := api.NewModel(store)
		require.Empty(t, out.Description)
		require.True(t, out.Published.IsZero())
		require.Zero(t, out.InputModality)
		require.True(t, out.LicenseID.IsZero())
	})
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
