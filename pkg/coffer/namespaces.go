package coffer

import "go.rtnl.ai/endeavor/pkg/coffer/namespace"

// Legacy namespace names retained for compatibility. Namespace values are
// persisted identifiers and must not be renamed after deployment.
const (
	DefaultNamespace             = namespace.Default
	CredentialsNamespace         = namespace.Credentials
	ProviderCredentialsNamespace = namespace.ProviderCredentials
	OAuthCredentialsNamespace    = namespace.OAuthCredentials
)
