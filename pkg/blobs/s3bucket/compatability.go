package s3bucket

// This file contains compatability helpers when using the AWS Go SDK with
// non-AWS S3-compatible endpoints.

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	signer "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

//===========================================
// AWS SDK Compatability
//===========================================

type Compatability interface {
	AppendConfigOptions(opts []func(*config.LoadOptions) error)
	AppendClientOptions(opts []func(*s3.Options))
}

type ComptatabilityType string

const (
	NoCompatabilityType  ComptatabilityType = "none"
	CompatabilityTypeGCS ComptatabilityType = "gcs"
)

type NoCompat struct{}

func (n *NoCompat) AppendConfigOptions(opts []func(*config.LoadOptions) error) {}
func (n *NoCompat) AppendClientOptions(opts []func(*s3.Options))               {}

func LoadCompatability(c ComptatabilityType) Compatability {
	switch c {
	case CompatabilityTypeGCS:
		return &GCSCompatability{}
	default:
		return &NoCompat{}
	}
}

//===========================================
// Google Cloud Storage (GCS) Compatability
//===========================================

type GCSCompatability struct{}

func (g *GCSCompatability) AppendConfigOptions(opts []func(*config.LoadOptions) error) {
	_ = append(opts, config.WithRequestChecksumCalculation(aws.RequestChecksumCalculationWhenRequired))
}

func (g *GCSCompatability) AppendClientOptions(opts []func(*s3.Options)) {
	_ = append(opts, withGCSHTTPSigner())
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
	req.Header.Del("Accept-Encoding")
	defer req.Header.Set("Accept-Encoding", acceptEncoding)
	return s.wrapped.SignHTTP(ctx, credentials, req, payloadHash, service, region, signingTime, optFns...)
}

func withGCSHTTPSigner() func(*s3.Options) {
	return func(opts *s3.Options) {
		opts.HTTPSignerV4 = gcsHTTPSigner{wrapped: opts.HTTPSignerV4}
	}
}
