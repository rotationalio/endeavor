package http

import "context"

// bearerContextKey is the type for [context.Context] values produced by [ContextWithBearer].
type bearerContextKey struct{}

// ContextWithBearer returns ctx with a JWT used as Authorization: Bearer on
// HTTP requests. It overrides static client credentials from [WithAccessToken].
func ContextWithBearer(parent context.Context, accessToken string) context.Context {
	if parent == nil {
		parent = context.Background()
	}
	return context.WithValue(parent, bearerContextKey{}, accessToken)
}

// bearerTokenFromContext returns the JWT set by [ContextWithBearer], if any.
func bearerTokenFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	s, ok := ctx.Value(bearerContextKey{}).(string)
	return s, ok && s != ""
}
