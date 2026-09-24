package s3bucket

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/dsn"
	"go.rtnl.ai/x/rlog"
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

	// Load compatibility
	ct := NoCompatibilityType
	if isGCSEndpoint(endpoint) {
		rlog.Info("s3 blobstore: using GCS compatibility")
		ct = CompatibilityTypeGCS
	}
	compat := LoadCompatibility(ct)

	rlog.DebugAttrs(ctx, "s3 blobstore: opening",
		slog.String("bucket", bucket),
		slog.String("prefix", prefix),
		slog.String("region", region),
		slog.String("endpoint", endpoint),
		slog.Bool("path_stype", usePathStyle),
		slog.String("profile", profile),
		slog.String("compatibility", string(ct)),
	)

	// Client configuration options
	cfgOpts := make([]func(*config.LoadOptions) error, 0)
	if region != "" {
		cfgOpts = append(cfgOpts, config.WithRegion(region))
	}
	if profile != "" {
		cfgOpts = append(cfgOpts, config.WithSharedConfigProfile(profile))
	}
	cfgOpts = compat.AppendConfigOptions(cfgOpts)

	// Load configuration
	var cfg aws.Config
	if cfg, err = config.LoadDefaultConfig(ctx, cfgOpts...); err != nil {
		rlog.ErrorAttrs(ctx, "s3 blobstore: failed to load S3 configuration",
			slog.Any("error", err),
			slog.String("bucket", bucket),
			slog.String("endpoint", endpoint),
			slog.String("profile", profile),
		)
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
	cliOpts = compat.AppendClientOptions(cliOpts)

	// Load client and blobstore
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
