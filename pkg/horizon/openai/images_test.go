package openai_test

import (
	"context"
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
	"go.rtnl.ai/endeavor/pkg/horizon/params"
)

// Set this variable to an available image model that will allow the tests to pass.
const openrouterImageModel = "google/gemini-3.1-flash-image"

func TestImagesBody(t *testing.T) {
	t.Run("MessagesAndParams", func(t *testing.T) {
		req := &horizon.Request{
			Model: "gpt-image-2",
			Input: []horizon.Message{
				{Role: horizon.RoleDeveloper, Content: "Keep it simple."},
				{Role: horizon.RoleUser, Content: "A gray tabby cat hugging an otter."},
			},
			Params: params.New(map[string]any{
				"size":               "1024x1024",
				"quality":            "low",
				"style":              "natural",
				"background":         "opaque",
				"output_format":      "png",
				"moderation":         "auto",
				"output_compression": 80,
			}),
		}

		body, err := openai.ImagesBody(req)
		require.NoError(t, err)
		require.Equal(t, "gpt-image-2", string(body.Model))
		require.Equal(t, "Keep it simple.\n\nA gray tabby cat hugging an otter.", body.Prompt)
		require.Equal(t, int64(1), body.N.Value)
		require.Equal(t, "b64_json", string(body.ResponseFormat))
		require.Equal(t, "1024x1024", string(body.Size))
		require.Equal(t, "low", string(body.Quality))
		require.Equal(t, "natural", string(body.Style))
		require.Equal(t, "opaque", string(body.Background))
		require.Equal(t, "png", string(body.OutputFormat))
		require.Equal(t, "auto", string(body.Moderation))
		require.Equal(t, int64(80), body.OutputCompression.Value)
	})

	t.Run("EmptyPrompt", func(t *testing.T) {
		_, err := openai.ImagesBody(&horizon.Request{
			Model: "gpt-image-2",
			Input: []horizon.Message{
				{Role: horizon.RoleUser, Content: "   "},
			},
		})
		require.ErrorIs(t, err, openai.ErrEmptyImagePrompt)
	})

	t.Run("UnsupportedRole", func(t *testing.T) {
		_, err := openai.ImagesBody(&horizon.Request{
			Model: "gpt-image-2",
			Input: []horizon.Message{
				{Role: horizon.RoleTool, Content: "tool result"},
			},
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "unsupported message role")
	})

	t.Run("AttachmentsUnsupported", func(t *testing.T) {
		_, err := openai.ImagesBody(&horizon.Request{
			Model: "gpt-image-2",
			Input: []horizon.Message{
				{Role: horizon.RoleUser, Content: "Draw this."},
			},
			Attachments: []*horizon.Attachment{
				{
					MimeType: media.ImagePNG,
					Filename: "ref.png",
					URL:      "https://example.com/ref.png",
				},
			},
		})
		require.ErrorIs(t, err, openai.ErrImageAttachments)
	})
}

func TestImagesMessages(t *testing.T) {
	prompt, err := openai.ImagesMessages([]horizon.Message{
		{Role: horizon.RoleSystem, Content: "You are an illustrator."},
		{Role: horizon.RoleAssistant, Content: "What should I draw?"},
		{Role: horizon.RoleUser, Content: "A red panda astronaut."},
	}, nil)
	require.NoError(t, err)
	require.Equal(t, "You are an illustrator.\n\nA red panda astronaut.", prompt)
}

func TestImagesAttachments(t *testing.T) {
	t.Run("None", func(t *testing.T) {
		require.NoError(t, openai.ImagesAttachments(nil))
		require.NoError(t, openai.ImagesAttachments([]*horizon.Attachment{}))
	})

	t.Run("Unsupported", func(t *testing.T) {
		err := openai.ImagesAttachments([]*horizon.Attachment{
			{
				MimeType: media.ImagePNG,
				Filename: "ref.png",
				URL:      "https://example.com/ref.png",
			},
		})
		require.ErrorIs(t, err, openai.ErrImageAttachments)
	})
}

func TestImagesIntegration(t *testing.T) {
	// This test uses an open router SDK key to test the images API.
	// This is an integration test, so use -short locally to skip the test.
	if testing.Short() {
		t.Skip("skipping live test in short mode")
	}

	conftest.LoadEnv(t)
	conftest.InstallConfig(t, "")
	conf := config.Provider{
		APIType:           types.APITypeOpenAIImages,
		ProviderType:      types.ProviderTypeOpenRouter,
		Credentials:       credtest.APIKey(conftest.RequireOpenRouterAPIKey(t)),
		InferenceEndpoint: conftest.RequireOpenRouterEndpointURL(t),
	}

	client, err := openai.NewImages(conf)
	require.NoError(t, err)

	t.Run("Simple", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()

		req := &horizon.Request{
			Model: openrouterImageModel,
			Input: []horizon.Message{
				{Role: horizon.RoleUser, Content: "A simple line drawing of a gray tabby cat sitting, white background."},
			},
		}

		rep, err := client.Generate(ctx, req)
		require.NoError(t, err)
		require.NotNil(t, rep)

		require.Equal(t, openrouterImageModel, rep.Model)
		require.NotZero(t, rep.Created)
		require.Len(t, rep.Output, 1)
		require.Equal(t, horizon.RoleAssistant, rep.Output[0].Role)
		require.Equal(t, horizon.OutputImageGeneration, rep.Output[0].Type)

		require.Len(t, rep.Attachments, 1)
		attachment := rep.Attachments[0]
		require.True(t, attachment.MimeType.IsImage())
		require.True(t, strings.HasPrefix(attachment.URL, "data:") || strings.HasPrefix(attachment.URL, "https://"), "expected data URI or https URL, got %s", attachment.URL)
	})
}
