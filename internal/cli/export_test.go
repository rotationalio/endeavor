package cli

// Test-only exports.

import (
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
)

// providerCreateFromOptionsForTest exposes provider create from options for tests.
func ProviderCreateFromOptionsForTest(opts ProviderAddOptions) (*api.ProviderCreate, error) {
	return providerCreateFromOptions(opts)
}

// credentialsFromOptionsForTest exposes credentials from options for tests.
func CredentialsFromOptionsForTest(jsonPath, apiKey string) (*client.Credentials, error) {
	return credentialsFromOptions(jsonPath, apiKey)
}
