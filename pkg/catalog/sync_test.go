package catalog_test

import (
	"context"
	"errors"

	"go.rtnl.ai/endeavor/pkg/catalog"
	"go.rtnl.ai/endeavor/pkg/enum"
	horizoncatalog "go.rtnl.ai/endeavor/pkg/horizon/catalog"
	"go.rtnl.ai/endeavor/pkg/horizon/catalog/governance"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// TestSyncProvider_createsUpdatesAndRemoves verifies sync creates models from the catalog,
// updates changed metadata, adds new models, and deletes models absent from the catalog.
func (s *catalogSuite) TestSyncProvider_createsUpdatesAndRemoves() {
	ctx := s.Context()
	provider := s.createMockProviderWithCredential()
	mc := s.mockCatalogClient(provider)

	mc.OnFetch = func(ctx context.Context, policies ...governance.Policy) ([]horizoncatalog.Model, error) {
		return []horizoncatalog.Model{
			{Name: "Alpha", Slug: "alpha", Description: "first"},
			{Name: "Gamma", Slug: "gamma", Description: "to be deleted"},
		}, nil
	}

	resp, err := catalog.SyncProvider(ctx, s.Store, provider.ID)
	s.Require().NoError(err)
	s.Require().True(resp.Success, resp.Error)
	s.Equal(types.StatusConnected, resp.Status)

	bySlug := s.modelsBySlug(ctx, provider.ID)
	s.Len(bySlug, 2)
	s.Equal("first", bySlug["alpha"].Description.String)
	s.Equal("to be deleted", bySlug["gamma"].Description.String)

	mc.OnFetch = func(ctx context.Context, policies ...governance.Policy) ([]horizoncatalog.Model, error) {
		return []horizoncatalog.Model{
			{Name: "Alpha", Slug: "alpha", Description: "updated"},
			{Name: "Beta", Slug: "beta"},
		}, nil
	}

	resp, err = catalog.SyncProvider(ctx, s.Store, provider.ID)
	s.Require().NoError(err)
	s.Require().True(resp.Success, resp.Error)
	s.Equal(types.StatusConnected, resp.Status)

	bySlug = s.modelsBySlug(ctx, provider.ID)
	s.Len(bySlug, 2)
	s.Equal("updated", bySlug["alpha"].Description.String)
	s.Equal("Beta", bySlug["beta"].Name)
	s.NotContains(bySlug, "gamma")
}

// TestSyncProvider_reconcilesSluglessModelsBySlugifiedName verifies models without
// catalog slugs reconcile against slugified names across repeated syncs.
func (s *catalogSuite) TestSyncProvider_reconcilesSluglessModelsBySlugifiedName() {
	ctx := s.Context()
	provider := s.createMockProviderWithCredential()
	mc := s.mockCatalogClient(provider)

	mc.OnFetch = func(ctx context.Context, policies ...governance.Policy) ([]horizoncatalog.Model, error) {
		return []horizoncatalog.Model{
			{Name: "My Model", Description: "first"},
		}, nil
	}

	resp, err := catalog.SyncProvider(ctx, s.Store, provider.ID)
	s.Require().NoError(err)
	s.Require().True(resp.Success, resp.Error)

	bySlug := s.modelsBySlug(ctx, provider.ID)
	s.Len(bySlug, 1)
	s.Equal("first", bySlug["my-model"].Description.String)

	mc.OnFetch = func(ctx context.Context, policies ...governance.Policy) ([]horizoncatalog.Model, error) {
		return []horizoncatalog.Model{
			{Name: "My Model", Description: "updated"},
		}, nil
	}

	resp, err = catalog.SyncProvider(ctx, s.Store, provider.ID)
	s.Require().NoError(err)
	s.Require().True(resp.Success, resp.Error)

	bySlug = s.modelsBySlug(ctx, provider.ID)
	s.Len(bySlug, 1)
	s.Equal("updated", bySlug["my-model"].Description.String)
}

// TestSyncProvider_loadsProviderScopedGovernancePolicies verifies sync passes global
// and matching provider-scoped policies to catalog fetch while excluding others.
func (s *catalogSuite) TestSyncProvider_loadsProviderScopedGovernancePolicies() {
	ctx := s.Context()
	provider := s.createMockProviderWithCredential()
	mc := s.mockCatalogClient(provider)

	global := &models.ModelGovernancePolicy{
		Name:        "global",
		PolicyType:  enum.PolicyTypeLicense,
		Constraints: []byte(`{"includes":["MIT"]}`),
		Active:      true,
	}
	scoped := &models.ModelGovernancePolicy{
		Name:        "scoped",
		PolicyType:  enum.PolicyTypeLicense,
		ProviderID:  ulid.NullULID{ULID: provider.ID, Valid: true},
		Constraints: []byte(`{"excludes":["commercial"]}`),
		Active:      true,
	}
	otherProvider := storesuite.NewProvider()
	otherProvider.ProviderType = types.ProviderTypeMock
	otherProvider.APIType = types.APITypeMock
	s.Require().NoError(s.Store.CreateProvider(ctx, otherProvider))
	other := &models.ModelGovernancePolicy{
		Name:        "other",
		PolicyType:  enum.PolicyTypeLicense,
		ProviderID:  ulid.NullULID{ULID: otherProvider.ID, Valid: true},
		Constraints: []byte(`{"excludes":["other"]}`),
		Active:      true,
	}
	s.Require().NoError(s.Store.CreateModelGovernancePolicy(ctx, global))
	s.Require().NoError(s.Store.CreateModelGovernancePolicy(ctx, scoped))
	s.Require().NoError(s.Store.CreateModelGovernancePolicy(ctx, other))

	var fetched []governance.Policy
	mc.OnFetch = func(ctx context.Context, policies ...governance.Policy) ([]horizoncatalog.Model, error) {
		fetched = policies
		return []horizoncatalog.Model{{Name: "Alpha", Slug: "alpha"}}, nil
	}

	resp, err := catalog.SyncProvider(ctx, s.Store, provider.ID)
	s.Require().NoError(err)
	s.Require().True(resp.Success, resp.Error)
	s.Require().Len(fetched, 2)

	got := make(map[ulid.ULID]struct{}, len(fetched))
	for _, policy := range fetched {
		got[policy.ID] = struct{}{}
	}
	s.Contains(got, global.ID)
	s.Contains(got, scoped.ID)
	s.NotContains(got, other.ID)
}

// TestSyncProvider_reconcilesRestrictions verifies sync adds and removes model
// restrictions based on governance policies attached to catalog models.
func (s *catalogSuite) TestSyncProvider_reconcilesRestrictions() {
	ctx := s.Context()
	provider := s.createMockProviderWithCredential()
	mc := s.mockCatalogClient(provider)

	policy := &models.ModelGovernancePolicy{
		Name:        "deny-commercial",
		PolicyType:  enum.PolicyTypeLicense,
		Constraints: []byte(`{"excludes":["commercial"]}`),
		Active:      true,
	}
	s.Require().NoError(s.Store.CreateModelGovernancePolicy(ctx, policy))
	govPolicy := catalog.StorePolicyToGovernanceForTest(policy)

	mc.OnFetch = func(ctx context.Context, policies ...governance.Policy) ([]horizoncatalog.Model, error) {
		return []horizoncatalog.Model{{
			Name:     "Alpha",
			Slug:     "alpha",
			Policies: []governance.Policy{govPolicy},
		}}, nil
	}

	resp, err := catalog.SyncProvider(ctx, s.Store, provider.ID)
	s.Require().NoError(err)
	s.Require().True(resp.Success, resp.Error)

	bySlug := s.modelsBySlug(ctx, provider.ID)
	s.Require().Len(bySlug, 1)
	s.Equal([]ulid.ULID{policy.ID}, s.restrictionIDs(ctx, bySlug["alpha"].ID))

	mc.OnFetch = func(ctx context.Context, policies ...governance.Policy) ([]horizoncatalog.Model, error) {
		return []horizoncatalog.Model{
			{Name: "Alpha", Slug: "alpha"},
		}, nil
	}

	resp, err = catalog.SyncProvider(ctx, s.Store, provider.ID)
	s.Require().NoError(err)
	s.Require().True(resp.Success, resp.Error)

	bySlug = s.modelsBySlug(ctx, provider.ID)
	s.Require().Len(bySlug, 1)
	s.Empty(s.restrictionIDs(ctx, bySlug["alpha"].ID))
}

// TestSyncProvider_fetchErrorPersistsStatus verifies catalog fetch failures update
// provider status and return a failed ProviderStatusResponse.
func (s *catalogSuite) TestSyncProvider_fetchErrorPersistsStatus() {
	ctx := s.Context()
	provider := s.createMockProviderWithCredential()
	mc := s.mockCatalogClient(provider)

	mc.OnFetch = func(ctx context.Context, policies ...governance.Policy) ([]horizoncatalog.Model, error) {
		return nil, errors.New("401 Unauthorized")
	}

	resp, err := catalog.SyncProvider(ctx, s.Store, provider.ID)
	s.Require().NoError(err)
	s.False(resp.Success)
	s.Equal(types.StatusAuthRequired, resp.Status)

	updated, err := s.Store.RetrieveProvider(ctx, provider.ID)
	s.Require().NoError(err)
	s.Equal(types.StatusAuthRequired, updated.Status)
}

// Returns a map of models by slug for a given provider ID.
func (s *catalogSuite) modelsBySlug(ctx context.Context, providerID ulid.ULID) map[string]*models.Model {
	rows, err := s.Store.ListModels(ctx, filter.Where("provider_id", filter.Eq, providerID))
	s.Require().NoError(err)

	out := make(map[string]*models.Model, len(rows))
	for _, m := range rows {
		out[m.Slug] = m
	}
	return out
}

// restrictionIDs returns governance policy IDs restricting a model.
func (s *catalogSuite) restrictionIDs(ctx context.Context, modelID ulid.ULID) []ulid.ULID {
	var ids []ulid.ULID
	err := s.Store.WithReadOnly(ctx, func(tx *store.Txn) error {
		cursor, err := tx.ListModelRestrictions(modelID)
		if err != nil {
			return err
		}
		defer cursor.CloseRows()
		for cursor.Next() {
			row, err := cursor.Model()
			if err != nil {
				return err
			}
			if row != nil {
				ids = append(ids, row.ID)
			}
		}
		return nil
	})
	s.Require().NoError(err)
	return ids
}
