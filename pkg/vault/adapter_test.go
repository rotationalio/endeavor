// Integration conformance tests for Endeavor's x/vault bridge ([go.rtnl.ai/endeavor/pkg/vault.SecretStorage])
// using [go.rtnl.ai/x/vault/vaulttest.Run].
package vault_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store"
	evault "go.rtnl.ai/endeavor/pkg/vault"
	xvault "go.rtnl.ai/x/vault"
	"go.rtnl.ai/x/vault/vaulttest"
)

// TestSecretStorage_vaulttestConformance runs the shared [go.rtnl.ai/x/vault/vaulttest.Run] suite against
// [go.rtnl.ai/endeavor/pkg/vault.SecretStorage] backed by a real [go.rtnl.ai/endeavor/pkg/store.Store]
// from ENDEAVOR_DATABASE_URL.
func TestSecretStorage_vaulttestConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test requires database")
	}

	conftest.InstallGlobalConfig(t)
	dsn := conftest.RequireDatabaseURL(t)

	st, err := store.Open(dsn)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	vaulttest.Run(t, evault.ULIDIdentifier{}, func(tb *testing.T) xvault.Storage {
		tb.Helper()
		return evault.NewSecretStorage(st)
	})
}
