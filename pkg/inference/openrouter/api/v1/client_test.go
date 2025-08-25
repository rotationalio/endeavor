package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/inference/openrouter/api/v1"
)

var (
	ctx = context.Background()
)

func TestModels(t *testing.T) {
	// Models endpoint should return a list of models
	fixture := &api.ModelList{}
	err := loadFixture("testdata/models.json", fixture)
	require.NoError(t, err, "could not load fixture")

	// Must be kept in sync with the fixture
	expected := []*ai.Model{
		{
			ID:              "openai/gpt-3.5-turbo",
			Name:            "gpt-3.5-turbo",
			Created:         time.Unix(1741818122, 0),
			Description:     "GPT-3.5 Turbo is a variant of the GPT-3 model optimized for chat applications, providing faster response times and lower costs.",
			Slug:            "gpt-3.5-turbo",
			HuggingFaceID:   "openai/gpt-3.5-turbo",
			SupportedParams: []string{"temperature"},
			Context:         128000,
			InputCost:       0.0000007,
			OutputCost:      0.0000007,
		},
	}

	_, client := testServer(t, &testServerConfig{
		expectedMethod: http.MethodGet,
		expectedPath:   "/api/v1/models",
		statusCode:     http.StatusOK,
		fixture:        fixture,
	})

	// Call the API
	rep, err := client.Models(ctx)
	require.NoError(t, err, "unexpected error")

	// Validate the response
	require.EqualExportedValues(t, expected, rep, "response does not match expected")
}

func TestRemainingBalance(t *testing.T) {
	// Remaining balance should return the number of remaining credits
	fixture := &api.CreditUsage{}
	err := loadFixture("testdata/credits.json", fixture)
	require.NoError(t, err, "could not load fixture")

	// Must be kept in sync with the fixture
	expected := 1.9
	_, client := testServer(t, &testServerConfig{
		expectedMethod: http.MethodGet,
		expectedPath:   "/api/v1/credits",
		statusCode:     http.StatusOK,
		fixture:        fixture,
	})

	// Call the API
	balance, err := client.RemainingBalance(ctx)
	require.NoError(t, err, "unexpected error")
	require.Equal(t, expected, balance, "remaining balance does not match expected")
}

