package client

import "context"

type interactiveKey struct{}

// WithInteractive marks ctx so OAuth code paths may open a browser / block on the redirect callback.
// Callers that do not wrap the context receive [ErrOAuthInteractiveRequired] when user action is needed.
func WithInteractive(ctx context.Context) context.Context {
	return context.WithValue(ctx, interactiveKey{}, true)
}

// InteractiveAllowed reports whether ctx was marked with [WithInteractive].
func InteractiveAllowed(ctx context.Context) bool {
	v, _ := ctx.Value(interactiveKey{}).(bool)
	return v
}
