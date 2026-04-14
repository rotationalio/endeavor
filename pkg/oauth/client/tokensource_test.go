package client_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	"golang.org/x/oauth2"
)

type errTokenSource struct{}

func (errTokenSource) Token() (*oauth2.Token, error) {
	return nil, errors.New("no token")
}

// Tests for [oauthclient.SavingTokenSource] mirroring refreshed tokens (used on MCP client).

// TestSavingTokenSource_invokesOnTokenAfterSuccessfulInnerToken calls OnToken when Inner returns a token.
func TestSavingTokenSource_invokesOnTokenAfterSuccessfulInnerToken(t *testing.T) {
	inner := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "a"})
	var got *oauth2.Token
	src := oauthclient.SavingTokenSource{
		Inner: inner,
		OnToken: func(t *oauth2.Token) {
			got = t
		},
	}
	tok, err := src.Token()
	require.NoError(t, err)
	require.Equal(t, "a", tok.AccessToken)
	require.NotNil(t, got)
	require.Equal(t, "a", got.AccessToken)
}

// TestSavingTokenSource_skipsOnTokenOnError does not call OnToken when Inner fails.
func TestSavingTokenSource_skipsOnTokenOnError(t *testing.T) {
	var onCalled bool
	src := oauthclient.SavingTokenSource{
		Inner: errTokenSource{},
		OnToken: func(*oauth2.Token) {
			onCalled = true
		},
	}
	_, err := src.Token()
	require.Error(t, err)
	require.False(t, onCalled)
}
