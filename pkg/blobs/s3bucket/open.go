package s3bucket

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/dsn"
)

// Open loads AWS configuration and builds a [Store] from a parsed s3:// DSN.
// Expected DSN shape:
//
//	s3://bucket[/prefix]?region=...&endpoint=...&path_style=true&profile=...
func Open(ctx context.Context, d *dsn.DSN) (*Store, error) {
	// Validate that the DSN uses the correct "s3" scheme (must match expected provider).
	if d.Provider != Scheme {
		return nil, errors.Join(errors.ErrUnknownScheme, fmt.Errorf("expected provider %q, got %q", Scheme, d.Provider))
	}

	// The S3 bucket name is taken from the DSN host; the optional object prefix is from the path.
	bucket := strings.TrimSpace(d.Host)
	if bucket == "" {
		return nil, errors.Join(errors.ErrUnhandledURI, fmt.Errorf("s3 blobstore DSN missing bucket (host)"))
	}
	prefix := strings.Trim(d.Path, "/")

	// Extract S3 configuration from DSN query parameters with suitable defaults.
	region := strings.TrimSpace(d.Options["region"])
	if region == "" {
		// Default to "auto" for region if not explicitly set, to support generic S3-compatible services (e.g. MinIO, R2).
		region = "auto"
	}
	endpoint := strings.TrimSpace(d.Options["endpoint"])
	profile := strings.TrimSpace(d.Options["profile"])
	usePathStyle := optionBool(d.Options, "path_style", "use_path_style")

	// Build AWS SDK configuration options according to extracted parameters.
	opts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}
	if profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(profile))
	}

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, err
	}

	// Configure the AWS SDK for GCS compatibility if we are using GCS.
	if isGCS(endpoint) {
		cfg.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
	}

	// Initialize S3 client, allowing for optional custom endpoint and path-style addressing.
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(strings.TrimRight(endpoint, "/"))
		}
		o.UsePathStyle = usePathStyle

		// Configure GCS-compatible HTTP signer if we are using GCS.
		if isGCS(endpoint) {
			o.HTTPSignerV4 = gcsHTTPSigner{wrapped: o.HTTPSignerV4}
		}
	})

	return New(client, bucket, prefix), nil
}

// optionBool returns true if any of keys is present in o with a truthy value
// ("1", "true", "yes", "on", case-insensitive).
func optionBool(o dsn.Options, keys ...string) bool {
	for _, k := range keys {
		v := strings.TrimSpace(strings.ToLower(o[k]))
		switch v {
		case "1", "true", "yes", "on":
			return true
		}
	}
	return false
}
