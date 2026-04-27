package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/inference/openrouter/api/v1"
	"go.rtnl.ai/ulid"
)

// ctx is reused by table-driven and subtests that need a non-cancelled [context.Context] for client methods.
var (
	ctx = context.Background()
)

//===========================================================================
// OpenRouterV1.Models
//===========================================================================

// TestModels exercises [OpenRouterV1.Models]: GET /api/v1/models, JSON decode into [api.ModelList],
// and mapping via Generic() to normalized [ai.Model] values (golden compare to fixture-derived list).
func TestModels(t *testing.T) {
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

// TestModels_InvalidPricing ensures [ModelList.Generic] surfaces parse errors: prompt/completion prices must be float strings.
func TestModels_InvalidPricing(t *testing.T) {
	// Minimal model row with an unparsable pricing.prompt so strconv.ParseFloat fails inside Generic().
	badList := api.ModelList{
		Data: []api.Model{{
			ID:          "x/y",
			Name:        "n",
			Created:     1,
			Description: "d",
			Pricing: api.ModelPricing{
				Prompt:     "not-a-number",
				Completion: "0.1",
			},
			CanonicalSlug: "y",
			ContextLength: 8,
		}},
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NotEmpty(t, r.Header.Get("Authorization"))
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/api/v1/models", r.URL.Path)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(badList))
	}))
	t.Cleanup(ts.Close)

	client, err := api.New(config.InferenceConfig{
		EndpointURL: ts.URL,
		APIKey:      "api-key",
	})
	require.NoError(t, err)

	_, err = client.Models(ctx)
	// Caller should see the error from mapping provider JSON into [ai.Model], not a silent empty list.
	require.Error(t, err)
}

//===========================================================================
// OpenRouterV1.ModelInfo
//===========================================================================

