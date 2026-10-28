package catalog_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"go.rtnl.ai/endeavor/pkg/catalog"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Sync creates, updates, and removes models using the stored provider credential.
func (s *catalogSuite) TestSyncProviderReconcilesCatalog() {
	payload := `{"data":[{"id":"alpha","name":"Alpha","description":"first"},{"id":"gamma","name":"Gamma"},{"name":"My Model","description":"first"}]}`
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Equal("Bearer test-key", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, payload)
	}))
	defer remote.Close()
	p := s.createProviderWithCredential(remote.URL + "/models")
	ctx := s.Context()

	// Load the first catalog, then replace it with changed and new models.
	response, err := catalog.SyncProvider(ctx, s.Store, p.ID)
	s.Require().NoError(err)
	s.Require().True(response.Success, response.Error)
	before := s.modelsBySlug(ctx, p.ID)
	s.Require().Len(before, 3)
	s.Equal("first", before["alpha"].Description.String)
	payload = `{"data":[{"id":"alpha","name":"Alpha","description":"updated"},{"id":"beta","name":"Beta"},{"name":"My Model","description":"updated"}]}`
	response, err = catalog.SyncProvider(ctx, s.Store, p.ID)
	s.Require().NoError(err)
	s.Require().True(response.Success, response.Error)
	after := s.modelsBySlug(ctx, p.ID)
	s.Require().Len(after, 3)
	s.Equal(before["alpha"].ID, after["alpha"].ID)
	// Slugless models use their name consistently across refreshes.
	s.Equal(before["my-model"].ID, after["my-model"].ID)
	s.Equal("updated", after["my-model"].Description.String)
	s.Equal("updated", after["alpha"].Description.String)
	s.Equal("Beta", after["beta"].Name)
	s.NotContains(after, "gamma")
}

// Authentication failures update both provider and credential status.
func (s *catalogSuite) TestSyncProviderPersistsAuthFailure() {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Equal("Bearer test-key", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":{"message":"unauthorized"}}`)
	}))
	defer remote.Close()
	p := s.createProviderWithCredential(remote.URL + "/models")
	ctx := s.Context()
	response, err := catalog.SyncProvider(ctx, s.Store, p.ID)
	s.Require().NoError(err)
	s.False(response.Success)
	s.Equal(provider.StatusAuthRequired, response.Status)
	updated, err := s.Store.RetrieveProvider(ctx, p.ID)
	s.Require().NoError(err)
	s.Equal(provider.StatusAuthRequired, updated.Status)
	credential, err := s.Store.RetrieveDefaultProviderCredential(ctx, p.ID)
	s.Require().NoError(err)
	s.Equal(provider.StatusAuthRequired, credential.Status)
}

// TestSyncProvider_loadsProviderScopedGovernancePolicies verifies sync passes global
// and matching provider-scoped policies to catalog fetch while excluding others.
func (s *catalogSuite) TestSyncProvider_loadsProviderScopedGovernancePolicies() {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Equal("Bearer test-key", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[{"id":"alpha","name":"Alpha","description":"first","pricing":{"prompt": "0.0005"}}]}`)
	}))
	defer remote.Close()

	p := s.createProviderWithCredential(remote.URL + "/models")
	ctx := s.Context()

	global := &models.ModelGovernancePolicy{
		Name:        "global",
		PolicyType:  enum.PolicyTypeLicense,
		Constraints: []byte(`{"excludes":["MIT"]}`),
		Active:      true,
	}
	scoped := &models.ModelGovernancePolicy{
		Name:        "scoped",
		PolicyType:  enum.PolicyTypeLicense,
		ProviderID:  ulid.NullULID{ULID: p.ID, Valid: true},
		Constraints: []byte(`{"excludes":["commercial"]}`),
		Active:      true,
	}
	otherProvider := storesuite.NewProvider()
	otherProvider.ProviderType = provider.ProviderTypeMock
	otherProvider.APIType = provider.APITypeMock
	s.Require().NoError(s.Store.CreateProvider(ctx, otherProvider))

	// This policy should be ignored because it's for a different provider.
	other := &models.ModelGovernancePolicy{
		Name:        "other",
		PolicyType:  enum.PolicyTypeModel,
		ProviderID:  ulid.NullULID{ULID: otherProvider.ID, Valid: true},
		Constraints: []byte(`{"input_cost": {"max": 0.0001}}`),
		Active:      true,
	}
	s.Require().NoError(s.Store.CreateModelGovernancePolicy(ctx, global))
	s.Require().NoError(s.Store.CreateModelGovernancePolicy(ctx, scoped))
	s.Require().NoError(s.Store.CreateModelGovernancePolicy(ctx, other))

	// The model passes the global and provider-scoped policy
	resp, err := catalog.SyncProvider(ctx, s.Store, p.ID)
	s.Require().NoError(err)
	s.Require().True(resp.Success, resp.Error)
	bySlug := s.modelsBySlug(ctx, p.ID)
	s.Require().Len(bySlug, 1)
	s.Empty(s.restrictionIDs(ctx, bySlug["alpha"].ID))
}

// TestSyncProvider_reconcilesRestrictions verifies sync adds and removes model
// restrictions based on governance policies attached to catalog models.
func (s *catalogSuite) TestSyncProvider_reconcilesRestrictions() {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Equal("Bearer test-key", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[{"id":"alpha","name":"Alpha","description":"first","context_length": 2048}]}`)
	}))
	defer remote.Close()

	p := s.createProviderWithCredential(remote.URL + "/models")
	ctx := s.Context()

	policy := &models.ModelGovernancePolicy{
		Name:        "context-size",
		PolicyType:  enum.PolicyTypeModel,
		Constraints: []byte(`{"context_size": {"max": 1024}}`),
		Active:      true,
	}
	s.Require().NoError(s.Store.CreateModelGovernancePolicy(ctx, policy))

	resp, err := catalog.SyncProvider(ctx, s.Store, p.ID)
	s.Require().NoError(err)
	s.Require().True(resp.Success, resp.Error)

	bySlug := s.modelsBySlug(ctx, p.ID)
	s.Require().Len(bySlug, 1)
	s.Equal([]ulid.ULID{policy.ID}, s.restrictionIDs(ctx, bySlug["alpha"].ID))

	resp, err = catalog.SyncProvider(ctx, s.Store, p.ID)
	s.Require().NoError(err)
	s.Require().True(resp.Success, resp.Error)

	bySlug = s.modelsBySlug(ctx, p.ID)
	s.Require().Len(bySlug, 1)
	s.Empty(s.restrictionIDs(ctx, bySlug["alpha"].ID))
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
