package client

import "golang.org/x/oauth2"

// SavingTokenSource wraps an [oauth2.TokenSource] and invokes [SavingTokenSource.OnToken]
// after each successful [oauth2.TokenSource.Token] call with a non-nil token.
// Used to persist refreshed access tokens (e.g. on [mcp.Client]).
type SavingTokenSource struct {
	Inner   oauth2.TokenSource
	OnToken func(*oauth2.Token)
}

// Token calls the inner token source and invokes the OnToken callback if the
// token is non-nil.
func (s SavingTokenSource) Token() (*oauth2.Token, error) {
	tok, err := s.Inner.Token()
	if err == nil && tok != nil && s.OnToken != nil {
		s.OnToken(tok)
	}
	return tok, err
}
