package models_test

import (
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"

	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	tsuite "go.rtnl.ai/tidal/suite"
)

// TestCofferSecretCRUDConformance verifies CofferSecret satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestCofferSecretCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*CofferSecret]{
		Table:  "coffer_secrets",
		Create: func() *CofferSecret { return suite.NewCofferSecret(ulid.ULID{}) },
		Update: suite.UpdateCofferSecret,
		Equal:  suite.EqualCofferSecret,
	})
}