func TestChatCompletion(t *testing.T) {
	t.Run("TestChatCompletion", func(t *testing.T) {
		// Test the happy path for chat completion
		fixture := &api.ChatCompletionResponse{}
		err := loadFixture("testdata/chat_completion.json", fixture)
		require.NoError(t, err, "could not load fixture")

		// Must be kept in sync with the fixture
		expected := &ai.ChatResponse{
			ID: "gen-12345",
			Choices: []ai.ChatChoice{
				{
					Message: ai.ChatMessage{
						Role:    enum.RoleTypeAssistant,
						Content: "The meaning of life is a complex and subjective question...",
					},
					FinishReason: "stop",
				},
			},
			Usage: ai.Usage{
				InputTokens:  14,
				OutputTokens: 163,
				TotalTokens:  177,
				APICost:      0.0000007,
			},
		}
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/api/v1/chat/completions",
			statusCode:     http.StatusOK,
			fixture:        fixture,
		})

		// Call the API
		response, err := client.ChatComplete(ctx, "openai/gpt-3.5-turbo", []*ai.ChatMessage{
			{
				Role:    enum.RoleTypeUser,
				Content: "What is the meaning of life?",
			},
		}, ai.ReturnUsage())
		require.NoError(t, err, "unexpected error")

		// Verify latency fields are set
		require.NotZero(t, response.Usage.InferenceStart, "inference start time should not be zero")
		require.Greater(t, response.Usage.InferenceEnd, response.Usage.InferenceStart, "inference end time should be greater than start time")

		// Remove latency fields for comparison
		response.Usage.InferenceStart = time.Time{}
		response.Usage.InferenceEnd = time.Time{}
		require.Equal(t, expected, response, "response does not match expected")
	})

	t.Run("TestChatCompletionOptions", func(t *testing.T) {
		// Test chat completion with options
		fixture := &api.ChatCompletionResponse{}
		err := loadFixture("testdata/chat_completion.json", fixture)
		require.NoError(t, err, "could not load fixture")

		// Set some valid options for model inference
		options := map[string]any{
			"temperature": 0.7,
			"top_p":       0.9,
			"max_tokens":  100,
		}

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/api/v1/chat/completions",
			statusCode:     http.StatusOK,
			fixture:        fixture,
		})

		// Call the API
		response, err := client.ChatComplete(ctx, "openai/gpt-3.5-turbo", []*ai.ChatMessage{
			{
				Role:    enum.RoleTypeUser,
				Content: "What is the meaning of life?",
			},
		}, ai.ReturnUsage(), ai.WithModelParams(options))
		require.NoError(t, err, "unexpected error")
		require.NotNil(t, response, "response should not be nil")
	})

	t.Run("TestAPIKey", func(t *testing.T) {
		// Test providing an API key in the request
		fixture := &api.ChatCompletionResponse{}
		err := loadFixture("testdata/chat_completion.json", fixture)
		require.NoError(t, err, "could not load fixture")

		apiKey := "apikey"
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/api/v1/chat/completions",
			statusCode:     http.StatusOK,
			fixture:        fixture,
			accessToken:    apiKey,
		})

		// Call the API with the access token
		response, err := client.ChatComplete(ctx, "openai/gpt-3.5-turbo", []*ai.ChatMessage{
			{
				Role:    enum.RoleTypeUser,
				Content: "What is the meaning of life?",
			},
		}, ai.ReturnUsage(), ai.WithAPIKey(apiKey))
		require.NoError(t, err, "unexpected error")
		require.NotNil(t, response, "response should not be nil")
	})

	t.Run("TestBadOption", func(t *testing.T) {
		// Bad option should return a Go error, not an API error
		fixture := &api.ChatCompletionResponse{}
		err := loadFixture("testdata/chat_completion.json", fixture)
		require.NoError(t, err, "could not load fixture")

		// Set an invalid option type
		options := map[string]any{
			"temperature": "not-a-number",
		}

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/api/v1/chat/completions",
			statusCode:     http.StatusBadRequest,
			fixture:        fixture,
		})

		// Call the API
		_, err = client.ChatComplete(ctx, "openai/gpt-3.5-turbo", []*ai.ChatMessage{
			{
				Role:    enum.RoleTypeUser,
				Content: "What is the meaning of life?",
			},
		}, ai.ReturnUsage(), ai.WithModelParams(options))
		require.Error(t, err, "expected an error for invalid option type")
	})
}

type testServerConfig struct {
	expectedMethod string
	expectedPath   string
	statusCode     int
	fixture        any
	accessToken    string
}

func testServer(t *testing.T, conf *testServerConfig) (*httptest.Server, inference.Client) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Access token should be included in the request header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing Authorization header", http.StatusUnauthorized)
			return
		}

		if conf.accessToken != "" && authHeader != "Bearer "+conf.accessToken {
			http.Error(w, fmt.Sprintf("expected auth token %q got %q", conf.accessToken, authHeader), http.StatusExpectationFailed)
			return
		}

		if r.Method != conf.expectedMethod {
			http.Error(w, fmt.Sprintf("expected method %s got %s", conf.expectedMethod, r.Method), http.StatusExpectationFailed)
			return
		}

		if r.URL.Path != conf.expectedPath {
			http.Error(w, fmt.Sprintf("expected path %s got %s", conf.expectedPath, r.URL.Path), http.StatusExpectationFailed)
			return
		}

		if conf.statusCode == 0 {
			conf.statusCode = http.StatusOK
		}

		w.Header().Add("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(conf.statusCode)
		json.NewEncoder(w).Encode(conf.fixture)
	}))

	// Ensure the server is closed when the test is complete
	t.Cleanup(ts.Close)

	client, err := api.New(config.InferenceConfig{
		EndpointURL: ts.URL,
		APIKey:      "api-key",
	})
	require.NoError(t, err, "could not create api client")
	return ts, client
}

func loadFixture(path string, v any) (err error) {
	var f *os.File
	if f, err = os.Open(path); err != nil {
		return err
	}
	defer f.Close()
	return json.NewDecoder(f).Decode(v)
}

func CheckStatusError(t *testing.T, err error, code int, message string) {
	require.Error(t, err, "expected an error")

	errRep, ok := err.(*api.ErrorResponse)
	require.True(t, ok, "expected error to be a status error")

	require.Equal(t, code, errRep.Details.Code, "unexpected status code")
	require.Equal(t, message, errRep.Details.Message, "unexpected status message")
}
