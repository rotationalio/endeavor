package cli

// Test-only exports.

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/x/purser"
)

// providerCreateFromOptionsForTest exposes provider create from options for tests.
func ProviderCreateFromOptionsForTest(opts ProviderAddOptions) (*api.Provider, *credentials.Credentials, error) {
	return providerCreateFromOptions(opts)
}

// credentialsFromOptionsForTest exposes credentials from options for tests.
func CredentialsFromOptionsForTest(jsonPath, apiKey string) (*credentials.Credentials, error) {
	return credentialsFromOptions(jsonPath, apiKey)
}

// ConfirmRetireKeyIDForTest exposes operator key-id confirmation for tests.
func ConfirmRetireKeyIDForTest(oldKeyID []byte, typed string) error {
	return confirmRetireKeyID(oldKeyID, typed)
}

// LockerFromPEMFileForTest exposes PEM file loading for tests.
func LockerFromPEMFileForTest(path string) (purser.Locker, error) {
	return lockerFromPEMFile(path)
}

// RejectLiveNamespaceForTest exposes namespace registration guard (tests only).
func RejectLiveNamespaceForTest(ctx context.Context, st coffer.CofferStore, ns string) error {
	return rejectLiveNamespace(ctx, st, ns)
}

// ConfirmKeyIDCharsForTest is the operator retire confirmation prefix length.
func ConfirmKeyIDCharsForTest() int { return confirmKeyIDChars }
