package horizon_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon"
)

func TestTransfer(t *testing.T) {
	PrepareFixtures(t)

	// This is an end to end test of the Transfer function that also exercises most of
	// the zip methods and functions for the importer and exporter (e.g. in the happy path).
	src, err := horizon.Open("testdata/travel.zip", horizon.ModeRead)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, src.Close()) })

	dst, err := horizon.Open(filepath.Join(t.TempDir(), "horizon_transfer_test.zip"), horizon.ModeWrite)
	require.NoError(t, err)

	require.NoError(t, horizon.Transfer(src, dst))
	require.NoError(t, dst.Close())
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{input: "Hello-World", expected: "hello_world"},
		{input: "Hello_World", expected: "hello_world"},
		{input: "_hello-World-", expected: "hello_world"},
		{input: "/hello-world", expected: "hello_world"},
		{input: "---hello-world-------", expected: "hello_world"},
		{input: "\\/-_hello-world\\/-", expected: "hello_world"},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("TC%02d", i), func(t *testing.T) {
			require.Equal(t, tc.expected, horizon.Normalize(tc.input))
		})
	}
}
