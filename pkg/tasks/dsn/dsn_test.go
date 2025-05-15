package dsn_test

import (
	"fmt"
	"testing"

	"github.com/rotationalio/endeavor/pkg/tasks/dsn"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	// Test cases for parsing DSN strings
	tests := []struct {
		dsn      string
		expected string
		err      error
	}{
		{
			dsn:      "amqp://guest:guest@localhost:5672/",
			expected: "amqp",
		},
		{
			dsn:      "redis://localhost:6379/0",
			expected: "redis",
		},
		{
			dsn: "sqlite:////tmp/test.db",
			err: fmt.Errorf("could not parse valid scheme from dsn: %s", "sqlite:////tmp/test.db"),
		},
	}
	for i, tc := range tests {
		t.Run(fmt.Sprintf("TestCase%d", i), func(t *testing.T) {
			scheme, err := dsn.ParseScheme(tc.dsn)

			if tc.err != nil {
				require.Error(t, err)
				require.Equal(t, tc.err.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, scheme)
			}
		})
	}
}
