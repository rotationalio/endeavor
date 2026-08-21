package openai_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/responses"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth/credtest"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/openai"
	"go.rtnl.ai/endeavor/pkg/horizon/params"
	"go.rtnl.ai/x/semver"
)

func TestResponsesBody(t *testing.T) {
	t.Run("MessagesAndParams", func(t *testing.T) {
		req := &horizon.Request{
			Model: "gpt-4.1-mini",
			Input: []horizon.Message{
				{Role: horizon.RoleDeveloper, Content: "Be brief."},
				{Role: horizon.RoleUser, Content: "What is the capital of France?"},
			},
			Params: params.New(map[string]any{
				"temperature":       0.2,
				"max_output_tokens": 64,
				"top_p":             0.9,
				"verbosity":         "low",
				"reasoning_effort":  "low",
				"reasoning_summary": "auto",
				"top_logprobs":      2,
				"prompt_cache_key":  "cache-key",
				"safety_identifier": "safety-id",
				"service_tier":      "default",
				"truncation":        "auto",
			}),
		}

		body, err := openai.ResponsesBody(req)
		require.NoError(t, err)
		require.Equal(t, "gpt-4.1-mini", body.Model)
		require.False(t, body.Background.Value)
		require.False(t, body.Store.Value)
		require.Equal(t, int64(64), body.MaxOutputTokens.Value)
		require.InDelta(t, 0.2, body.Temperature.Value, 0.0001)
		require.InDelta(t, 0.9, body.TopP.Value, 0.0001)
		require.Equal(t, int64(2), body.TopLogprobs.Value)
		require.Equal(t, []responses.ResponseIncludable{responses.ResponseIncludableMessageOutputTextLogprobs}, body.Include)
		require.Equal(t, "cache-key", body.PromptCacheKey.Value)
		require.Equal(t, "safety-id", body.SafetyIdentifier.Value)
		require.Equal(t, responses.ResponseTextConfigVerbosity("low"), body.Text.Verbosity)
		require.Equal(t, "low", string(body.Reasoning.Effort))
		require.Equal(t, "auto", string(body.Reasoning.Summary))
		require.Len(t, body.Input.OfInputItemList, 2)
		require.Equal(t, responses.EasyInputMessageRoleDeveloper, body.Input.OfInputItemList[0].OfMessage.Role)
		require.Equal(t, "Be brief.", body.Input.OfInputItemList[0].OfMessage.Content.OfString.Value)
		require.Equal(t, responses.EasyInputMessageRoleUser, body.Input.OfInputItemList[1].OfMessage.Role)
		require.NotNil(t, body.Text.Format.OfText)
	})

	t.Run("JSONSchema", func(t *testing.T) {
		req := &horizon.Request{
			Model: "gpt-4.1-mini",
			Input: []horizon.Message{
				{Role: horizon.RoleUser, Content: "Return colors."},
			},
			OutputSchema: &horizon.Schema{
				Name:        "colors",
				Description: "A list of colors",
				Strict:      true,
				MimeType:    media.ApplicationSchemaJSON,
				Data:        `{"type":"object","properties":{"colors":{"type":"array","items":{"type":"string"}}},"required":["colors"]}`,
			},
		}

		body, err := openai.ResponsesBody(req)
		require.NoError(t, err)
		require.NotNil(t, body.Text.Format.OfJSONSchema)
		require.Equal(t, "colors", body.Text.Format.OfJSONSchema.Name)
		require.True(t, body.Text.Format.OfJSONSchema.Strict.Value)
		require.Equal(t, "A list of colors", body.Text.Format.OfJSONSchema.Description.Value)
		require.Equal(t, "object", body.Text.Format.OfJSONSchema.Schema["type"])
	})

	t.Run("UnsupportedRole", func(t *testing.T) {
		req := &horizon.Request{
			Model: "gpt-4.1-mini",
			Input: []horizon.Message{
				{Role: horizon.RoleTool, Content: "tool result"},
			},
		}

		_, err := openai.ResponsesBody(req)
		require.Error(t, err)
		require.Contains(t, err.Error(), "unsupported message role")
	})
}

func TestResponsesMessages(t *testing.T) {
	items, err := openai.ResponsesMessages([]horizon.Message{
		{Role: horizon.RoleSystem, Content: "You are a helper."},
		{Role: horizon.RoleAssistant, Content: "Hello.", Phase: "final_answer"},
		{Role: horizon.RoleUser, Content: "Hi."},
	})
	require.NoError(t, err)
	require.Len(t, items.OfInputItemList, 3)
	require.Equal(t, responses.EasyInputMessageRoleSystem, items.OfInputItemList[0].OfMessage.Role)
	require.Equal(t, responses.EasyInputMessagePhaseFinalAnswer, items.OfInputItemList[1].OfMessage.Phase)
	require.False(t, param.IsOmitted(items.OfInputItemList[2].OfMessage.Content.OfString))
}

