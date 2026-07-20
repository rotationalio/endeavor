package models_test

import (
	"database/sql"

	. "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	tsuite "go.rtnl.ai/tidal/suite"
)

//============================================================================
// Model Governance Policy
//============================================================================

func (s *modelSuite) TestModelGovernancePolicyCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*ModelGovernancePolicy]{
		Table:  "model_governance_policies",
		Create: suite.NewModelGovernancePolicy,
		Update: suite.UpdateModelGovernancePolicy,
	})
}

//============================================================================
// License Policy
//============================================================================

func (s *modelSuite) TestLicensePolicyRestricted() {
	s.Run("RestrictedIncludes", func() {
		policy, err := NewLicensePolicy(&ModelGovernancePolicy{
			Constraints: []byte(`{"includes": ["MIT", "Apache-2.0", "GPL-3.0"]}`),
		})
		s.NoError(err)
		s.True(policy.IsRestricted(&Model{License: &License{Name: "commercial"}}))
	})
	s.Run("RestrictedExcludes", func() {
		policy, err := NewLicensePolicy(&ModelGovernancePolicy{
			Constraints: []byte(`{"excludes": ["MIT", "Apache-2.0", "GPL-3.0"]}`),
		})
		s.NoError(err)
		s.True(policy.IsRestricted(&Model{License: &License{Name: "MIT"}}))
	})
	s.Run("Unrestricted", func() {
		policy, err := NewLicensePolicy(&ModelGovernancePolicy{
			Constraints: []byte(`{"includes": ["MIT", "Apache-2.0", "GPL-3.0"]}`),
		})
		s.NoError(err)
		s.False(policy.IsRestricted(&Model{License: &License{Name: "MIT"}}))
	})
}

//============================================================================
// Model Policy
//============================================================================

func (s *modelSuite) TestModelPolicyRestricted() {
	s.Run("RestrictedContextSize", func() {
		policy, err := NewModelPolicy(&ModelGovernancePolicy{
			Constraints: []byte(`{"context_size": {"max": 1000}}`),
		})
		s.NoError(err)
		s.True(policy.IsRestricted(&Model{ContextSize: sql.NullInt32{Int32: 1024, Valid: true}}))
	})
	s.Run("RestrictedTokenCostPerMillion", func() {
		policy, err := NewModelPolicy(&ModelGovernancePolicy{
			Constraints: []byte(`{"token_cost_per_million": {"max": 0.5}}`),
		})
		s.NoError(err)
		s.True(policy.IsRestricted(&Model{InputCost: sql.NullFloat64{Float64: 1.0, Valid: true}}))
	})
	s.Run("Unrestricted", func() {
		policy, err := NewModelPolicy(&ModelGovernancePolicy{
			Constraints: []byte(`{"parameters": {"max": 1000}}`),
		})
		s.NoError(err)
		s.False(policy.IsRestricted(&Model{ContextSize: sql.NullInt32{Int32: 512, Valid: true}}))
	})
}