// TestModelInfo covers [OpenRouterV1.ModelInfo]: cache miss triggers GET /models, cache hit avoids repeat,
// and an ID absent from the list yields [ai.ErrModelNotFound] after refresh.
func TestModelInfo(t *testing.T) {
	fixture := &api.ModelList{}
	require.NoError(t, loadFixture("testdata/models.json", fixture))

	// Count how many times the client hits the models list endpoint (ModelInfo uses cache keyed by model ID).
	var listCalls atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NotEmpty(t, r.Header.Get("Authorization"))
		if r.Method == http.MethodGet && r.URL.Path == "/api/v1/models" {
			listCalls.Add(1)
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			require.NoError(t, json.NewEncoder(w).Encode(fixture))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(ts.Close)

	client, err := api.New(config.InferenceConfig{
		EndpointURL: ts.URL,
		APIKey:      "api-key",
	})
	require.NoError(t, err)

	// First lookup: empty cache → ModelInfo calls Models() → one GET.
	m1, err := client.ModelInfo(ctx, "openai/gpt-3.5-turbo")
	require.NoError(t, err)
	require.Equal(t, "openai/gpt-3.5-turbo", m1.ID)
	require.Equal(t, int32(1), listCalls.Load())

	// Second lookup: same ID should be served from LRU cache without another list round-trip.
	m2, err := client.ModelInfo(ctx, "openai/gpt-3.5-turbo")
	require.NoError(t, err)
	require.Equal(t, m1.ID, m2.ID)
	require.Equal(t, int32(1), listCalls.Load(), "second ModelInfo should use cache without another list request")

	// Unknown ID: after refresh, cache still has no entry for this key → ErrModelNotFound (second GET).
	_, err = client.ModelInfo(ctx, "vendor/unknown-model")
	require.Error(t, err)
	require.True(t, errors.Is(err, ai.ErrModelNotFound))
	require.Equal(t, int32(2), listCalls.Load(), "missing model triggers a list refresh")
}

//===========================================================================
// OpenRouterV1.RemainingBalance
//===========================================================================

// TestRemainingBalance exercises [OpenRouterV1.RemainingBalance]: GET /api/v1/credits and parsing
// into account credit balance (fixture matches testdata/credits.json).
func TestRemainingBalance(t *testing.T) {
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

//===========================================================================
// OpenRouterV1.ChatComplete
//===========================================================================

// TestChatCompletion is the main [OpenRouterV1.ChatComplete] integration against httptest: happy path
// with usage and latency fields, WithParams/WithAPIKey, local validation (image_config), multimodal
// responses, 402 → ErrInsufficientBalance, and outbound multimodal request shape.
//
// Subtests: golden parse equality, params smoke, per-request API key, invalid image_config (no network),
// multimodal response fixture, 402 mapping, and request body checks via [assertMultimodalChatCompletionRequestJSON].
func TestChatCompletion(t *testing.T) {
	t.Run("TestChatCompletion", func(t *testing.T) {
		// Same bytes serve as the mock response and as the golden struct after parse (no double-encoding drift).
		raw, err := os.ReadFile("testdata/chat_completion.json")
		require.NoError(t, err)
		expected, err := api.ParseChatCompletionResponse(t.Context(), raw)
		require.NoError(t, err)
		require.Equal(t, "openai/gpt-3.5-turbo", expected.Model)

		_, client := testServer(t, &testServerConfig{
			expectedMethod:  http.MethodPost,
			expectedPath:    "/api/v1/chat/completions",
			statusCode:      http.StatusOK,
			rawResponseBody: raw,
		})

		response, err := client.ChatComplete(ctx, "openai/gpt-3.5-turbo", []*ai.ChatMessage{
			{
				Role:    horizon.RoleUser,
				Content: "What is the meaning of life?",
			},
		}, ai.ReturnUsage())
		require.NoError(t, err, "unexpected error")

		// Verify client-filled latency fields.
		require.NotZero(t, response.Usage.InferenceStart, "inference start time should not be zero")
		require.Greater(t, response.Usage.InferenceEnd, response.Usage.InferenceStart, "inference end time should be greater than start time")

		// Strip latency before comparing to the fixture-derived expected value.
		response.Usage.InferenceStart = time.Time{}
		response.Usage.InferenceEnd = time.Time{}
		require.Equal(t, expected, response, "response does not match expected")
	})

	t.Run("TestChatCompletionOptions", func(t *testing.T) {
		// Server echoes a normal completion; this subtest only checks the client accepts WithParams without error.
		fixture := &chatCompletionFixture{}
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
				Role:    horizon.RoleUser,
				Content: "What is the meaning of life?",
			},
		}, ai.ReturnUsage(), ai.WithParams(options))
		require.NoError(t, err, "unexpected error")
		require.NotNil(t, response, "response should not be nil")
	})

	t.Run("TestAPIKey", func(t *testing.T) {
		// Per-request key must override the client's default and match what the mock expects on Authorization.
		fixture := &chatCompletionFixture{}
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
				Role:    horizon.RoleUser,
				Content: "What is the meaning of life?",
			},
		}, ai.ReturnUsage(), ai.WithAPIKey(apiKey))
		require.NoError(t, err, "unexpected error")
		require.NotNil(t, response, "response should not be nil")
	})

	t.Run("TestBadOption", func(t *testing.T) {
		// Dummy endpoint: validation must fail locally so we never depend on a listening server.
		// testdata/invalid_image_config_not_json.txt is not JSON — rejected before any HTTP request is sent.
		badImageCfg, err := os.ReadFile("testdata/invalid_image_config_not_json.txt")
		require.NoError(t, err)

		client, err := api.New(config.InferenceConfig{
			EndpointURL: "http://127.0.0.1:1",
			APIKey:      "api-key",
		})
		require.NoError(t, err)

		_, err = client.ChatComplete(ctx, "openai/gpt-3.5-turbo", []*ai.ChatMessage{
			{Role: horizon.RoleUser, Content: "hi"},
		}, ai.WithImageConfigJSON(badImageCfg))
		require.Error(t, err)
		require.Contains(t, err.Error(), "image_config")
	})

	t.Run("TestMultimodalResponse", func(t *testing.T) {
		// End-to-end parse of multimodal assistant content; detailed field asserts live in
		// [TestParseChatCompletionResponse_MultimodalAssistant] (same fixture file).
		// Unmarshal to any so the mock encodes the same JSON shape the real API would return.
		raw, err := os.ReadFile("testdata/chat_completion_multimodal.json")
		require.NoError(t, err)
		var multimodalFixture any
		require.NoError(t, json.Unmarshal(raw, &multimodalFixture))

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/api/v1/chat/completions",
			statusCode:     http.StatusOK,
			fixture:        multimodalFixture,
		})

		resp, err := client.ChatComplete(ctx, "m", []*ai.ChatMessage{
			{Role: horizon.RoleUser, Content: "go"},
		})
		require.NoError(t, err)
		require.Len(t, resp.Choices, 1)
		require.NotEmpty(t, primaryText(&resp.Choices[0].Message))
		require.Len(t, resp.Choices[0].Message.Parts, 4)
	})

	t.Run("TestHTTPErrorMapsToAI", func(t *testing.T) {
		// 402 + OpenRouter error body should surface as ai.ErrInsufficientBalance for callers.
		errFixture := &api.ErrorResponse{
			Details: api.ErrorDetails{
				Code:    http.StatusPaymentRequired,
				Message: "Insufficient credits",
			},
		}
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/api/v1/chat/completions",
			statusCode:     http.StatusPaymentRequired,
			fixture:        errFixture,
		})

		_, err := client.ChatComplete(ctx, "m", []*ai.ChatMessage{
			{Role: horizon.RoleUser, Content: "hi"},
		})
		require.Error(t, err)
		require.True(t, errors.Is(err, ai.ErrInsufficientBalance), "got %T %v", err, err)
	})

	t.Run("TestMultimodalRequestBody", func(t *testing.T) {
		// Exercises ChatComplete → BuildChatCompletionJSON with [multimodalUserFixture]; overlaps
		// [TestBuildChatCompletionJSON_Multimodal] but proves the HTTP client path emits the same body.
		// Custom handler inspects the outbound request body; response is any valid completion JSON.
		rawResp, err := os.ReadFile("testdata/chat_completion.json")
		require.NoError(t, err)
		fixture := json.RawMessage(rawResp)

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodPost, r.Method)
			require.Equal(t, "/api/v1/chat/completions", r.URL.Path)
			body, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			assertMultimodalChatCompletionRequestJSON(t, body)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(fixture)
		}))
		t.Cleanup(ts.Close)

		client, err := api.New(config.InferenceConfig{
			EndpointURL: ts.URL,
			APIKey:      "api-key",
		})
		require.NoError(t, err)

		_, err = client.ChatComplete(ctx, "openai/gpt-3.5-turbo", []*ai.ChatMessage{multimodalUserFixture()},
			ai.WithOutputModalities([]ai.OutputModality{ai.OutputModalityText, ai.OutputModalityImage}))
		require.NoError(t, err)
	})
}

