package oauthhttp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// Verifies that the protocol client returns the redirect sentinel instead of
// following a provider-controlled Location header.
func TestProtocolClientRejectsRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/target", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	// Request the redirect through the policy client.
	response, err := New("http://localhost:8000").ProtocolClient().
		Get(server.URL + "/redirect")

	// The original response remains inspectable, but no second request occurs.
	require.ErrorIs(t, err, ErrRedirect)
	require.NotNil(t, response)
	require.NoError(t, response.Body.Close())
}
