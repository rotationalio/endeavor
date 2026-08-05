package api_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// TestModelGovernancePolicyValidateCreate verifies POST validation requires name,
// a known policy type, and non-empty valid constraints.
func TestModelGovernancePolicyValidateCreate(t *testing.T) {
	t.Parallel()

	active := true
	policy := &api.ModelGovernancePolicy{
		Name:        "Open Source Only",
		PolicyType:  enum.PolicyTypeLicense,
		Constraints: api.NestedJSON(`{"includes":["MIT"]}`),
		Active:      &active,
	}
	require.NoError(t, policy.ValidateCreate())

	policy.Name = ""
	require.Error(t, policy.ValidateCreate())

	policy.Name = "Open Source Only"
	policy.PolicyType = enum.PolicyTypeUnknown
	require.Error(t, policy.ValidateCreate())

	policy.PolicyType = enum.PolicyTypeLicense
	policy.Constraints = nil
	require.Error(t, policy.ValidateCreate())
}

// TestModelGovernancePolicyModelRoundTrip verifies API-to-store conversion and back
// preserves name, description, policy type, provider ID, constraints, and active.
func TestModelGovernancePolicyModelRoundTrip(t *testing.T) {
	t.Parallel()

	active := false
	in := &api.ModelGovernancePolicy{
		Name:        "Cost Ceiling",
		Description: "Limit expensive models",
		PolicyType:  enum.PolicyTypeModel,
		ProviderID:  ulid.Make(),
		Constraints: api.NestedJSON(`{"token_cost_per_million":{"max":1.0}}`),
		Active:      &active,
	}

	out, err := in.Model()
	require.NoError(t, err)
	require.Equal(t, in.Name, out.Name)
	require.Equal(t, in.Description, out.Description)
	require.Equal(t, in.PolicyType, out.PolicyType)
	require.Equal(t, in.ProviderID, out.ProviderID.ULID)
	require.True(t, out.ProviderID.Valid)
	require.JSONEq(t, string(in.Constraints), string(out.Constraints))
	require.False(t, out.Active)

	roundTrip := api.NewModelGovernancePolicy(out)
	require.Equal(t, in.Name, roundTrip.Name)
	require.Equal(t, in.Description, roundTrip.Description)
	require.Equal(t, in.PolicyType, roundTrip.PolicyType)
	require.Equal(t, in.ProviderID, roundTrip.ProviderID)
	require.NotNil(t, roundTrip.Active)
	require.False(t, *roundTrip.Active)
}

// TestModelGovernancePolicyPatchValidate verifies PATCH validates only populated
// fields: active-only passes, empty name and unknown policy type fail, and
// constraints must be valid JSON when provided.
func TestModelGovernancePolicyPatchValidate(t *testing.T) {
	t.Parallel()

	active := false
	require.NoError(t, (&api.ModelGovernancePolicyPatch{Active: &active}).Validate())

	emptyName := ""
	require.Error(t, (&api.ModelGovernancePolicyPatch{Name: &emptyName}).Validate())

	unknown := enum.PolicyTypeUnknown
	require.Error(t, (&api.ModelGovernancePolicyPatch{PolicyType: &unknown}).Validate())

	require.Error(t, (&api.ModelGovernancePolicyPatch{Constraints: api.NestedJSON(`not-json`)}).Validate())

	name := "Updated"
	require.NoError(t, (&api.ModelGovernancePolicyPatch{Name: &name}).Validate())
}

// TestModelGovernancePolicyPatchMergesFields verifies Patch updates only the
// fields present in the request body and leaves all other store fields unchanged.
func TestModelGovernancePolicyPatchMergesFields(t *testing.T) {
	t.Parallel()

	current := &models.ModelGovernancePolicy{
		Name:        "Original",
		Description: "Original description",
		PolicyType:  enum.PolicyTypeLicense,
		Constraints: json.RawMessage(`{"includes":["MIT"]}`),
		Active:      true,
	}

	name := "Updated"
	active := false
	patch := &api.ModelGovernancePolicyPatch{
		Name:   &name,
		Active: &active,
	}
	patch.Patch(current)

	require.Equal(t, "Updated", current.Name)
	require.Equal(t, "Original description", current.Description)
	require.Equal(t, enum.PolicyTypeLicense, current.PolicyType)
	require.False(t, current.Active)
}

// TestModelGovernancePolicyListQueryFilter verifies list query filters build for
// provider ID, only-global, and active=true/false without error.
func TestModelGovernancePolicyListQueryFilter(t *testing.T) {
	t.Parallel()

	providerID := ulid.Make()
	active := true

	q := &api.ModelGovernancePolicyListQuery{
		ProviderID: providerID,
		OnlyGlobal: true,
		Active:     &active,
	}
	f := q.Filter()
	require.NotNil(t, f)

	activeFalse := false
	qActiveFalse := &api.ModelGovernancePolicyListQuery{Active: &activeFalse}
	require.NotNil(t, qActiveFalse.Filter())
}

func TestModelGovernancePolicyListQueryFilterClause(t *testing.T) {
	providerID := ulid.Make()
	active := true
	query := &api.ModelGovernancePolicyListQuery{
		OnlyGlobal: true,
		ProviderID: providerID,
		Active:     &active,
	}

	clause := query.Filter().Clause()
	require.Contains(t, clause, "WHERE provider_id IS NULL AND active IS TRUE")
	require.NotContains(t, clause, "provider_id =")
	require.Len(t, query.Filter().Params(), 0)

	query.OnlyGlobal = false
	clause = query.Filter().Clause()
	require.NotContains(t, clause, "provider_id IS NULL")
	require.Contains(t, clause, "provider_id =")
	require.Contains(t, clause, "AND active IS TRUE")
	require.Len(t, query.Filter().Params(), 1)
}

// TestNewPolicyTypeSelectList verifies the HTMX select list includes every
// available policy type with the expected option values.
func TestNewPolicyTypeSelectList(t *testing.T) {
	t.Parallel()

	out := api.NewPolicyTypeSelectList()
	require.Len(t, out.Types, len(api.AvailablePolicyTypes))
	for _, policyType := range api.AvailablePolicyTypes {
		require.Contains(t, out.Types, &api.PolicyTypeSelect{Value: policyType.String(), Name: policyType.DisplayName()})
	}
}

// TestPolicyFormOptions verifies stand-in form data is returned for license and
// model policy types and nil for unknown types.
func TestPolicyFormOptions(t *testing.T) {
	t.Parallel()

	require.Nil(t, api.NewPolicyFormOptions(enum.PolicyTypeUnknown))

	license := api.NewPolicyFormOptions(enum.PolicyTypeLicense)
	require.NotNil(t, license)
	require.NotNil(t, license.License)
	require.Empty(t, license.License.Includes)
	require.Empty(t, license.License.Excludes)
	require.Nil(t, license.Model)

	model := api.NewPolicyFormOptions(enum.PolicyTypeModel)
	require.NotNil(t, model)
	require.NotNil(t, model.Model)
	require.Nil(t, model.License)
	require.NotNil(t, model.Model.Parameters)
	require.Nil(t, model.Model.Parameters.Min)
	require.Nil(t, model.Model.Parameters.Max)
	require.NotNil(t, model.Model.ContextSize)
	require.Nil(t, model.Model.ContextSize.Min)
	require.Nil(t, model.Model.ContextSize.Max)
	require.NotNil(t, model.Model.TokenCostPerMillion)
	require.Nil(t, model.Model.TokenCostPerMillion.Min)
	require.Nil(t, model.Model.TokenCostPerMillion.Max)
}
