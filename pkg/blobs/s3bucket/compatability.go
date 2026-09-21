package s3bucket

// This file contains compatability helpers when using the AWS Go SDK with
// non-AWS S3-compatible endpoints.

import (
	"context"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	signer "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

//===========================================
// Compatability Type
//===========================================

//go:generate enumify -names compatTypeNames
type CompatabilityType uint8

const (
	// The default compatability type; no special configuration for the AWS Go
	// SDK is performed.
	CompatabilityTypeDefault CompatabilityType = iota
	// Google Cloud Storage (GCS) compatability type.
	CompatabilityTypeGCS
)

var compatTypeNames = []string{
	"default",
	"gcs",
}

// Applies compatability settings to an AWS SDK config based on the given
// compatability type.
func applyAWSSDKConfigCompatability(cfg *aws.Config, compat CompatabilityType) {
	switch compat {
	case CompatabilityTypeGCS:
		cfg.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
	}
}

// Applies compatability settings to an AWS SDK client based on the given
// compatability type.
func applyAWSSDKClientCompatability(opts *s3.Options, compat CompatabilityType) {
	switch compat {
	case CompatabilityTypeGCS:
		opts.HTTPSignerV4 = gcsHTTPSigner{wrapped: opts.HTTPSignerV4}
	}
}

//===========================================
// Google Cloud Storage (GCS) Compatability
//===========================================

// Google Cloud Storage can rewrite Accept-Encoding at its proxy after
// SigV4 canonicalization. Excluding it from the signature avoids 403
// SignatureDoesNotMatch responses.
//
// See:
//   - https://github.com/aws/aws-sdk-go-v2/issues/1816
//   - https://discuss.google.dev/t/server-side-modification-of-header-seems-to-cause-signaturedoesnotmatch-error/141788.
type gcsHTTPSigner struct {
	wrapped s3.HTTPSignerV4
}

// Temporarily removes the Accept-Encoding header from the request before
// signing, then restores it after.
func (s gcsHTTPSigner) SignHTTP(ctx context.Context, credentials aws.Credentials, req *http.Request, payloadHash string, service string, region string, signingTime time.Time, optFns ...func(*signer.SignerOptions)) error {
	acceptEncoding := req.Header.Get("Accept-Encoding")
	req.Header.Del("Accept-Encoding")
	defer req.Header.Set("Accept-Encoding", acceptEncoding)
	return s.wrapped.SignHTTP(ctx, credentials, req, payloadHash, service, region, signingTime, optFns...)
}
