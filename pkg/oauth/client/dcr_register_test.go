package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
)

// TestRegisterWithDCR_emptyEndpoint rejects a missing registration URL before any HTTP I/O.
func TestRegisterWithDCR_emptyEndpoint(t *testing.T) {
	// Setup:
	ctx := context.Background()

	// Exercise:
	_, err := oauthclient.RegisterWithDCR(ctx, http.DefaultClient, "", oauthclient.DCRRequest{
		RedirectURIs: []string{"http://localhost/cb"},
	})

	// Assert:
	require.ErrorIs(t, err, oauthclient.ErrRegistrationEndpointEmpty)
}

// TestRegisterWithDCR_requiresRedirectURIs rejects DCR requests with no redirect_uris.
func TestRegisterWithDCR_requiresRedirectURIs(t *testing.T) {
	ctx := context.Background()
	_, err := oauthclient.RegisterWithDCR(ctx, http.DefaultClient, "https://as.example/register", oauthclient.DCRRequest{})
	require.ErrorIs(t, err, oauthclient.ErrRedirectURIsRequiredForDCR)
}

// TestRegisterWithDCR_success decodes a minimal 201 registration response into [oauthclient.RegisteredApp].
func TestRegisterWithDCR_success(t *testing.T) {
	// Setup:
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"client_id":     "reg-id",
			"client_secret": "reg-secret",
		})
	}))
	t.Cleanup(srv.Close)
	ctx := context.Background()

	// Exercise:
	app, err := oauthclient.RegisterWithDCR(ctx, srv.Client(), srv.URL, oauthclient.DCRRequest{
		RedirectURIs: []string{"http://localhost/cb"},
		ClientName:   "test",
	})

	// Assert:
	require.NoError(t, err)
	require.Equal(t, "reg-id", app.ClientID)
	require.Equal(t, "reg-secret", app.ClientSecret)
}

// TestRegisterWithDCR_missingClientID rejects a 200/201 body without client_id.
func TestRegisterWithDCR_missingClientID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"client_name": "x"})
	}))
	t.Cleanup(srv.Close)

	_, err := oauthclient.RegisterWithDCR(context.Background(), srv.Client(), srv.URL, oauthclient.DCRRequest{
		RedirectURIs: []string{"http://localhost/cb"},
	})
	require.ErrorIs(t, err, oauthclient.ErrRegistrationResponseMissingClientID)
}
