//go:build integration

package tasks_test

import (
	"testing"
	"time"

	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/tasks"
	"github.com/stretchr/testify/require"
)

func TestGenerateText(t *testing.T) {
	// Test async task integration for generating text
	config := config.TaskConfig{
		AppName:    "launchpad",
		BrokerURL:  "amqp://endeavor:endeavor@localhost:5672/endeavor",
		BackendURL: "redis://localhost:6379/0",
		NumWorkers: 1,
	}
	require.NoError(t, config.Validate(), "task config should be valid")

	// Create a new tasks client
	client, err := tasks.New(config)
	require.NoError(t, err, "unable to create tasks client")

	// Create the async task
	message := &tasks.GenerateTextMessage{
		Provider:    "openai",
		ProviderURL: "http://mock:8002/v1/",
		Model:       "gpt-4",
		ModelParameters: map[string]any{
			"temperature": 0.7,
			"max_tokens":  100,
		},
		Messages: []map[string]string{
			{"role": "system", "content": "You are a helpful assistant."},
			{"role": "user", "content": "Hello!"},
		},
	}
	result, err := client.DelayKwargs(message)
	require.NoError(t, err, "unable to create async task")

	// Get the result of the task
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Check the status of the task
			value, _ := client.GetResult(result)
			if value == nil {
				continue // Task is still running, wait for next tick
			}
			response, ok := value.(string)
			require.True(t, ok, "response should be a string")
			require.NotEmpty(t, response, "response should not be empty")
			return
		}
	}
}
