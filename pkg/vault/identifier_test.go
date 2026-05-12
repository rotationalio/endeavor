// Package vault_test holds conformance tests for [go.rtnl.ai/endeavor/pkg/vault] against
// [go.rtnl.ai/x/vault/vaulttest]:
//
//   - identifier_test.go: IdentifierConforms on ULIDIdentifier (no database).
//
// Live Postgres storage conformance ([vaulttest.StorageConforms] on [go.rtnl.ai/endeavor/pkg/vault.SecretStorage])
// runs from [go.rtnl.ai/endeavor/pkg/store/postgres_test.storeTestSuite] via
// [vault.RunSecretStorageConformsIntegration] after endeavor_test is created (see store_test.go).
package vault_test

import (
	"testing"

	evault "go.rtnl.ai/endeavor/pkg/vault"
	"go.rtnl.ai/x/vault/vaulttest"
)

// TestULIDIdentifier_vaulttestIdentifierConforms runs [go.rtnl.ai/x/vault/vaulttest.IdentifierConforms]
// on evault.ULIDIdentifier (New uniqueness/length, Parse, MarshalBinary/UnmarshalBinary round-trip).
//
// This is the shared contract from [go.rtnl.ai/x/vault/identifier.Identifier] used by [go.rtnl.ai/x/vault/v1.New];
// it is not skipped under -short because it does not need Postgres (only CPU for the distinct-id sample loop).
func TestULIDIdentifier_vaulttestIdentifierConforms(t *testing.T) {
	vaulttest.IdentifierConforms(t, evault.ULIDIdentifier{})
}
