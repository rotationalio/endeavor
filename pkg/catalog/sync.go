package catalog

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/catalog"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

var catalogTracer = otel.Tracer("go.rtnl.ai/endeavor/catalog")

//===============================================
// Public API
//===============================================

// SyncProvider synchronously syncs a provider catalog and returns the operation status.
func SyncProvider(ctx context.Context, st *store.Store, providerID ulid.ULID) (api.ProviderStatusResponse, error) {
	s := &providerSyncer{Store: st, ProviderID: providerID}
	status, err := s.sync(ctx)
	var fetchErr *catalogFetchError
	if errors.As(err, &fetchErr) {
		return api.NewProviderStatusResponse(fetchErr.status, fetchErr.err), nil
	}
	return api.NewProviderStatusResponse(status, err), nil
}

//===============================================
// Provider syncer
//===============================================

// providerSyncer syncs one provider catalog into the store.
type providerSyncer struct {
	Store      *store.Store
	ProviderID ulid.ULID
}

// run executes a provider sync for background workers. Fetch failures are not retried.
func (s *providerSyncer) run(ctx context.Context) error {
	_, err := s.sync(ctx)
	var fetchErr *catalogFetchError
	if errors.As(err, &fetchErr) {
		return nil
	}
	return err
}

// sync fetches the provider catalog and applies create/update/delete changes in the store.
func (s *providerSyncer) sync(ctx context.Context) (status provider.Status, err error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, catalogTracer, "catalog.provider.sync",
		trace.WithAttributes(attrs.ULID(resource.Provider, s.ProviderID)))
	defer func() { spanEnd("provider catalog sync completed", err) }()

	if s.Store == nil {
		return provider.StatusError, errors.ErrStoreRequired
	}

	var (
		p            *models.Provider
		providerCred *models.ProviderCredential
		catalog      []catalog.Model
		policies     []*models.ModelGovernancePolicy
	)

	if p, err = s.Store.RetrieveProvider(ctx, s.ProviderID); err != nil {
		return provider.StatusError, err
	}

	// Resolve the persisted credential before constructing the Horizon client.
	var creds *credentials.Credentials
	if providerCred, creds, err = s.loadDefaultCredential(ctx, p.ID); err != nil {
		return provider.StatusError, err
	}
	conf := provider.Config{
		Credentials:       creds,
		ID:                p.ID,
		APIType:           p.APIType,
		InferenceEndpoint: p.Endpoint,
		ProviderType:      p.ProviderType,
		CatalogEndpoint:   p.CatalogURL,
	}

	var providerClient provider.Provider
	if providerClient, err = provider.New(conf); err != nil {
		return provider.StatusError, err
	}

	// TODO: return an iterator type here instead of a list of models so we can
	// use pagination or streaming on the catalog fetch client
	if catalog, err = providerClient.FetchCatalog(ctx); err != nil {
		status = catalogStatus(err)
		if perr := s.persistStatus(ctx, p, providerCred, status); perr != nil {
			return status, perr
		}
		return status, &catalogFetchError{status: status, err: err}
	}

	// Load governance policies for thr
	if policies, err = loadGovernancePolicies(ctx, s.Store, s.ProviderID); err != nil {
		return provider.StatusError, err
	}

	// Sync the catalog with the store and apply policy restrictions
	if err = s.applyCatalog(ctx, p, catalog, policies); err != nil {
		return provider.StatusError, err
	}

	if err = s.persistStatus(ctx, p, providerCred, provider.StatusConnected); err != nil {
		return provider.StatusConnected, err
	}
	return provider.StatusConnected, nil
}

// loadDefaultCredential loads the provider's is_default credential from coffer.
func (s *providerSyncer) loadDefaultCredential(ctx context.Context, providerID ulid.ULID) (*models.ProviderCredential, *credentials.Credentials, error) {
	providerCred, err := s.Store.RetrieveDefaultProviderCredential(ctx, providerID)
	if err != nil {
		return nil, nil, err
	}

	creds, err := credentials.Load(ctx, coffer.ProviderCredentialsNamespace, providerCred.SecretID)
	if err != nil {
		return nil, nil, err
	}
	return providerCred, creds, nil
}

// persistStatus updates provider and default credential status when they differ.
func (s *providerSyncer) persistStatus(ctx context.Context, provider *models.Provider, providerCred *models.ProviderCredential, status provider.Status) error {
	if provider != nil && provider.Status != status {
		if err := s.Store.UpdateProviderStatus(ctx, provider.ID, status); err != nil {
			return err
		}
	}
	if providerCred != nil && providerCred.Status != status {
		if err := s.Store.UpdateProviderCredentialStatus(ctx, provider.ID, providerCred.SecretID, status); err != nil {
			return err
		}
	}
	return nil
}

//===============================================
// Catalog apply transaction
//===============================================

