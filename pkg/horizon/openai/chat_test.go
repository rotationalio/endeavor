package openai_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth/credtest"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/openai"
	"go.rtnl.ai/x/semver"
)

// Set this variable to a free, fast model that will allow the tests to pass. If the
// model goes away or the provider is having problems, try changing it to
// "openrouter/free" in order to use an available free model that meets the required
// capabilities. Often this will not work consistently, so you'll need to find a new
// available model that works and update the variable again.
const openrouterFreeModel = "openai/gpt-oss-20b"

func TestChatCompletionsMessagesAttachments(t *testing.T) {
	pngBytes, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==")
	require.NoError(t, err)
	wantDataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)

	t.Run("NoAttachmentsKeepsStringContent", func(t *testing.T) {
		out, err := openai.ChatCompletionsMessages([]horizon.Message{
			{Role: horizon.RoleUser, Content: "hello"},
		}, nil)
		require.NoError(t, err)
		require.Len(t, out, 1)
		require.NotNil(t, out[0].OfUser)
		require.Equal(t, "hello", out[0].OfUser.Content.OfString.Value)
		require.Empty(t, out[0].OfUser.Content.OfArrayOfContentParts)
	})

	t.Run("LoadsFileURIAndEncodes", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "photo.png")
		require.NoError(t, os.WriteFile(path, pngBytes, 0o644))

		out, err := openai.ChatCompletionsMessages([]horizon.Message{
			{Role: horizon.RoleSystem, Content: "You are a vision assistant."},
			{Role: horizon.RoleUser, Content: "describe this"},
		}, []*horizon.Attachment{{
			MimeType: media.ImagePNG,
			Filename: "photo.png",
			URL:      "file://" + path,
		}})
		require.NoError(t, err)
		require.Len(t, out, 3)
		require.Equal(t, "describe this", out[1].OfUser.Content.OfString.Value)

		parts := out[2].OfUser.Content.OfArrayOfContentParts
		require.Len(t, parts, 1)
		require.NotNil(t, parts[0].OfImageURL)
		require.Equal(t, wantDataURL, parts[0].OfImageURL.ImageURL.URL)
	})

	t.Run("NonImageSkipped", func(t *testing.T) {
		out, err := openai.ChatCompletionsMessages([]horizon.Message{
			{Role: horizon.RoleUser, Content: "hello"},
		}, []*horizon.Attachment{{
			MimeType: media.ApplicationPDF,
			Filename: "doc.pdf",
			URL:      "file:///tmp/doc.pdf",
		}})
		require.NoError(t, err)
		require.Len(t, out, 1)
	})

	t.Run("MissingLocation", func(t *testing.T) {
		_, err := openai.ChatCompletionsMessages([]horizon.Message{
			{Role: horizon.RoleUser, Content: "describe this"},
		}, []*horizon.Attachment{{
			MimeType: media.ImagePNG,
			Filename: "photo.png",
		}})
		require.Error(t, err)
		require.Contains(t, err.Error(), "missing a location")
	})

	t.Run("RejectsNonFileURI", func(t *testing.T) {
		_, err := openai.ChatCompletionsMessages([]horizon.Message{
			{Role: horizon.RoleUser, Content: "describe this"},
		}, []*horizon.Attachment{{
			MimeType: media.ImagePNG,
			Filename: "photo.png",
			URL:      "https://example.com/photo.png",
		}})
		require.Error(t, err)
		require.Contains(t, err.Error(), "file://")
	})
}

func TestChatIntegration(t *testing.T) {
	// This test uses an open router SDK key to test the chat completions API.
	// This is an integration test, so use -short locally to skip the test.
	if testing.Short() {
		t.Skip("skipping live test in short mode")
	}

	conftest.LoadEnv(t)
	conftest.InstallConfig(t, "")
	conf := config.Provider{
		APIType:           types.APITypeOpenAIChatCompletions,
		ProviderType:      types.ProviderTypeOpenRouter,
		Credentials:       credtest.APIKey(conftest.RequireOpenRouterAPIKey(t)),
		InferenceEndpoint: conftest.RequireOpenRouterEndpointURL(t),
	}

	client, err := openai.NewChatCompletions(conf)
	require.NoError(t, err)

	t.Run("Simple", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		req := &horizon.Request{
			Model: openrouterFreeModel,
			Input: []horizon.Message{
				{Role: horizon.RoleDeveloper, Content: "This is a test of the chat completions API. Respond as quickly and as briefly as possible."},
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
		require.Len(t, rep.Output, 1)
		output := rep.Output[0]

		require.Empty(t, output.ID)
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
				{Role: horizon.RoleSystem, Content: "This is a test of the chat completions API. Respond as quickly and as briefly as possible."},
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

		require.Len(t, rep.Output, 1)

		output := rep.Output[0]
		require.NotEmpty(t, output.Content)

		// Attempt to parse the output as a JSON object
		var colors map[string]any
		err = json.Unmarshal([]byte(output.Content), &colors)
		require.NoError(t, err)
	})
}

func TestChatCompletionsBodyImageOutput(t *testing.T) {
	body, err := openai.ChatCompletionsBody(&horizon.Request{
		Model: "google/gemini-2.5-flash-image",
		Input: []horizon.Message{{Role: horizon.RoleUser, Content: "draw a cat"}},
		OutputSchema: &horizon.Schema{
			Name:     "image-generation",
			MimeType: media.ImagePNG,
		},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"image", "text"}, body.Modalities)
	require.Nil(t, body.ResponseFormat.OfText)

	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	var payload map[string]any
	require.NoError(t, json.Unmarshal(encoded, &payload))
	_, hasResponseFormat := payload["response_format"]
	require.False(t, hasResponseFormat)
	require.Equal(t, []any{"image", "text"}, payload["modalities"])
}
