package api_test

// Unit tests for APIv2 model types.

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	apiv2testdata "go.rtnl.ai/endeavor/pkg/api/v2/testdata"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	ssuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/params"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/tidal/suite/fixtures"
	"go.rtnl.ai/ulid"
)

// TestModelConversion verifies store-to-API conversion for core model fields.
func TestModelConversion(t *testing.T) {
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

// TestModelListWrapper verifies paginated model list response construction.
func TestModelListWrapper(t *testing.T) {
	query := &paging.PageQuery{PageSize: 2, Offset: 0}
	list := api.NewModelList([]*models.Model{{Name: "gpt-4"}, {Name: "gpt-4.1"}}, query)

	require.NotNil(t, list.Page)
	require.Equal(t, 2, list.Page.PageSize)
	require.Equal(t, 0, list.Page.Offset)
	require.Len(t, list.Models, 2)
}

// TestModelListQueryFilter verifies model list query filtering works as expected.
// TODO: replace this with API endpoint filtering tests once that is implemented; this is interim testing.
func TestModelListQueryFilter(t *testing.T) {
	var db tsuite.DatabaseSuite
	conftest.ConfigureSuite(t, &db, conftest.ProviderSQLite)
	db.SetT(t)
	db.SetupSuite()
	t.Cleanup(db.TearDownSuite)

	db.DB.SetMaxOpenConns(1)
	db.DB.SetMaxIdleConns(1)
	db.SetupTest()
	conftest.ApplySuiteBaseRefs(t, &db)

	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	fixture := filepath.Join(filepath.Dir(file), "testdata", "model_query_filter.sql")
	require.NoError(t, fixtures.Fixture(fixture).Apply(db.Context(), db.DB, "test"))

	dsnCopy := db.DSN()
	st, err := store.Open((&dsnCopy).String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	ctx := db.Context()
	listIDs := func(query *api.ModelListQuery) []ulid.ULID {
		t.Helper()
		rows, err := st.ListModels(ctx, query.Filter("slug"))
		require.NoError(t, err)
		ids := make([]ulid.ULID, len(rows))
		for i, row := range rows {
			ids[i] = row.ID
		}
		return ids
	}

	allUnrestricted := []ulid.ULID{
		ssuite.ModelID,
		apiv2testdata.ModelFilterBaselineID,
		apiv2testdata.ModelFilterProviderAID,
		apiv2testdata.ModelFilterProviderBID,
		apiv2testdata.ModelFilterAuthorAliceID,
		apiv2testdata.ModelFilterAuthorBobID,
		apiv2testdata.ModelFilterPublishedEarlyID,
		apiv2testdata.ModelFilterPublishedLateID,
		apiv2testdata.ModelFilterTextTextID,
		apiv2testdata.ModelFilterImageAudioID,
		apiv2testdata.ModelFilterContextSmallID,
		apiv2testdata.ModelFilterContextLargeID,
		apiv2testdata.ModelFilterCheapID,
		apiv2testdata.ModelFilterExpensiveID,
		apiv2testdata.ModelFilterLimitsLowID,
		apiv2testdata.ModelFilterLimitsHighID,
		apiv2testdata.ModelFilterModeratedID,
		apiv2testdata.ModelFilterUnmoderatedID,
		apiv2testdata.ModelFilterAPIMockID,
		apiv2testdata.ModelFilterAPICompletionsID,
		apiv2testdata.ModelFilterAuthAPIKeyID,
		apiv2testdata.ModelFilterAuthTokenID,
	}

	t.Run("restricted defaults to false", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{})
		for _, id := range allUnrestricted {
			require.Contains(t, ids, id)
		}
		require.NotContains(t, ids, apiv2testdata.ModelFilterRestrictedID)
	})

	t.Run("restricted false", func(t *testing.T) {
		restricted := false
		ids := listIDs(&api.ModelListQuery{Restricted: &restricted})
		for _, id := range allUnrestricted {
			require.Contains(t, ids, id)
		}
		require.NotContains(t, ids, apiv2testdata.ModelFilterRestrictedID)
	})

	t.Run("restricted true", func(t *testing.T) {
		restricted := true
		ids := listIDs(&api.ModelListQuery{Restricted: &restricted})
		require.ElementsMatch(t, []ulid.ULID{apiv2testdata.ModelFilterRestrictedID}, ids)
	})

	t.Run("provider id", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{ProviderID: ssuite.ProviderID})
		require.Contains(t, ids, apiv2testdata.ModelFilterBaselineID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterProviderBID, ssuite.ModelID)

		ids = listIDs(&api.ModelListQuery{ProviderID: apiv2testdata.FilterProviderBID})
		require.ElementsMatch(t, []ulid.ULID{apiv2testdata.ModelFilterProviderBID}, ids)
	})

	t.Run("author", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{Author: "Alice"})
		require.ElementsMatch(t, []ulid.ULID{apiv2testdata.ModelFilterAuthorAliceID}, ids)

		ids = listIDs(&api.ModelListQuery{Author: "Bob"})
		require.ElementsMatch(t, []ulid.ULID{apiv2testdata.ModelFilterAuthorBobID}, ids)
	})

	t.Run("published after", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{
			PublishedAfter: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
		})
		require.Contains(t, ids, apiv2testdata.ModelFilterBaselineID, apiv2testdata.ModelFilterPublishedLateID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterPublishedEarlyID)
	})

	t.Run("published before", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{
			PublishedBefore: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		})
		require.Contains(t, ids, apiv2testdata.ModelFilterBaselineID, apiv2testdata.ModelFilterPublishedEarlyID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterPublishedLateID)
	})

	t.Run("input modality", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{InputModality: modality.Image})
		require.ElementsMatch(t, []ulid.ULID{apiv2testdata.ModelFilterImageAudioID}, ids)
	})

	t.Run("output modality", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{OutputModality: modality.Audio})
		require.ElementsMatch(t, []ulid.ULID{apiv2testdata.ModelFilterImageAudioID}, ids)
	})

	t.Run("context size above", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{ContextSizeAbove: 10000})
		require.Contains(t, ids, apiv2testdata.ModelFilterContextLargeID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterContextSmallID, apiv2testdata.ModelFilterBaselineID)
	})

	t.Run("input cost limit", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{InputCostLimit: 0.05})
		require.Contains(t, ids, apiv2testdata.ModelFilterCheapID, apiv2testdata.ModelFilterBaselineID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterExpensiveID)
	})

	t.Run("output cost limit", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{OutputCostLimit: 0.05})
		require.Contains(t, ids, apiv2testdata.ModelFilterCheapID, apiv2testdata.ModelFilterBaselineID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterExpensiveID)
	})

	t.Run("tpm limit", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{TPMLimit: 5000})
		require.Contains(t, ids, apiv2testdata.ModelFilterLimitsHighID, apiv2testdata.ModelFilterBaselineID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterLimitsLowID)
	})

	t.Run("rpm limit", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{RPMLimit: 500})
		require.Contains(t, ids, apiv2testdata.ModelFilterLimitsHighID, apiv2testdata.ModelFilterBaselineID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterLimitsLowID)
	})

	t.Run("is moderated true", func(t *testing.T) {
		moderated := true
		ids := listIDs(&api.ModelListQuery{IsModerated: &moderated})
		require.ElementsMatch(t, []ulid.ULID{apiv2testdata.ModelFilterModeratedID}, ids)
	})

	t.Run("is moderated false", func(t *testing.T) {
		moderated := false
		ids := listIDs(&api.ModelListQuery{IsModerated: &moderated})
		require.Contains(t, ids, apiv2testdata.ModelFilterUnmoderatedID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterModeratedID, apiv2testdata.ModelFilterBaselineID)
	})

	t.Run("api type", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{APIType: provider.APITypeOpenAIChatCompletions})
		require.ElementsMatch(t, []ulid.ULID{apiv2testdata.ModelFilterAPICompletionsID}, ids)

		ids = listIDs(&api.ModelListQuery{APIType: provider.APITypeMock})
		require.Contains(t, ids, apiv2testdata.ModelFilterAPIMockID, apiv2testdata.ModelFilterBaselineID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterAPICompletionsID)
	})

	t.Run("auth type", func(t *testing.T) {
		ids := listIDs(&api.ModelListQuery{AuthType: auth.TypeToken})
		require.ElementsMatch(t, []ulid.ULID{apiv2testdata.ModelFilterAuthTokenID}, ids)

		ids = listIDs(&api.ModelListQuery{AuthType: auth.TypeAPIKey})
		require.Contains(t, ids, apiv2testdata.ModelFilterAuthAPIKeyID, apiv2testdata.ModelFilterBaselineID)
		require.NotContains(t, ids, apiv2testdata.ModelFilterAuthTokenID)
	})

	t.Run("page size and offset", func(t *testing.T) {
		rows, err := st.ListModels(ctx, (&api.ModelListQuery{
			PageQuery: paging.PageQuery{PageSize: 1, Offset: 0, OrderBy: []string{"slug"}},
		}).Filter("slug"))
		require.NoError(t, err)
		require.Len(t, rows, 1)

		rows, err = st.ListModels(ctx, (&api.ModelListQuery{
			PageQuery: paging.PageQuery{PageSize: 1, Offset: 1, OrderBy: []string{"slug"}},
		}).Filter("slug"))
		require.NoError(t, err)
		require.Len(t, rows, 1)
		require.NotEqual(t, rows[0].ID, apiv2testdata.ModelFilterBaselineID)
	})
}

