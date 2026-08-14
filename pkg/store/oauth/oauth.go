// Package oauth defines the persistence contract for OAuth and OIDC.
//
// The package owns storage-neutral records and ports. OAuth discovery,
// authorization, token exchange, refresh, and authenticated HTTP-client
// behavior belong to the consuming OAuth service.
//
// # Storage responsibilities
//
// [Storage] persists three related concerns:
//
//   - reusable OIDC client registrations, identified by issuer, client ID, and
//     registration mode;
//   - owner-specific bindings, which associate a registration with an owner
//     and protected resource and hold the token reference; and
//   - OAuth tokens, which are stored by encrypted-secret reference rather than
//     as plaintext token values.
//
// [FlowStore] persists short-lived browser authorization state separately from
// registration and token records. Its implementation must use a shared
// database in production. In particular, [FlowStore.ClaimFlow] must use an
// atomic conditional update so only one process can exchange a given
// authorization code.
//
// # Ownership
//
// [OwnerKind] is an enumify-backed discriminator. An owner identifier is
// encoded in [GrantKey.OwnerID]. Additional owner kinds may be added
// deliberately rather than by accepting arbitrary strings.
//
// # Secret handling
//
// Client secret, access token, refresh token, and PKCE verifier fields are
// represented by references or encrypted material. Storage implementations
// must use the existing Coffer secret mechanism and must not return secret
// material in ordinary status or API records.
package oauth
