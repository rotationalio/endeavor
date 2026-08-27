// Package oauth provides OAuth 2.0 and OpenID Connect client behavior.
//
// # Overview
//
// The package provides OIDC discovery, authorization-code and PKCE flows, token
// refresh, and construction of authenticated HTTP clients. [FlowManager] is the
// main entry point and receives persistence through the interfaces in
// [go.rtnl.ai/endeavor/pkg/store/oauth].
//
// Initialize the package with durable client/token and flow stores and origin:
//
//	err := oauth.Initialize(persistence, "https://endeavor.example")
//	manager, err := oauth.Must()
//
// Configure an owner and its OIDC client registration:
//
//	err := manager.Configure(ctx, owner, oauth.ClientConfig{
//	    Issuer:       issuer,
//	    Credentials: &oauth.ClientCredentials{
//	        ClientID:     clientID,
//	        ClientSecret: clientSecret,
//	    },
//	    RedirectURL:  redirectURL,
//	    Registration: oauth.RegistrationTypeManual,
//	})
//
// For dynamic registration, select [RegistrationTypeDynamic] and omit the
// client ID and secret when the registration server supplies them:
//
//	err := manager.Configure(ctx, owner, oauth.ClientConfig{
//	    Issuer:       issuer,
//	    RedirectURL:  redirectURL,
//	    Registration: oauth.RegistrationTypeDynamic,
//	})
//
// Begin an authorization flow:
//
//	authorization, err := manager.Begin(ctx, owner, oauth.AuthorizationOptions{
//	    Resource: resource,
//	    Scopes:   scopes,
//	})
//
// [FlowManager.BeginAuthCode] uses persisted provider configuration, creates
// state and PKCE material, persists the flow record, and returns an
// authorization URL. After the authorization server redirects back with a
// [Callback], call// [FlowManager.CompleteAuthCode]. It atomically claims the
// flow, validates state and the optional RFC 9207 issuer response, exchanges
// the authorization code, and persists the token on the owner's grant.
//
// A complete flow can be used as follows:
//
//	authorization, err := manager.Begin(ctx, owner, oauth.AuthorizationOptions{
//	    Resource: resource,
//	    Scopes:   []string{"openid", "profile"},
//	})
//	if err != nil {
//	    return err
//	}
//
//	// Present authorization.URL to the resource owner. After authorization,
//	// pass the callback query values to Complete.
//	completedOwner, err := manager.Complete(ctx, oauth.Callback{
//	    State:  callbackState,
//	    Code:   callbackCode,
//	    Issuer: callbackIssuer,
//	    Error:  callbackError,
//	})
//	if err != nil {
//	    return err
//	}
//
//	status, err := manager.Status(ctx, owner, authorization.FlowID)
//	if err != nil {
//	    return err
//	}
//	if status.Status != oauth.FlowSucceeded {
//	    return fmt.Errorf("authorization flow ended with %s", status.Status)
//	}
//
//	client, err := manager.HTTPClient(ctx, completedOwner, resource)
//	if err != nil {
//	    return err
//	}
//	response, err := client.Get(resourceURL)
//	if err != nil {
//	    return err
//	}
//	defer response.Body.Close()
//
// [FlowManager.Status] reads public flow state, [FlowManager.Cancel] cancels a
// pending flow, and [FlowManager.HTTPClient] loads or refreshes the owner's
// token before returning an authenticated client for a resource.
//
// To abandon a pending flow, use its returned flow ID:
//
//	err := manager.Cancel(ctx, owner, authorization.FlowID)
//
// Status and cancellation are owner-scoped. A caller must use the same owner
// that began the flow.
//
// Status may be checked while the browser is away:
//
//	status, err := manager.Status(ctx, owner, authorization.FlowID)
//	if err != nil {
//	    return err
//	}
//	switch status.Status {
//	case oauth.FlowAwaiting:
//	    // Continue waiting for the callback.
//	case oauth.FlowCompleting:
//	    // The callback is being exchanged.
//	case oauth.FlowSucceeded:
//	    // The token is available through HTTPClient.
//	case oauth.FlowFailed, oauth.FlowCanceled:
//	    // Surface the error or offer a new authorization attempt.
//	}
//
// # Ownership
//
// An [Owner] identifies the entity that owns a grant. Its [Owner.Kind] is an
// enumify-backed [OwnerKind], and [Owner.ID] is the stable identifier for that
// owner. The owner is part of the grant key, so grants remain distinct even
// when owners use the same issuer or resource.
//
// # Registration modes
//
// [RegistrationTypeManual] represents supplied client credentials.
// [RegistrationTypeDynamic] represents RFC 7591 registration. The registration
// mode is explicit and must not be inferred from whether a client secret is
// present. [RegistrationType] is enumify-backed.
//
// # Persistence
//
// Client registrations, owner-specific token grants, and browser flows are
// persisted through the storage interfaces. Secret values and PKCE verifier
// material must be encrypted by the storage implementation. The public status
// response contains flow state and errors, never token or client-secret
// material.
//
// The FlowStore implementation must be durable and shared by all processes
// using the same credentials. Its claim operation must atomically transition one
// unexpired flow from awaiting to completing, preventing duplicate
// authorization-code exchanges. An in-memory implementation is appropriate
// only as a test fake.
//
// [FlowStatus] is enumify-backed. Persist its string representation through
// the storage layer rather than defining new status values.
package oauth
