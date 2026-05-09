// Integration conformance tests for Endeavor's x/vault bridge ([SecretStorage]) using [vaulttest.Run].
package vault_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store"
	evault "go.rtnl.ai/endeavor/pkg/vault"
	xvault "go.rtnl.ai/x/vault"
	"go.rtnl.ai/x/vault/vaulttest"
)

// TestSecretStorage_vaulttestConformance runs the shared [vaulttest.Run] suite against
// [SecretStorage] backed by a real [store.Store] from ENDEAVOR_DATABASE_URL (Postgres).
func TestSecretStorage_vaulttestConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test requires Postgres")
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
