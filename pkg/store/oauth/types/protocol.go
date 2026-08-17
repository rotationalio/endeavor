package types

//=============================================================================
// OAuth Protocol Constants
//=============================================================================

// GrantType identifies the OAuth grant used to obtain a token.
type GrantType string

const (
	GrantTypeUnknown           GrantType = "unknown"
	GrantTypeAuthorizationCode GrantType = "authorization_code"
)

// FlowKind identifies the kind of durable OAuth flow.
type FlowKind string

const (
	FlowKindUnknown FlowKind = "unknown"
	FlowKindCode    FlowKind = "code"
)

// TokenEndpointAuthMethod identifies how a client authenticates to the token
// endpoint. It remains a string type so providers can advertise extensions.
type TokenEndpointAuthMethod string

const (
	TokenEndpointAuthMethodNone  TokenEndpointAuthMethod = "none"
	TokenEndpointAuthMethodBasic TokenEndpointAuthMethod = "client_secret_basic"
	TokenEndpointAuthMethodPost  TokenEndpointAuthMethod = "client_secret_post"
)
