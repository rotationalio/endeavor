package coffer

// Namespace constants for coffer secret namespaces so that they can be
// consistently referenced throughout the application.

// NOTE: DO NOT CHANGE THESE CONSTANTS AFTER DEPLOYMENT. YOU CAN BREAK REFERENCES
// TO SECRETS IF YOU DO. RENAMING NAMESPACES ARE NOT SUPPORTED AT THIS TIME SO
// PICK NAMES CAREFULLY UNTIL IT IS.

const (
	// The default namespace for coffer secrets.
	DefaultNamespace = ""

	// The namespace for credentials. This is the parent namespace for all
	// credential-scoped secrets.
	CredentialsNamespace = "credentials"

	// The namespace for provider credentials.
	ProviderCredentialsNamespace = CredentialsNamespace + ".provider"

	// The namespace for model credentials.
	ModelCredentialsNamespace = CredentialsNamespace + ".model"

	// The namespace for integration credentials.
	IntegrationCredentialsNamespace = CredentialsNamespace + ".integration"
)
