package s3bucket

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Ensure that isGCSEndpoint correctly identifies GCS endpoints.
func TestIsGCSEndpoint(t *testing.T) {
	tcs := []struct {
		ep   string
        assert require.BoolAssertionFunc
	}{
		{
			ep:   "https://storage.googleapis.com/",
			assert: require.True,
		},
		{
			ep:   "https://storage.googleapis.com",
			assert: require.True,
		},
		{
			ep:   "https://not.storage.googleapis.com",
			assert: require.False,
		},
		{
			ep:   "https://s3.amazonaws.com",
			assert: require.False,
		},
		{
			ep:   "http://localhost",
			assert: require.False,
		},
	}

	for _, tc := range tcs {
		tc.assert(t, isGCSEndpoint(tc.ep))
	}
}
