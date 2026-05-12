package postgres_test

import (
	"go.rtnl.ai/endeavor/pkg/vault"
)

// TestVaultSecretStorage_vaulttestStorageConforms runs [vault.RunSecretStorageConformsIntegration]
// against the suite’s live [go.rtnl.ai/endeavor/pkg/store/postgres.Store] on endeavor_test.
func (s *storeTestSuite) TestVaultSecretStorage_vaulttestStorageConforms() {
	vault.RunSecretStorageConformsIntegration(s.T(), s.store)
}
