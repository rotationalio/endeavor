package models_test

import (
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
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
