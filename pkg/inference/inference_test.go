package inference_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/inference/mock"
)

// TestNew_MockScheme ensures [inference.New] returns the mock implementation for mock:// endpoints.
func TestNew_MockScheme(t *testing.T) {
	c, err := inference.New(config.InferenceConfig{
		EndpointURL: "mock://localhost",
		APIKey:      "x",
	})
	require.NoError(t, err)
	// Default mock client stubs return ErrNotImplemented until tests set func fields; Models is enough to prove we got the mock impl.
	_, err = c.Models(context.Background())
	require.ErrorIs(t, err, mock.ErrNotImplemented)
}

// TestNew_HTTPServerChatComplete exercises [inference.New] with an http(s) endpoint URL so the
// OpenRouter-backed [inference.Client] is selected, then sends a minimal chat request and checks
// the assistant string is mapped from JSON (no live network).
func TestNew_HTTPServerChatComplete(t *testing.T) {
	// Minimal OpenRouter-shaped completion JSON; kept inline so this package stays self-contained.
	const body = `{
		"id": "test-id",
		"model": "fixture/model",
		"choices": [{
			"message": { "role": "assistant", "content": "hello from test server" },
			"finish_reason": "stop"
		}],
		"usage": { "prompt_tokens": 2, "completion_tokens": 3, "total_tokens": 5, "cost": 0 }
	}`

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// inference.New with https? delegates to OpenRouter client shape: POST chat completions only.
		if r.URL.Path != "/api/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(ts.Close)

	c, err := inference.New(config.InferenceConfig{
		EndpointURL: ts.URL,
		APIKey:      "test-key",
	})
	require.NoError(t, err)

	// End-to-end: constructor picks HTTP backend, request hits our server, response maps to ai types.
	resp, err := c.ChatComplete(context.Background(), "fixture/model", []*ai.ChatMessage{
		{Role: horizon.RoleUser, Content: "ping"},
	})
	require.NoError(t, err)
	require.Equal(t, "hello from test server", resp.Choices[0].Message.Content)
	require.Equal(t, "fixture/model", resp.Model)
}