func TestModelListQueryFilterClause(t *testing.T) {
	restricted := true
	query := &api.ModelListQuery{
		Restricted:       &restricted,
		ProviderID:       ulid.Make(),
		Author:           "Alice",
		PublishedAfter:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		PublishedBefore:  time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		InputModality:    modality.Text,
		OutputModality:   modality.Image,
		ContextSizeAbove: 1000,
		InputCostLimit:   0.01,
		OutputCostLimit:  0.02,
		TPMLimit:         100,
		RPMLimit:         200,
		IsModerated:      &restricted,
		APIType:          provider.APITypeMock,
		AuthType:         auth.TypeToken,
	}

	clause := query.Filter().Clause()
	require.Contains(t, clause, "WHERE restricted IS TRUE")
	require.Contains(t, clause, "AND provider_id =")
	require.Contains(t, clause, "AND author =")
	require.Contains(t, clause, "AND (published >= ")
	require.Contains(t, clause, "OR published <= ")
	require.Contains(t, clause, "AND input_modality &")
	require.Contains(t, clause, "AND output_modality &")
	require.Contains(t, clause, "AND context_size >=")
	require.Contains(t, clause, "AND input_cost <=")
	require.Contains(t, clause, "AND output_cost <=")
	require.Contains(t, clause, "AND tpm_limit >=")
	require.Contains(t, clause, "AND rpm_limit >=")
	require.Contains(t, clause, "AND is_moderated IS TRUE")
	require.Contains(t, clause, "AND api_type =")
	require.Contains(t, clause, "AND auth_type =")
	require.Len(t, query.Filter().Params(), 13)

	query.PublishedAfter = time.Time{}
	clause = query.Filter().Clause()
	require.NotContains(t, clause, " published >= ")
	require.Contains(t, clause, "AND published <= ")

	query.PublishedAfter = query.PublishedBefore
	query.PublishedBefore = time.Time{}
	clause = query.Filter().Clause()
	require.Contains(t, clause, "AND published >= ")
	require.NotContains(t, clause, " published <= ")
}

func TestNewModelParametersLegacyObject(t *testing.T) {
	model := &models.Model{
		Parameters: fields.NullJSONB{
			Valid: true,
			JSONB: fields.JSONB(`{
				"parameters":[
					{"tag":"temperature","display":"Temperature","category":"parameter"},
					{"tag":"tools","display":"Tools","category":"capability"}
				],
				"capabilities":[{"tag":"tools","display":"Tools"}]
			}`),
		},
	}
	experiment := &models.Experiment{
		Parameters: fields.NullJSONB{
			Valid: true,
			JSONB: fields.JSONB(`{"temperature":0.4}`),
		},
	}

	out, err := api.NewModelParameters(model, experiment)
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Equal(t, params.Temperature, out[0].Tag)
	require.Equal(t, 0.4, out[0].Value)
	require.True(t, out[0].Enabled)
}