//===========================================================================
// OpenRouterV1.Export / Import
//===========================================================================

// TestExport verifies [OpenRouterV1.Export] round-trips inference settings into [horizon.ClientConfig]
// (type, human-readable name, endpoint URL, API key credentials). ID is zero for this client variant.
func TestExport(t *testing.T) {
	// No httptest: Export is pure projection of in-memory client config.
	client, err := api.New(config.InferenceConfig{
		EndpointURL: "https://openrouter.example/api",
		APIKey:      "secret-key",
	})
	require.NoError(t, err)

	out, err := client.Export()
	require.NoError(t, err)
	// OpenRouter export does not assign a persistent client ULID.
	require.Equal(t, ulid.Zero, out.ID)
	require.Equal(t, enum.ClientTypeInference, out.Type)
	require.Equal(t, "Rotational.ai OpenRouter API v1 Client", out.Name)
	require.Equal(t, "https://openrouter.example/api", out.Endpoint)
	require.NotNil(t, out.Credentials)
	require.Equal(t, enum.CredentialsTypeAPIKey, out.Credentials.Type)
	require.Equal(t, "secret-key", out.Credentials.APIKey)
}

// TestImport checks [api.Import] preconditions: inference client type, API-key credentials shape, and non-empty key.
// Success path should produce a client whose Export matches the supplied endpoint and key.
func TestImport(t *testing.T) {
	valid := &client.Config{
		Type:     enum.ClientTypeInference,
		Endpoint: "https://openrouter.ai/api/v1",
		Credentials: &client.Credentials{
			Type:   enum.CredentialsTypeAPIKey,
			APIKey: "k",
		},
	}

	t.Run("success", func(t *testing.T) {
		// Happy path: Horizon config from storage/config layer → OpenRouter HTTP client.
		c, err := api.Import(valid)
		require.NoError(t, err)
		require.NotNil(t, c)
		exp, err := c.Export()
		require.NoError(t, err)
		require.Equal(t, valid.Endpoint, exp.Endpoint)
		require.Equal(t, valid.Credentials.APIKey, exp.Credentials.APIKey)
	})

	t.Run("wrong_client_type", func(t *testing.T) {
		// Import is inference-only; MCP (or other) types must fail fast.
		bad := *valid
		bad.Type = enum.ClientTypeMCP
		_, err := api.Import(&bad)
		require.Error(t, err)
		require.Contains(t, err.Error(), "client type is not inference")
	})

	t.Run("nil_credentials", func(t *testing.T) {
		// Credentials pointer must be present even if other fields are optional elsewhere.
		bad := *valid
		bad.Credentials = nil
		_, err := api.Import(&bad)
		require.Error(t, err)
		require.Contains(t, err.Error(), "credentials are required")
	})

	t.Run("wrong_credentials_type", func(t *testing.T) {
		// OAuth/token-style creds are not supported for this importer; only API key.
		bad := *valid
		bad.Credentials = &client.Credentials{Type: enum.CredentialsTypeToken, Token: "t"}
		_, err := api.Import(&bad)
		require.Error(t, err)
		require.Contains(t, err.Error(), "credentials type is not api key")
	})

	t.Run("empty_api_key", func(t *testing.T) {
		// API key string must be non-empty so the client can set Authorization on requests.
		bad := *valid
		bad.Credentials = &client.Credentials{Type: enum.CredentialsTypeAPIKey, APIKey: ""}
		_, err := api.Import(&bad)
		require.Error(t, err)
		require.Contains(t, err.Error(), "api key is required")
	})
}

