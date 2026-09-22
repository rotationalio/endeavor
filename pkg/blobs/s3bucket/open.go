package s3bucket

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/dsn"
)

// Open loads AWS configuration and builds a [Store] from a parsed s3:// DSN.
// Expected DSN shape:
//
//	s3://bucket[/prefix]?region=...&endpoint=...&path_style=true&profile=...
func Open(ctx context.Context, d *dsn.DSN) (_ *Store, err error) {
	if d.Provider != Scheme {
		return nil, errors.Join(errors.ErrUnknownScheme, fmt.Errorf("expected provider %q, got %q", Scheme, d.Provider))
	}

	// The S3 bucket name is required and taken from [dsn.DSN.Host]; the optional
	// object prefix is from [dsn.DSN.Path].
	//
	// Example ('prefix' in square brackets): s3://bucket-name/[prefix/to/objects]
	bucket := strings.TrimSpace(d.Host)
	if bucket == "" {
		return nil, errors.Join(errors.ErrUnhandledURI, fmt.Errorf("s3 blobstore DSN missing bucket (host)"))
	}
	prefix := strings.Trim(d.Path, "/")

	// Load [dsn.DSN.Options]
	region := strings.TrimSpace(d.Options["region"])
	endpoint := strings.TrimSpace(d.Options["endpoint"])
	usePathStyle := optionBool(d.Options, "path_style", "use_path_style")
	profile := strings.TrimSpace(d.Options["profile"])

	// Load compatability
	ct := NoCompatabilityType
	if isGCSEndpoint(endpoint) {
		ct = CompatabilityTypeGCS
	}
	compat := LoadCompatability(ct)

	// Client configuration options
	cfgOpts := make([]func(*config.LoadOptions) error, 0)
	if region != "" {
		cfgOpts = append(cfgOpts, config.WithRegion(region))
	}
	if profile != "" {
		cfgOpts = append(cfgOpts, config.WithSharedConfigProfile(profile))
	}
	compat.AppendConfigOptions(cfgOpts)

	// Load configuration
	var cfg aws.Config
	if cfg, err = config.LoadDefaultConfig(ctx, cfgOpts...); err != nil {
		return nil, err
	}

	// Client options
	cliOpts := make([]func(o *s3.Options), 0)
	if usePathStyle {
		cliOpts = append(cliOpts, withUsePathStyle(usePathStyle))
	}
	if endpoint != "" {
		cliOpts = append(cliOpts, withEndpoint(endpoint))
	}
	compat.AppendClientOptions(cliOpts)

	// Load client and blobstore
	teltrace.AddSpanEvent(ctx, "blobs.s3.opened",
		attribute.String("bucket", bucket),
		attribute.String("prefix", prefix),
		attribute.String("region", region),
		attribute.String("endpoint", endpoint),
		attribute.Bool("path_stype", usePathStyle),
		attribute.String("profile", profile),
		attribute.String("compatability", string(ct)),
	)
	client := s3.NewFromConfig(cfg, cliOpts...)
	return New(client, bucket, prefix), nil
}

func withEndpoint(endpoint string) func(o *s3.Options) {
	if endpoint != "" {
		return func(o *s3.Options) {
			o.BaseEndpoint = aws.String(strings.TrimRight(endpoint, "/"))
		}
	}
	return func(o *s3.Options) {}
}

func withUsePathStyle(usePathStyle bool) func(o *s3.Options) {
	return func(o *s3.Options) {
		o.UsePathStyle = usePathStyle
	}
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
