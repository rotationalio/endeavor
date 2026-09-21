package s3bucket

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsGCS(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		want     bool
	}{
		{
			name:     "GCS",
			endpoint: "https://storage.googleapis.com",
			want:     true,
		},
		{
			name:     "GCS is case insensitive",
			endpoint: "https://STORAGE.GOOGLEAPIS.COM/bucket",
			want:     true,
		},
		{
			name:     "localhost",
			endpoint: "http://localhost:9000",
			want:     false,
		},
		{
			name:     "AWS",
			endpoint: "https://s3.us-east-1.amazonaws.com",
			want:     false,
		},
		{
			name:     "MinIO",
			endpoint: "http://minio:9000",
			want:     false,
		},
		{
			name:     "unrelated Google host",
			endpoint: "https://www.googleapis.com",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isGCS(tt.endpoint); got != tt.want {
				require.Equal(t, tt.want, got, "isGCS(%q) = %v, want %v", tt.endpoint, got, tt.want)
			}
		})
	}
}
