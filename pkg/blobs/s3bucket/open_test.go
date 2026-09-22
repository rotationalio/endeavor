package s3bucket

import (
	"context"
	"os"
	"reflect"
	"testing"
	"unsafe"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/x/dsn"
)

// Ensures that all DSN options necessary/optional for opening an S3 blobstore
// are applied correctly.
func TestOpenAppliesDSNOptions(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test-access-key")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test-secret-key")

	// Config file for testing AWS profile
	configFile := t.TempDir() + "/config"
	require.NoError(t, os.WriteFile(configFile, []byte("[profile test-profile]\nregion = us-east-1\n"), 0600))
	t.Setenv("AWS_CONFIG_FILE", configFile)

	tests := []struct {
		name      string
		uri       string
		bucket    string
		prefix    string
		region    string
		endpoint  string
		pathStyle bool
	}{
		{
			name:      "all options",
			uri:       "s3://my-bucket/prod/blobs/?region=us-west-2&endpoint=https://s3.example.com/&path_style=true&profile=test-profile",
			bucket:    "my-bucket",
			prefix:    "prod/blobs",
			region:    "us-west-2",
			endpoint:  "https://s3.example.com",
			pathStyle: true,
		},
		{
			name:      "use path style alias",
			uri:       "s3://alias-bucket/prefix?region=eu-west-1&endpoint=http://localhost:9000&use_path_style=on",
			bucket:    "alias-bucket",
			prefix:    "prefix",
			region:    "eu-west-1",
			endpoint:  "http://localhost:9000",
			pathStyle: true,
		},
		{
			name:      "GCS endpoint",
			uri:       "s3://gcs-bucket/data?region=auto&endpoint=https://storage.googleapis.com/&path_style=1",
			bucket:    "gcs-bucket",
			prefix:    "data",
			region:    "auto",
			endpoint:  "https://storage.googleapis.com",
			pathStyle: true,
		},
		{
			name:   "no options",
			uri:    "s3://plain-bucket/prefix",
			bucket: "plain-bucket",
			prefix: "prefix",
		},
		{
			name:      "ignored options",
			uri:       "s3://ignored-bucket/prefix?unknown=value&another_option=true&path_style=true",
			bucket:    "ignored-bucket",
			prefix:    "prefix",
			pathStyle: true,
		},
		{
			name:      "URL encoded options",
			uri:       "s3://encoded-bucket/encoded%2Fprefix?region=us-east-2&endpoint=https%3A%2F%2Fs3.example.com%2F&path_style=true&profile=test-profile",
			bucket:    "encoded-bucket",
			prefix:    "encoded/prefix",
			region:    "us-east-2",
			endpoint:  "https://s3.example.com",
			pathStyle: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := dsn.Parse(tt.uri)
			require.NoError(t, err)

			store, err := Open(context.Background(), parsed)
			require.NoError(t, err)
			require.NotNil(t, store)
			require.Equal(t, tt.bucket, store.bucket)
			require.Equal(t, tt.prefix, store.prefix)

			client, ok := store.api.(*s3.Client)
			require.True(t, ok)
			options := s3ClientOptions(t, client)
			require.Equal(t, tt.region, options.Region)
			if tt.endpoint == "" {
				require.Nil(t, options.BaseEndpoint)
			} else {
				require.Equal(t, tt.endpoint, *options.BaseEndpoint)
			}
			require.Equal(t, tt.pathStyle, options.UsePathStyle)
		})
	}
}

// s3.Client does not expose its resolved options so we do some unsafe pointer
// magic to read the options
func s3ClientOptions(t *testing.T, client *s3.Client) s3.Options {
	t.Helper()
	field := reflect.ValueOf(client).Elem().FieldByName("options")
	return *(*s3.Options)(unsafe.Pointer(field.UnsafeAddr()))
}
