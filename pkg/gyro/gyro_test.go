package gyro

import (
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Ensures outputText correctly converts various input types to sql.NullString.
func TestOutputText(t *testing.T) {
	tests := []struct {
		name   string
		input  any
		expect sql.NullString
	}{
		{
			name:   "nil",
			input:  nil,
			expect: sql.NullString{},
		},
		{
			name:  "string",
			input: "plain text",
			expect: sql.NullString{
				String: "plain text",
				Valid:  true,
			},
		},
		{
			name:  "raw JSON",
			input: json.RawMessage(`{"domain":"Healthcare"}`),
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
		{
			name:  "bytes",
			input: []byte(`{"domain":"Healthcare"}`),
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
		{
			name:  "structured value",
			input: map[string]string{"domain": "Healthcare"},
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual, err := outputText(test.input)
			require.NoError(t, err)
			require.Equal(t, test.expect, actual)
		})
	}
}
