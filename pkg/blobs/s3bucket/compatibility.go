package s3bucket

// This file contains compatibility helpers when using the AWS Go SDK with
// non-AWS S3-compatible endpoints.

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	signer "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.opentelemetry.io/otel/attribute"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

//===========================================
// AWS SDK Compatibility
//===========================================

type Compatibility interface {
	AppendConfigOptions(opts []func(*config.LoadOptions) error) []func(*config.LoadOptions) error
	AppendClientOptions(opts []func(*s3.Options)) []func(*s3.Options)
}

type ComptatibilityType string

const (
	NoCompatibilityType  ComptatibilityType = "none"
	CompatibilityTypeGCS ComptatibilityType = "gcs"
)

type NoCompat struct{}

func (n *NoCompat) AppendConfigOptions(opts []func(*config.LoadOptions) error) []func(*config.LoadOptions) error {
	return opts
}

func (n *NoCompat) AppendClientOptions(opts []func(*s3.Options)) []func(*s3.Options) {
	return opts
}

func LoadCompatibility(c ComptatibilityType) Compatibility {
	switch c {
	case CompatibilityTypeGCS:
		return &GCSCompatibility{}
	default:
		return &NoCompat{}
	}
}

//===========================================
// Google Cloud Storage (GCS) Compatibility
//===========================================

type GCSCompatibility struct{}

func (g *GCSCompatibility) AppendConfigOptions(opts []func(*config.LoadOptions) error) []func(*config.LoadOptions) error {
	return append(opts, config.WithRequestChecksumCalculation(aws.RequestChecksumCalculationWhenRequired))
}

func (g *GCSCompatibility) AppendClientOptions(opts []func(*s3.Options)) []func(*s3.Options) {
	opts = append(opts, withGCSHTTPSigner())
	return append(opts, withUsePathStyle(true)) // GCS should always use path style access
}

func isGCSEndpoint(endpoint string) bool {
	if u, err := url.Parse(endpoint); err == nil {
		if strings.EqualFold(u.Host, "storage.googleapis.com") {
			return true
		}
	}
	return false
}

// Google Cloud Storage can rewrite the Accept-Encoding header at its proxy,
// which causes signature verification failure and a 403. This signer removes
// the header before signing the request, then adds it back afterwards.
//
// See:
//   - https://github.com/aws/aws-sdk-go-v2/issues/1816
//   - https://discuss.google.dev/t/server-side-modification-of-header-seems-to-cause-signaturedoesnotmatch-error/141788.
type gcsHTTPSigner struct {
	wrapped s3.HTTPSignerV4
}

func (s gcsHTTPSigner) SignHTTP(ctx context.Context, credentials aws.Credentials, req *http.Request, payloadHash string, service string, region string, signingTime time.Time, optFns ...func(*signer.SignerOptions)) error {
	acceptEncoding := req.Header.Get("Accept-Encoding")
	hadAcceptEncoding := req.Header.Values("Accept-Encoding") != nil
	req.Header.Del("Accept-Encoding")
	defer func() {
		if hadAcceptEncoding {
			req.Header.Set("Accept-Encoding", acceptEncoding)
		}
	}()
	err := s.wrapped.SignHTTP(ctx, credentials, req, payloadHash, service, region, signingTime, optFns...)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "blobs.s3bucket.sign_failed",
			attribute.String("error.message", err.Error()),
			attribute.String("service", service),
			attribute.String("region", region),
		)
		rlog.ErrorAttrs(ctx, "s3 blobstore: failed to sign GCS request",
			slog.Any("error", err),
			slog.String("service", service),
			slog.String("region", region),
		)
	}
	return err
}

func withGCSHTTPSigner() func(*s3.Options) {
	return func(opts *s3.Options) {
		opts.HTTPSignerV4 = gcsHTTPSigner{wrapped: opts.HTTPSignerV4}
	}
}
