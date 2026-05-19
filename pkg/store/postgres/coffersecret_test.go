package postgres_test

import (
	"go.rtnl.ai/endeavor/pkg/coffer"
)

// TestSecretHoldConforms runs [coffer.RunSecretHoldConformsIntegration]
// against the suite’s live [go.rtnl.ai/endeavor/pkg/store/postgres.Store] on endeavor_test.
func (s *storeTestSuite) TestSecretHoldConforms() {
	coffer.RunSecretHoldConformsIntegration(s.T(), s.store)
}
