package s3bucket

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
)

// Ensure that isGCSEndpoint correctly identifies GCS endpoints.
func TestIsGCSEndpoint(t *testing.T) {
	tcs := []struct {
		ep     string
		assert require.BoolAssertionFunc
	}{
		{
			ep:     "https://storage.googleapis.com/",
			assert: require.True,
		},
		{
			ep:     "https://storage.googleapis.com",
			assert: require.True,
		},
		{
			ep:     "https://not.storage.googleapis.com",
			assert: require.False,
		},
		{
			ep:     "https://s3.amazonaws.com",
			assert: require.False,
		},
		{
			ep:     "http://localhost",
			assert: require.False,
		},
	}

	for _, tc := range tcs {
		tc.assert(t, isGCSEndpoint(tc.ep))
	}
}

// Ensures that GCSCompatibility appends the correct options to the config and
// client.
func TestGCSCompatibilityAppendsOptions(t *testing.T) {
	compat := &GCSCompatibility{}

	configOpts := []func(*config.LoadOptions) error{config.WithRegion("auto")}
	configOpts = compat.AppendConfigOptions(configOpts)
	require.Len(t, configOpts, 2)

	var loadOpts config.LoadOptions
	for _, opt := range configOpts {
		require.NoError(t, opt(&loadOpts))
	}
	require.Equal(t, "auto", loadOpts.Region)
	require.Equal(t, aws.RequestChecksumCalculationWhenRequired, loadOpts.RequestChecksumCalculation)

	clientOpts := []func(*s3.Options){withUsePathStyle(false)}
	clientOpts = compat.AppendClientOptions(clientOpts)
	require.Len(t, clientOpts, 3)

	var options s3.Options
	for _, opt := range clientOpts {
		opt(&options)
	}
	require.True(t, options.UsePathStyle)
	require.IsType(t, gcsHTTPSigner{}, options.HTTPSignerV4)
}
