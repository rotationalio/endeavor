package catalog

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/governance"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// loadGovernancePolicies returns global and provider-scoped governance policies
// that are active.
func loadGovernancePolicies(ctx context.Context, st *store.Store, providerID ulid.ULID) ([]*models.ModelGovernancePolicy, error) {
	rows, err := st.ListModelGovernancePolicies(ctx, filter.Where("active", filter.Is, filter.True))
	if err != nil {
		return nil, err
	}

	out := make([]*models.ModelGovernancePolicy, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		full, err := st.RetrieveModelGovernancePolicy(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		if !policyAppliesToProvider(full, providerID) {
			continue
		}
		out = append(out, full)
	}
	return out, nil
}

func addPolicyRestrictions(model *models.Model, policies []*models.ModelGovernancePolicy) (err error) {
	if policies == nil {
		return nil
	}

	var evaluator governance.Evaluator
	for _, mgp := range policies {
		if evaluator, err = governance.NewEvaluator(storePolicyToGovernance(mgp)); err != nil {
			return err
		}
		if evaluator.IsRestricted(model) {
			model.Restricted = true
			model.RestrictedBy = append(model.RestrictedBy, mgp)
		}
	}
	return nil
}

// policyAppliesToProvider reports whether a governance policy is global or scoped to providerID.
func policyAppliesToProvider(policy *models.ModelGovernancePolicy, providerID ulid.ULID) bool {
	if policy == nil {
		return false
	}
	return !policy.ProviderID.Valid || policy.ProviderID.ULID == providerID
}

// storePolicyToGovernance converts a persisted policy row for catalog fetch evaluation.
func storePolicyToGovernance(policy *models.ModelGovernancePolicy) governance.Policy {
	return governance.Policy{
		ID:          policy.ID,
		Name:        policy.Name,
		PolicyType:  policy.PolicyType,
		Constraints: policy.Constraints,
	}
}