//===========================================================================
// httptest helpers (client_test)
//
// testServer and fixtures back multiple subtests: they enforce method/path/auth and return JSON
// bodies shaped like OpenRouter responses.
//===========================================================================

// chatCompletionFixture is a typed subset of OpenRouter chat completion JSON for httptest
// responses (see testdata/chat_completion.json). Live responses are parsed with
// api.ParseChatCompletionResponse.
type chatCompletionFixture struct {
	ID      string              `json:"id,omitempty"`
	Model   string              `json:"model,omitempty"`
	Choices []chatChoiceFixture `json:"choices,omitempty"`
	Usage   usageFixture        `json:"usage,omitempty"`
}

type chatChoiceFixture struct {
	Message      assistantMessageFixture `json:"message"`
	FinishReason string                  `json:"finish_reason,omitempty"`
}

type assistantMessageFixture struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type usageFixture struct {
	CompletionTokens        int                            `json:"completion_tokens"`
	CompletionTokensDetails completionTokensDetailsFixture `json:"completion_tokens_details"`
	Cost                    float64                        `json:"cost"`
	CostDetails             costDetailsFixture             `json:"cost_details"`
	PromptTokens            int                            `json:"prompt_tokens"`
	PromptTokensDetails     promptTokensDetailsFixture     `json:"prompt_tokens_details"`
	TotalTokens             int                            `json:"total_tokens"`
}

type completionTokensDetailsFixture struct {
	ReasoningTokens int `json:"reasoning_tokens"`
}

type costDetailsFixture struct {
	UpstreamInferenceCost float64 `json:"upstream_inference_cost"`
}

type promptTokensDetailsFixture struct {
	CachedTokens int `json:"cached_tokens"`
}

// testServerConfig defines how the mock server validates requests and writes responses.
type testServerConfig struct {
	expectedMethod string
	expectedPath   string
	statusCode     int
	fixture        any
	// If non-empty, written as the response body; otherwise fixture is JSON-encoded.
	rawResponseBody []byte
	accessToken     string
}

// testServer starts a minimal OpenRouter stub: validates Bearer auth, method, and path, then writes
// conf.statusCode and either rawResponseBody or JSON-encoded fixture.
func testServer(t *testing.T, conf *testServerConfig) (*httptest.Server, inference.Client) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Every successful OpenRouter call should send Bearer auth; empty means the client misconfigured headers.
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing Authorization header", http.StatusUnauthorized)
			return
		}

		// When accessToken is set, subtests assert WithAPIKey (or equivalent) produced that exact bearer value.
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
		// Raw bytes preserve fixture formatting and avoid struct re-marshal differences (e.g. field order).
		if len(conf.rawResponseBody) > 0 {
			_, _ = w.Write(conf.rawResponseBody)
			return
		}
		// Struct fixture path: re-marshal is OK for tests where field order does not matter.
		json.NewEncoder(w).Encode(conf.fixture)
	}))

	t.Cleanup(ts.Close)

	client, err := api.New(config.InferenceConfig{
		EndpointURL: ts.URL,
		APIKey:      "api-key",
	})
	require.NoError(t, err, "could not create api client")
	return ts, client
}

// loadFixture opens testdata JSON (single top-level object) into v for golden servers and parsers.
func loadFixture(path string, v any) (err error) {
	var f *os.File
	if f, err = os.Open(path); err != nil {
		return err
	}
	defer f.Close()
	// Decoder streams one JSON value; callers pass a pointer to the concrete response type.
	return json.NewDecoder(f).Decode(v)
}
