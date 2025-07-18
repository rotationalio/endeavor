package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/inference/openrouter/api/v1"
	"github.com/stretchr/testify/require"
)

func TestCompletionRequest(t *testing.T) {
	t.Run("TestMarshal", func(t *testing.T) {
		// Test that the ChatCompletionRequest marshals correctly
		req := &api.ChatCompletionRequest{
			Model: "gpt-3.5-turbo",
			Messages: []api.Message{
				{Role: enum.RoleTypeUser, Content: "Hello"},
				{Role: enum.RoleTypeAssistant, Content: "Hi there!"},
			},
			Usage: api.UsageRequest{
				Include: true,
			},
			ModelParams: api.ModelParams{
				MaxTokens:   api.NewIntValue(100),
				Temperature: api.NewFloatValue(0.7),
			},
		}

		body := &bytes.Buffer{}
		err := json.NewEncoder(body).Encode(req)
		require.NoError(t, err, "could not marshal ChatCompletionRequest")

		expected := `{"model":"gpt-3.5-turbo","messages":[{"role":"user","content":"Hello"},{"role":"assistant","content":"Hi there!"}],"usage":{"include": true},"max_tokens":100,"temperature":0.7}`
		require.NoError(t, err, "could not marshal ChatCompletionRequest")

		data, err := io.ReadAll(body)
		require.NoError(t, err, "could not read request body")
		require.JSONEq(t, expected, string(data), "marshaled ChatCompletionRequest does not match expected")
	})
}

func TestModelParams(t *testing.T) {
	t.Run("TestMarshalEmpty", func(t *testing.T) {
		params := api.ModelParams{}
		expected := map[string]any{}
		expectedJSON, err := json.Marshal(expected)
		require.NoError(t, err, "could not marshal an empty map")

		data, err := json.Marshal(params)
		require.NoError(t, err, "could not marshal an empty ModelParams")
		require.JSONEq(t, string(data), string(expectedJSON), "marshaled empty map does not match expected")
	})

	t.Run("TestMarshalPartial", func(t *testing.T) {
		// Test that omitted values are not included in the JSON output
		params := api.ModelParams{
			MaxTokens: api.NewIntValue(100),
		}
		expected := map[string]any{
			"max_tokens": 100,
		}
		expectedJSON, err := json.Marshal(expected)
		require.NoError(t, err, "could not marshal expected partial values")

		data, err := json.Marshal(params)
		require.NoError(t, err, "could not marshal partial ModelParams")
		require.JSONEq(t, string(data), string(expectedJSON), "marshaled partial values do not match expected")
	})

	t.Run("TestMarshalZero", func(t *testing.T) {
		// Test that zero values are still included in the JSON output
		params := api.ModelParams{
			Seed: api.NewIntValue(0),
		}
		expected := map[string]any{
			"seed": 0,
		}
		expectedJSON, err := json.Marshal(expected)
		require.NoError(t, err, "could not marshal expected zero value")

		data, err := json.Marshal(params)
		require.NoError(t, err, "could not marshal ModelParams with zero value")
		require.JSONEq(t, string(data), string(expectedJSON), "marshaled zero value does not match expected")
	})
}

func TestParseOptions(t *testing.T) {
	t.Run("TestAllOptions", func(t *testing.T) {
		// Test that all options are parsed correctly
		options := map[string]any{
			"max_tokens":         100,
			"temperature":        0.7,
			"seed":               42,
			"top_p":              0.9,
			"top_k":              50,
			"frequency_penalty":  0.5,
			"presence_penalty":   0.3,
			"repetition_penalty": 1.2,
			"min_p":              0.1,
			"top_a":              0.8,
		}

		expectedParams := api.ModelParams{
			MaxTokens:         api.NewIntValue(100),
			Temperature:       api.NewFloatValue(0.7),
			Seed:              api.NewIntValue(42),
			TopP:              api.NewFloatValue(0.9),
			TopK:              api.NewIntValue(50),
			FrequencyPenalty:  api.NewFloatValue(0.5),
			PresencePenalty:   api.NewFloatValue(0.3),
			RepetitionPenalty: api.NewFloatValue(1.2),
			MinP:              api.NewFloatValue(0.1),
			TopA:              api.NewFloatValue(0.8),
		}

		req := &api.ChatCompletionRequest{}
		err := req.ParseOptions(options)
		require.NoError(t, err, "could not parse options")
		require.Equal(t, expectedParams, req.ModelParams, "parsed options do not match expected")
	})

	t.Run("TestZeroOptions", func(t *testing.T) {
		// Test that options set to zero are handled correctly
		options := map[string]any{
			"max_tokens":  0,
			"temperature": 0.5,
		}
		expectedParams := api.ModelParams{
			MaxTokens:   api.NewIntValue(0),
			Temperature: api.NewFloatValue(0.5),
		}

		req := &api.ChatCompletionRequest{}
		err := req.ParseOptions(options)
		require.NoError(t, err, "could not parse options with zero values")
		require.Equal(t, expectedParams, req.ModelParams, "parsed options with zero values do not match expected")
	})

	t.Run("TestIgnoreBadOption", func(t *testing.T) {
		// Test that unsupported options are ignored
		options := map[string]any{
			"unsupported_option": "value",
		}

		req := &api.ChatCompletionRequest{}
		err := req.ParseOptions(options)
		require.NoError(t, err, "expected no error for unsupported option")
		require.Empty(t, req.ModelParams, "expected ModelParams to be empty for unsupported options")
	})
}
