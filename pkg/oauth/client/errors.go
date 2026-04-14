package client

import (
	"errors"

	ocwait "go.rtnl.ai/endeavor/pkg/oauth/client/wait"
)

// IdPQueryError is re-exported from [ocwait.IdPQueryError] for callers that import package client only.
type IdPQueryError = ocwait.IdPQueryError

var (
	// Re-exported from [wait] for callers that import package client only.

	ErrOAuthAuthorizationFromIdP     = ocwait.ErrAuthorizationFromIdP
	ErrOAuthAuthorizationTimedOut    = ocwait.ErrAuthorizationTimedOut
	ErrOAuthAuthorizeURLMissingState = ocwait.ErrAuthorizeURLMissingState
	ErrOAuthMissingCode              = ocwait.ErrMissingCode
	ErrOAuthStateMismatch            = ocwait.ErrStateMismatch
	ErrOAuthUnknownOrExpiredState    = ocwait.ErrUnknownOrExpiredState

	// Defined in this package.

	// URLs, origins, and path parsing.

	ErrAppURLNormalizeFailed               = errors.New("app_url normalize failed")
	ErrEmptyOAuthOrigin                    = errors.New("oauth: empty origin")
	ErrEmptyURL                            = errors.New("empty url")
	ErrIssuerURLNormalizeFailed            = errors.New("issuer_url normalize failed")
	ErrNormalizeIssuerURL                  = errors.New("oauth: normalize issuer")
	ErrOAuthCallbackPathMustStartWithSlash = errors.New("oauth: callback path must start with /")
	ErrOAuthOriginSchemeNotHTTP            = errors.New("oauth: origin must be http or https")
	ErrParseAuthorizeURL                   = errors.New("oauth: parse authorize url")
	ErrParseOAuthCallbackPath              = errors.New("oauth: parse callback path")
	ErrParseOAuthOrigin                    = errors.New("oauth: parse origin")
	ErrParseResourceURL                    = errors.New("oauth: parse resource url")
	ErrURLSchemeNotHTTP                    = errors.New("url must use http or https scheme")

	// Discovery and authorization-server metadata.

	ErrAuthServerMetadataMissingIssuer        = errors.New("oauth: authorization server metadata missing issuer")
	ErrAuthorizationServerMetadataUnavailable = errors.New("oauth: authorization server metadata not found")
	ErrNoAuthorizationServers                 = errors.New("oauth: protected resource metadata has no authorization_servers")
	ErrProtectedResourceMetadataUnavailable   = errors.New("oauth: protected resource metadata not found")
	ErrResolveOAuthContext                    = errors.New("oauth resolve")

	// Dynamic client registration.

	ErrDCRFromStore                        = errors.New("oauth dcr failed")
	ErrDCRRequestFailed                    = errors.New("oauth: dcr failed")
	ErrDecodeOAuthRegistrationResponse     = errors.New("decode registration response")
	ErrOAuthRegistrationFailed             = errors.New("oauth: registration failed")
	ErrOAuthRegistrationResponseTooLarge   = errors.New("registration response body too large")
	ErrRedirectURIsRequiredForDCR          = errors.New("oauth: redirect_uris required for DCR")
	ErrRegistrationEndpointEmpty           = errors.New("oauth: registration_endpoint is empty")
	ErrRegistrationRequired                = errors.New("oauth: no stored client registration and no dynamic registration endpoint")
	ErrRegistrationResponseMissingClientID = errors.New("oauth: registration response missing client_id")

	// Authorization code flow and token exchange.

	ErrMissingRedirectURI        = errors.New("oauth: redirect uri is required for authorization code flow")
	ErrOAuthInteractiveRequired  = errors.New("oauth: interactive browser authorization required")
	ErrOAuthMissingAuthEndpoints = errors.New("oauth: missing authorization or token endpoint")
	ErrOAuthTokenExchange        = errors.New("oauth: token exchange failed")

	// HTTP client responses.

	ErrHTTPResponseBodyTooLarge     = errors.New("response body too large")
	ErrUnexpectedHTTPResponseStatus = errors.New("unexpected http response status")
)
