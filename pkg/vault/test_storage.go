package vault

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/x/vault/storage"
	"go.rtnl.ai/x/vault/vaulttest"
)

// RunSecretStorageConformsIntegration runs [vaulttest.StorageConforms] on [NewSecretStorage]
// backed by st. Call this from the Postgres store integration suite. This cannot
// be in the vault_test package because it needs to be called from the Postgres
// store integration suite.
func RunSecretStorageConformsIntegration(t *testing.T, st store.VaultSecretStore) {
	t.Helper()
	vaulttest.StorageConforms(t, ULIDIdentifier{}, func(tb *testing.T) storage.Storage {
		tb.Helper()
		return NewSecretStorage(st)
	})
}
