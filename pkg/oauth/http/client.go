package oauthhttp

import (
	"net/http"

	endeavorhttp "go.rtnl.ai/endeavor/pkg/http"
	"golang.org/x/oauth2"
)

// Builds the policy client used for bounded OAuth protocol traffic.
func protocolClient(policy Policy) *http.Client {
	base := endeavorhttp.New()
	return &http.Client{
		Transport: &policyTransport{
			base:      base.Transport,
			policy:    policy,
			limitBody: true,
			bodyLimit: ResponseLimit,
		},
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return ErrRedirect
		},
		Timeout: RequestTimeout,
	}
}

// Builds the policy transport used for protected-resource traffic.
func resourceTransport(policy Policy, base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = endeavorhttp.New().Transport
	}
	return &policyTransport{base: base, policy: policy}
}

// Builds a long-lived resource client whose token source cannot refresh.
func authenticatedClient(policy Policy, token *oauth2.Token) *http.Client {
	return &http.Client{
		Transport: &oauth2.Transport{
			Source: oauth2.StaticTokenSource(token),
			Base:   resourceTransport(policy, nil),
		},
		Timeout: endeavorhttp.MaximumRequestTimeout,
	}
}
