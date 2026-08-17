package oauth

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

// Provider token authentication methods map to the correct x/oauth2 AuthStyle.
func TestProviderMetadata_endpointAuthStyle(t *testing.T) {
	metadata := ProviderMetadata{
		AuthorizationEndpoint: "https://issuer.example/authorize",
		TokenEndpoint:         "https://issuer.example/token",
	}

	require.Equal(t, oauth2.AuthStyleInParams,
		metadata.Endpoint(TokenEndpointAuthMethodNone).AuthStyle)
	require.Equal(t, oauth2.AuthStyleInParams,
		metadata.Endpoint(TokenEndpointAuthMethodPost).AuthStyle)
	require.Equal(t, oauth2.AuthStyleInHeader,
		metadata.Endpoint(TokenEndpointAuthMethodBasic).AuthStyle)
	require.Equal(t, oauth2.AuthStyleAutoDetect,
		metadata.Endpoint(TokenEndpointAuthMethod("provider-extension")).AuthStyle)
}
