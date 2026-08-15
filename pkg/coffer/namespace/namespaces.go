// Package namespace defines the stable namespaces used for Coffer secrets.
package namespace

// These values are persisted in database references and must not be renamed
// after deployment.
const (
	Default             = ""
	Credentials         = "credentials"
	ProviderCredentials = Credentials + ".provider"
	OAuthCredentials    = Credentials + ".oauth"
)
