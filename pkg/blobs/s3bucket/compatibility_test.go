package s3bucket

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Ensure that isGCSEndpoint correctly identifies GCS endpoints.
func TestIsGCSEndpoint(t *testing.T) {
	tcs := []struct {
		ep   string
		want bool
	}{
		{
			ep:   "https://storage.googleapis.com/",
			want: true,
		},
		{
			ep:   "https://storage.googleapis.com",
			want: true,
		},
		{
			ep:   "https://not.storage.googleapis.com",
			want: false,
		},
		{
			ep:   "https://s3.amazonaws.com",
			want: false,
		},
		{
			ep:   "http://localhost",
			want: false,
		},
	}

	for _, tc := range tcs {
		require.Equal(t, tc.want, isGCSEndpoint(tc.ep))
	}
}
