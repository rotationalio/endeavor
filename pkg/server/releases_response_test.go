package server

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReleaseTestOutput(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "legacy JSON string",
			body: `"forecast"`,
			want: "forecast",
		},
		{
			name: "Horizon task response with string output",
			body: `{"model":{"slug":"weather"},"usage":{"total_tokens":12},"output":"forecast"}`,
			want: "forecast",
		},
		{
			name: "Horizon task response with structured output",
			body: `{"usage":{},"output":{"city":"Oslo","temperature":12}}`,
			want: `{"city":"Oslo","temperature":12}`,
		},
		{
			name: "JSON object without an output envelope",
			body: `{"city":"Oslo"}`,
			want: `{"city":"Oslo"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := releaseTestOutput([]byte(test.body))
			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}

	t.Run("invalid JSON", func(t *testing.T) {
		_, err := releaseTestOutput([]byte(`{"output":`))
		require.Error(t, err)
	})
}
