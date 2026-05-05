package dsn_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
)

func TestParse(t *testing.T) {
	// Test cases for parsing DSN strings
	tests := []struct {
		dsn      string
		expected *dsn.DSN
		err      error
	}{
		{
			dsn: "bolt:////tmp/test.db",
			expected: &dsn.DSN{
				Scheme:  "bolt",
				Path:    "/tmp/test.db",
				Options: make(map[string]string, 0),
			},
		},
		{
			dsn: "postgres://user:pass@localhost/dbname?readonly=true",
			expected: &dsn.DSN{
				Scheme:   "postgres",
				Host:     "localhost",
				Path:     "dbname",
				Username: "user",
				Password: "pass",
				ReadOnly: true,
				Options:  make(map[string]string, 0),
			},
		},
		{
			dsn: "postgres://tester:secret@localhost:6543/testing?readonly=true&sslmode=disable",
			expected: &dsn.DSN{
				Scheme:   "postgres",
				Host:     "localhost:6543",
				Path:     "testing",
				Username: "tester",
				Password: "secret",
				ReadOnly: true,
				Options:  map[string]string{"sslmode": "disable"},
			},
		},
		{
			dsn: "honu://trtl.time.rtnl.ai",
			expected: &dsn.DSN{
				Scheme:  "honu",
				Host:    "trtl.time.rtnl.ai",
				Options: make(map[string]string, 0),
			},
		},
		{
			dsn: "mock:///",
			expected: &dsn.DSN{
				Scheme:  "mock",
				Path:    "",
				Options: make(map[string]string, 0),
			},
		},
		{
			dsn:      "foo",
			expected: nil,
			err:      errors.ErrMissingScheme,
		},
		{
			dsn:      "bolt://",
			expected: nil,
			err:      errors.ErrMissingHostOrPath,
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
				Scheme:  "bolt",
				Path:    "/tmp/test.db",
				Options: map[string]string{},
			},
			expected: "bolt:////tmp/test.db",
		},
		{
			dsn: &dsn.DSN{
				Scheme:   "postgres",
				Host:     "localhost",
				Path:     "dbname",
				Username: "user",
				Password: "pass",
				ReadOnly: true,
				Options:  map[string]string{"sslmode": "disable"},
			},
			expected: "postgres://user:pass@localhost/dbname?sslmode=disable",
		},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("TestCase%d", i), func(t *testing.T) {
			result := tc.dsn.String()
			require.Equal(t, tc.expected, result, "expected %s for test case %d", tc.expected, i)
		})
	}
}

func TestHostPort(t *testing.T) {
	t.Run("HappyPath", func(t *testing.T) {
		dsn := &dsn.DSN{
			Scheme: "postgres",
			Host:   "localhost:5432",
		}
		host, port, err := dsn.HostPort()
		require.NoError(t, err)
		require.Equal(t, "localhost", host)
		require.Equal(t, 5432, port)
	})
	t.Run("InvalidHost", func(t *testing.T) {
		dsn := &dsn.DSN{
			Scheme: "postgres",
			Host:   "localhost:5432:8080",
		}
		host, port, err := dsn.HostPort()
		require.Error(t, err)
		require.Equal(t, "", host)
		require.Equal(t, 0, port)
	})
	t.Run("InvalidPort", func(t *testing.T) {
		dsn := &dsn.DSN{
			Scheme: "postgres",
			Host:   "localhost:foo",
		}
		host, port, err := dsn.HostPort()
		require.Error(t, err)
		require.Equal(t, "", host)
		require.Equal(t, 0, port)
	})
}

func TestClone(t *testing.T) {
	dsn := &dsn.DSN{
		Scheme:   "postgres",
		Host:     "localhost",
		Path:     "testing",
		Username: "tester",
		Password: "secret",
		ReadOnly: true,
		Options:  map[string]string{"sslmode": "disable"},
	}

	clone := dsn.Clone()
	require.Equal(t, dsn, clone)
	require.NotSame(t, dsn, clone)
	require.NotSame(t, &dsn.Options, &clone.Options)
	require.Equal(t, dsn.Options, clone.Options)
	require.Equal(t, dsn.Options["sslmode"], clone.Options["sslmode"])
}