func TestResponsesResponseFormat(t *testing.T) {
	t.Run("PlainText", func(t *testing.T) {
		format, err := openai.ResponsesResponseFormat(nil)
		require.NoError(t, err)
		require.NotNil(t, format.OfText)
	})

	t.Run("JSONObject", func(t *testing.T) {
		format, err := openai.ResponsesResponseFormat(&horizon.Schema{MimeType: media.ApplicationJSON})
		require.NoError(t, err)
		require.NotNil(t, format.OfJSONObject)
	})

	t.Run("Unsupported", func(t *testing.T) {
		_, err := openai.ResponsesResponseFormat(&horizon.Schema{MimeType: media.TextHTML})
		require.Error(t, err)
	})
}

func TestResponseStatusType(t *testing.T) {
	require.Equal(t, horizon.OutputMessage, openai.ResponseStatusType(responses.ResponseStatusCompleted, ""))
	require.Equal(t, horizon.OutputMessage, openai.ResponseStatusType(responses.ResponseStatusIncomplete, "max_output_tokens"))
	require.Equal(t, horizon.OutputContentFilter, openai.ResponseStatusType(responses.ResponseStatusIncomplete, "content_filter"))
	require.Equal(t, horizon.OutputUnknown, openai.ResponseStatusType(responses.ResponseStatusFailed, ""))
}

func TestResponsesIntegration(t *testing.T) {
	t.Skip("skipping tests due to rate limits and inconsistent behavior")

	// This test uses an open router SDK key to test the responses API.
	// This is an integration test, so use -short locally to skip the test.
	if testing.Short() {
		t.Skip("skipping live test in short mode")
	}

	conftest.LoadEnv(t)
	conftest.InstallConfig(t, "")
	conf := config.Provider{
		APIType:           types.APITypeOpenAIResponses,
		ProviderType:      types.ProviderTypeOpenRouter,
		Credentials:       credtest.APIKey(conftest.RequireOpenRouterAPIKey(t)),
		InferenceEndpoint: conftest.RequireOpenRouterEndpointURL(t),
	}

	client, err := openai.NewResponses(conf)
	require.NoError(t, err)

	t.Run("Simple", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		req := &horizon.Request{
			Model: openrouterFreeModel,
			Input: []horizon.Message{
				{Role: horizon.RoleDeveloper, Content: "This is a test of the responses API. Respond as quickly and as briefly as possible."},
				{Role: horizon.RoleUser, Content: "What is the capital of France?"},
			},
		}

		rep, err := client.Generate(ctx, req)
		require.NoError(t, err)
		require.NotNil(t, rep)

		// Check the response
		require.NotEmpty(t, rep.ID)
		require.Empty(t, rep.Attachments)
		require.NotZero(t, rep.Created)
		require.True(t, strings.HasPrefix(rep.Model, openrouterFreeModel), "expected model to start with %q but got %s", openrouterFreeModel, rep.Model)
		require.NotZero(t, rep.Usage)

		// Check the response output
		require.GreaterOrEqual(t, len(rep.Output), 1)
		output := rep.Output[len(rep.Output)-1]

		require.Equal(t, horizon.RoleAssistant, output.Role)
		require.Equal(t, horizon.OutputMessage, output.Type)
		require.NotEmpty(t, output.Content)
		require.Empty(t, output.Citations)
	})

	t.Run("OutputSchema", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		req := &horizon.Request{
			Model: openrouterFreeModel,
			Input: []horizon.Message{
				{Role: horizon.RoleSystem, Content: "This is a test of the responses API. Respond as quickly and as briefly as possible."},
				{Role: horizon.RoleUser, Content: "Respond with a JSON object containing at least 2 colors and no more than 8 colors using the defined json schema."},
			},
			OutputSchema: &horizon.Schema{
				Name:     "colors",
				MimeType: media.ApplicationSchemaJSON,
				Version: semver.Version{
					Major: 1,
					Minor: 0,
					Patch: 0,
				},
				Data: `
				{
					"$schema": "https://json-schema.org/draft/2020-12/schema",
					"title": "Colors",
					"type": "object",
					"properties": {
						"colors": {
							"type": "array",
							"items": {
								"type": "object",
								"description": "A color with a name and rgb value in hex format",
								"properties": {
									"name": {
										"type": "string",
										"description": "The name of the color"
									},
									"rgb": {
										"type": "string",
										"description": "The value of the color in hex format (e.g. #000000)"
									}
								},
								"required": ["name", "rgb"]
							}
						}
					},
					"required": ["colors"]
				}`,
			},
		}

		rep, err := client.Generate(ctx, req)
		require.NoError(t, err)
		require.NotNil(t, rep)
		require.GreaterOrEqual(t, len(rep.Output), 1)

		output := rep.Output[len(rep.Output)-1]
		require.NotEmpty(t, output.Content)

		// Attempt to parse the output as a JSON object
		var colors map[string]any
		err = json.Unmarshal([]byte(output.Content), &colors)
		require.NoError(t, err)
	})
}
