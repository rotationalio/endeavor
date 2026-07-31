package catalog

import (
	"context"
	"time"

	horizoncatalog "go.rtnl.ai/endeavor/pkg/horizon/catalog"
	"go.rtnl.ai/endeavor/pkg/horizon/catalog/governance"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/radish"
	radishmodels "go.rtnl.ai/radish/models"
	"go.rtnl.ai/ulid"
)

// FromCatalogForTest forwards to FromCatalog with a fresh license cache for external tests.
func FromCatalogForTest(src horizoncatalog.Model, provider *models.Provider) (*models.Model, error) {
	return FromCatalog(src, provider, newLicenseCache())
}

// FromCatalogWithLicenseForTest maps src using a pre-resolved license slug for external tests.
func FromCatalogWithLicenseForTest(src horizoncatalog.Model, provider *models.Provider, licenseName string, licenseID ulid.ULID) (*models.Model, error) {
	cache := newLicenseCache()
	cache.remember(slugify.Slugify(licenseName), licenseID)
	return FromCatalog(src, provider, cache)
}

// MergeFromCatalogForTest forwards to MergeFromCatalog with a fresh license cache for external tests.
func MergeFromCatalogForTest(dst *models.Model, src horizoncatalog.Model, provider *models.Provider) {
	MergeFromCatalog(dst, src, provider, newLicenseCache())
}

// ShouldQueueProviderSyncForTest forwards to shouldQueueProviderSync for external tests.
func ShouldQueueProviderSyncForTest(provider *models.Provider, interval time.Duration, startup bool) bool {
	return shouldQueueProviderSync(provider, interval, startup)
}

// PolicyAppliesToProviderForTest forwards to policyAppliesToProvider for external tests.
func PolicyAppliesToProviderForTest(policy *models.ModelGovernancePolicy, providerID ulid.ULID) bool {
	return policyAppliesToProvider(policy, providerID)
}

// StorePolicyToGovernanceForTest forwards to storePolicyToGovernance for external tests.
func StorePolicyToGovernanceForTest(policy *models.ModelGovernancePolicy) governance.Policy {
	return storePolicyToGovernance(policy)
}

// PolicyIDsFromCatalogForTest forwards to policyIDsFromCatalog for external tests.
func PolicyIDsFromCatalogForTest(cat horizoncatalog.Model) map[ulid.ULID]struct{} {
	return policyIDsFromCatalog(cat)
}

// RunSyncControllerForTest runs the catalog sync controller worker for external tests.
func RunSyncControllerForTest(ctx context.Context, st *store.Store, taskID int64, attempts int16, task SyncControllerTask) error {
	w := &syncControllerWorker{store: st}
	return w.Do(ctx, &radish.TaskInfo[*SyncControllerTask]{
		TaskMeta: &radishmodels.TaskMeta{ID: taskID, Attempts: attempts},
		Task:     &task,
	})
}
