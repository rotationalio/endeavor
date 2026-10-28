package compass_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/radish/backoff"
)

func TestBackoff(t *testing.T) {
	t.Run("RetryLimitExceeded", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))

		client, err := compass.New(server.URL, compass.WithClient(&http.Client{}), compass.WithMaxRetries(2))
		require.NoError(t, err)

		// Should retry 2 times and then fail
		_, err = client.GenerateDomain(context.Background(), &compass.GenerateDomainRequest{
			Document: "example.com",
		})
		require.ErrorContains(t, err, "4 request errors occurred:")
		require.ErrorContains(t, err, "max retries exceeded")
	})

	t.Run("RetryWithBackoff", func(t *testing.T) {
		index := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if index < 2 {
				w.WriteHeader(http.StatusInternalServerError)
			} else {
				w.Header().Set("Content-Type", "application/json")
				response := task.Output{
					Outcome: task.OutcomeSucceeded,
					Output:  compass.GenerateDomainResponse{Domain: "Domain"},
				}
				json.NewEncoder(w).Encode(response)
			}
			index++
		}))

		client, err := compass.New(server.URL, compass.WithClient(&http.Client{}), compass.WithMaxRetries(2), compass.WithBackoff(backoff.Config{
			Policy: "linear",
			Delay:  time.Duration(100 * time.Millisecond),
		}))
		require.NoError(t, err)

		got, err := client.GenerateDomain(context.Background(), &compass.GenerateDomainRequest{
			Document: "example.com",
		})
		require.NoError(t, err)
		require.Equal(t, &compass.GenerateDomainResponse{Domain: "Domain"}, got)
	})
}
