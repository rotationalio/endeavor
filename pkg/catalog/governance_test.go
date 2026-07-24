package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/catalog"
	horizoncatalog "go.rtnl.ai/endeavor/pkg/horizon/catalog"
	"go.rtnl.ai/endeavor/pkg/horizon/catalog/governance"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// TestPolicyAppliesToProvider verifies global policies match any provider, scoped
// policies match only their provider_id, and other providers are excluded.
func TestPolicyAppliesToProvider(t *testing.T) {
	t.Parallel()

	providerID := ulid.Make()
	global := &models.ModelGovernancePolicy{Name: "global"}
	scoped := &models.ModelGovernancePolicy{
		Name:       "scoped",
		ProviderID: ulid.NullULID{ULID: providerID, Valid: true},
	}
	other := &models.ModelGovernancePolicy{
		Name:       "other",
		ProviderID: ulid.NullULID{ULID: ulid.Make(), Valid: true},
	}

	require.True(t, catalog.PolicyAppliesToProviderForTest(global, providerID))
	require.True(t, catalog.PolicyAppliesToProviderForTest(scoped, providerID))
	require.False(t, catalog.PolicyAppliesToProviderForTest(other, providerID))
}

// TestStorePolicyToGovernance verifies store policy rows convert to horizon
// governance policies with ID, name, and constraints unchanged.
func TestStorePolicyToGovernance(t *testing.T) {
	t.Parallel()

	policyID := ulid.Make()
	row := &models.ModelGovernancePolicy{
		Name:        "deny-commercial",
		Constraints: []byte(`{"license":"commercial"}`),
	}
	row.ID = policyID

	out := catalog.StorePolicyToGovernanceForTest(row)
	require.Equal(t, policyID, out.ID)
	require.Equal(t, row.Name, out.Name)
	require.JSONEq(t, string(row.Constraints), string(out.Constraints))
}

// TestPolicyIDsFromCatalog verifies non-zero policy IDs are collected from
// catalog models returned by a provider fetch.
func TestPolicyIDsFromCatalog(t *testing.T) {
	t.Parallel()

	policyID := ulid.Make()
	ids := catalog.PolicyIDsFromCatalogForTest(horizoncatalog.Model{
		Policies: []governance.Policy{{ID: policyID, Name: "policy"}},
	})
	require.Len(t, ids, 1)
	_, ok := ids[policyID]
	require.True(t, ok)
}
