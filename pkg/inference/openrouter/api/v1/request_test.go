package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/inference/openrouter/api/v1"
)

//===========================================================================
// OpenRouterV1.do (via ChatComplete)
//
// These tests hit the HTTP stack in [request.go] (NewRequest + do) through the public ChatComplete
// path, since do is not exported. They document error mapping and response-body handling.
//===========================================================================

// TestDo_AIErrorMapping verifies that non-2xx responses with OpenRouter-shaped JSON bodies are
// converted by [api.AIError] into stable [ai] sentinel errors callers can use with errors.Is.
func TestDo_AIErrorMapping(t *testing.T) {
	// Build a valid API error envelope: {"error":{"code":N,"message":"..."}} matching [api.ErrorResponse].
	newErrBody := func(code int, msg string) []byte {
		b, err := json.Marshal(&api.ErrorResponse{
			Details: api.ErrorDetails{Code: code, Message: msg},
		})
		require.NoError(t, err)
		return b
	}

	// Each row: HTTP status + OpenRouter error JSON → [api.AIError] → errors.Is against an [ai] sentinel.
	// 5xx with no more specific mapping falls through to [ai.ErrNotAvailable] (see not_available_default).
	cases := []struct {
		name     string
		httpCode int
		body     []byte
		wantIs   error
	}{
		{"bad_request", http.StatusBadRequest, newErrBody(http.StatusBadRequest, "bad"), ai.ErrBadRequest},
		{"unauthorized", http.StatusUnauthorized, newErrBody(http.StatusUnauthorized, "no"), ai.ErrUnauthorized},
		{"forbidden", http.StatusForbidden, newErrBody(http.StatusForbidden, "no"), ai.ErrForbidden},
		{"timeout", http.StatusRequestTimeout, newErrBody(http.StatusRequestTimeout, "slow"), ai.ErrTimeout},
		{"rate_limited", http.StatusTooManyRequests, newErrBody(http.StatusTooManyRequests, "wait"), ai.ErrRateLimited},
		{"not_available_default", http.StatusInternalServerError, newErrBody(http.StatusInternalServerError, "boom"), ai.ErrNotAvailable},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.NotEmpty(t, r.Header.Get("Authorization"))
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(tc.httpCode)
				_, _ = w.Write(tc.body)
			}))
			t.Cleanup(ts.Close)

			client, err := api.New(config.InferenceConfig{
				EndpointURL: ts.URL,
				APIKey:      "api-key",
			})
			require.NoError(t, err)

			// Any ChatComplete call exercises do(); we only care about the returned error chain.
			_, err = client.ChatComplete(context.Background(), "m", []*ai.ChatMessage{
				{Role: enum.RoleTypeUser, Content: "hi"},
			})
			require.Error(t, err)
			require.True(t, errors.Is(err, tc.wantIs), "got %v", err)
		})
	}
}

// TestDo_NonJSONErrorBody covers the branch where the error response body is not JSON: do synthesizes
// [api.ErrorDetails] from the HTTP status, and AIError still maps 401 → [ai.ErrUnauthorized].
func TestDo_NonJSONErrorBody(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NotEmpty(t, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("plain error"))
	}))
	t.Cleanup(ts.Close)

	client, err := api.New(config.InferenceConfig{
		EndpointURL: ts.URL,
		APIKey:      "api-key",
	})
	require.NoError(t, err)

	_, err = client.ChatComplete(context.Background(), "m", []*ai.ChatMessage{
		{Role: enum.RoleTypeUser, Content: "hi"},
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, ai.ErrUnauthorized), "got %v", err)
}

// TestDo_InvalidJSONSuccessBody ensures a 200 with Content-Type JSON but a truncated body fails when
// unmarshaling into [ai.ChatResponse], after do has already accepted the response headers.
func TestDo_InvalidJSONSuccessBody(t *testing.T) {
	truncated, err := os.ReadFile("testdata/chat_completion_truncated.json")
	require.NoError(t, err)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NotEmpty(t, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// testdata/chat_completion_truncated.json is a valid JSON prefix only — ParseChatCompletionResponse must error.
		_, _ = w.Write(truncated)
	}))
	t.Cleanup(ts.Close)

	client, err := api.New(config.InferenceConfig{
		EndpointURL: ts.URL,
		APIKey:      "api-key",
	})
	require.NoError(t, err)

	_, err = client.ChatComplete(context.Background(), "m", []*ai.ChatMessage{
		{Role: enum.RoleTypeUser, Content: "hi"},
	})
	require.Error(t, err)
	// Exact error type is implementation-defined; the contract is "no panic, caller sees failure".
}

// TestDo_UnexpectedSuccessContentType asserts do rejects success responses whose media type is not application/json.
func TestDo_UnexpectedSuccessContentType(t *testing.T) {
	emptyObj, err := os.ReadFile("testdata/empty_object.json")
	require.NoError(t, err)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NotEmpty(t, r.Header.Get("Authorization"))
		// Body is JSON bytes from testdata/empty_object.json but Content-Type is wrong — not treated as a valid API payload.
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(emptyObj)
	}))
	t.Cleanup(ts.Close)

	client, err := api.New(config.InferenceConfig{
		EndpointURL: ts.URL,
		APIKey:      "api-key",
	})
	require.NoError(t, err)

	_, err = client.ChatComplete(context.Background(), "m", []*ai.ChatMessage{
		{Role: enum.RoleTypeUser, Content: "hi"},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "unexpected content type")
}
