package dsn_test

import (
	"fmt"
	"testing"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	// Test cases for parsing DSN strings
	tests := []struct {
		dsn      string
		expected *dsn.DSN
		err      error
	}{
		{
			dsn: "sqlite:////tmp/test.db",
			expected: &dsn.DSN{
				Scheme: "sqlite",
				Path:   "/tmp/test.db",
			},
		},
		{
			dsn: "postgres://user:pass@localhost/dbname?readonly=true",
			expected: &dsn.DSN{
				Scheme:   "postgres",
				Path:     "dbname",
				ReadOnly: true,
			},
		},
		{
			dsn:      "foo",
			expected: nil,
			err:      errors.ErrInvalidDSN,
		},
		{
			dsn:      "sqlite://",
			expected: nil,
			err:      errors.ErrInvalidDSN,
		},
		{
			dsn:      "cache_object:foo/bar",
			expected: nil,
			err:      errors.ErrDSNParse,
		},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("TestCase%d", i), func(t *testing.T) {
			parsed, err := dsn.Parse(tc.dsn)

			if tc.err != nil {
				require.ErrorIs(t, err, tc.err, "expected error for test case %d", i)
				require.Nil(t, parsed, "expected nil for test case %d", i)
			} else {
				require.NoError(t, err, "unexpected error for test case %d", i)
				require.Equal(t, tc.expected, parsed, "expected %v for test case %d", tc.expected, i)
			}
		})
	}
}

func TestString(t *testing.T) {
	// Test cases for converting DSN to string
	tests := []struct {
		dsn      *dsn.DSN
		expected string
	}{
		{
			dsn: &dsn.DSN{
				Scheme:  "sqlite",
				Path:    "/tmp/test.db",
				Options: map[string]string{},
			},
			expected: "sqlite:////tmp/test.db",
		},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("TestCase%d", i), func(t *testing.T) {
			result := tc.dsn.String()
			require.Equal(t, tc.expected, result, "expected %s for test case %d", tc.expected, i)
		})
	}
}
