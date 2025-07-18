//go:build integration

package api_test

import (
	"context"
	"testing"

	"github.com/joho/godotenv"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/inference"
	"github.com/rotationalio/endeavor/pkg/inference/ai"
	"github.com/rotationalio/endeavor/pkg/inference/openrouter/api/v1"
	"github.com/stretchr/testify/require"
)

func TestClient(t *testing.T) {
	// Test using the real OpenRouter API to list available models
	client := getClient(t)
	ctx := context.Background()

	t.Run("ListModels", func(t *testing.T) {
		models, err := client.Models(ctx)
		require.NoError(t, err, "Failed to list models")
		require.NotEmpty(t, models, "Expected at least one model, but got none")
		for _, model := range models {
			require.NotEmpty(t, model.ID, "Model ID should not be empty")
			require.NotEmpty(t, model.Name, "Model name should not be empty")
			require.NotEmpty(t, model.Created, "Model creation date should not be empty")
			require.NotEmpty(t, model.Description, "Model description should not be empty")
			require.NotEmpty(t, model.Slug, "Model slug should not be empty")
			require.Greater(t, model.Context, int64(0), "Model context length should be greater than 0")
		}
	})

	t.Run("RemainingBalance", func(t *testing.T) {
		_, err := client.RemainingBalance(ctx)
		require.NoError(t, err, "Failed to get remaining balance")
	})

	t.Run("ChatCompletion", func(t *testing.T) {
		model := "google/gemma-3n-e2b-it:free"
		messages := []*ai.ChatMessage{
			{
				Role:    enum.RoleTypeUser,
				Content: "What is the meaning of life?",
			},
		}
		response, err := client.ChatComplete(ctx, model, messages, true, nil)
		require.NoError(t, err, "Failed to get chat completion")
		require.NotEmpty(t, response.Choices, "Expected at least one choice in chat completion response")
		require.NotEmpty(t, response.Choices[0].Message.Content, "Expected non-empty content in chat completion response")
		require.NotEmpty(t, response.Usage, "Expected usage information in chat completion response")
	})
}

func getClient(t *testing.T) inference.Client {
	godotenv.Load()

	conf, err := config.New()
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}

	client, err := api.New(conf.Inference)
	if err != nil {
		t.Fatalf("Failed to create API client: %v", err)
	}
	return client
}