// applyCatalog diffs the fetched catalog against stored models in a single write transaction.
// TODO: make this deal with iterators/cursors instead of loading all models into memory
func (s *providerSyncer) applyCatalog(ctx context.Context, provider *models.Provider, models []catalog.Model, policies []*models.ModelGovernancePolicy) error {
	return s.Store.WithTx(ctx, nil, func(tx *store.Txn) error {
		licenses, err := preloadLicenses(tx)
		if err != nil {
			return err
		}

		existing, err := listProviderModels(tx, provider.ID)
		if err != nil {
			return err
		}

		desiredBySlug := make(map[string]catalog.Model, len(models))
		for _, model := range models {
			if slug := catalogSlug(model); slug != "" {
				desiredBySlug[slug] = model
			}
		}

		for slug, cat := range desiredBySlug {
			if err = ensureCatalogLicense(tx, licenses, cat); err != nil {
				return err
			}

			if stored, ok := existing[slug]; ok {
				if err = s.updateModel(ctx, tx, provider, stored, cat, licenses, policies); err != nil {
					return err
				}
				delete(existing, slug)
				continue
			}

			if err = s.createModel(ctx, tx, provider, cat, licenses, policies); err != nil {
				return err
			}
		}

		for _, stored := range existing {
			if err = s.deleteModel(tx, stored); err != nil {
				return err
			}
		}

		return tx.UpdateProviderCatalogCached(sql.Named("id", provider.ID), time.Now())
	})
}

// listProviderModels indexes existing store models for a provider by slug.
func listProviderModels(tx *store.Txn, providerID ulid.ULID) (map[string]*models.Model, error) {
	cursor, err := tx.ListModels(filter.Where("provider_id", filter.Eq, providerID))
	if err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	out := make(map[string]*models.Model)
	for cursor.Next() {
		var row *models.Model
		if row, err = cursor.Model(); err != nil {
			return nil, err
		}
		if row == nil || row.Slug == "" {
			continue
		}
		copied := *row
		out[row.Slug] = &copied
	}
	return out, nil
}

// preloadLicenses loads all license rows into a slug-indexed cache for the sync transaction.
func preloadLicenses(tx *store.Txn) (*licenseCache, error) {
	cache := newLicenseCache()
	cursor, err := tx.ListLicenses(&filter.Filter{})
	if err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	for cursor.Next() {
		var row *models.License
		if row, err = cursor.Model(); err != nil {
			return nil, err
		}
		if row == nil {
			continue
		}
		cache.remember(row.Slug, row.ID)
	}
	return cache, nil
}

// ensureCatalogLicense creates missing license rows referenced by catalog models.
func ensureCatalogLicense(tx *store.Txn, licenses *licenseCache, cat catalog.Model) error {
	if licenses == nil || cat.License == "" {
		return nil
	}
	if _, ok := licenses.resolve(cat.License); ok {
		return nil
	}

	license := &models.License{Name: cat.License}
	if _, err := tx.CreateLicense(license); err != nil {
		return err
	}
	licenses.remember(license.Slug, license.ID)
	return nil
}

//===============================================
// Model mutations
//===============================================

func (s *providerSyncer) createModel(ctx context.Context, tx *store.Txn, provider *models.Provider, cat catalog.Model, licenses *licenseCache, policies []*models.ModelGovernancePolicy) error {
	model, err := FromCatalog(cat, provider, licenses, policies)
	if err != nil {
		return err
	}
	if _, err = tx.CreateModel(model); err != nil {
		return err
	}
	return syncRestrictions(ctx, tx, model)
}

func (s *providerSyncer) updateModel(ctx context.Context, tx *store.Txn, provider *models.Provider, stored *models.Model, cat catalog.Model, licenses *licenseCache, policies []*models.ModelGovernancePolicy) error {
	desired := *stored
	MergeFromCatalog(&desired, cat, provider, licenses, policies)

	if !stored.MetadataEqual(&desired) {
		if err := tx.UpdateModel(&desired); err != nil {
			return err
		}
		*stored = desired
	}
	return syncRestrictions(ctx, tx, stored)
}

// deleteModel removes models absent from the catalog. FK-restricted rows are marked restricted instead.
func (s *providerSyncer) deleteModel(tx *store.Txn, stored *models.Model) error {
	if _, err := tx.DeleteModel(stored.ID); err != nil {
		if errors.Is(err, errors.ErrDeleteRestricted) || errors.Is(err, errors.TidalErrDeleteRestricted) {
			stored.Restricted = true
			return tx.UpdateModel(stored)
		}
		return err
	}
	return nil
}

//===============================================
// Restriction reconciliation
//===============================================

// syncRestrictions reconciles model_restrictions with policy IDs from the catalog fetch.
func syncRestrictions(ctx context.Context, tx *store.Txn, model *models.Model) error {
	desired := make(map[ulid.ULID]struct{})
	for _, policy := range model.RestrictedBy {
		desired[policy.ID] = struct{}{}
	}

	existing, err := listRestrictionIDs(tx, model.ID)
	if err != nil {
		return err
	}

	for id := range desired {
		if _, ok := existing[id]; ok {
			continue
		}
		if err = tx.RestrictModel(model.ID, id); err != nil {
			rlog.ErrorAttrs(ctx, "could not restrict model",
				slog.Any("err", err),
				slog.String("model_id", model.ID.String()),
			)
			return err
		}
	}

	for id := range existing {
		if _, ok := desired[id]; ok {
			continue
		}
		if err = tx.DeleteModelRestriction(model.ID, id); err != nil {
			return err
		}
	}
	return nil
}

// listRestrictionIDs returns the policy IDs currently restricting a model.
func listRestrictionIDs(tx *store.Txn, modelID ulid.ULID) (map[ulid.ULID]struct{}, error) {
	cursor, err := tx.ListModelRestrictions(modelID)
	if err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	out := make(map[ulid.ULID]struct{})
	for cursor.Next() {
		var row *models.ModelGovernancePolicy
		if row, err = cursor.Model(); err != nil {
			return nil, err
		}
		if row == nil {
			continue
		}
		out[row.ID] = struct{}{}
	}
	return out, nil
}
