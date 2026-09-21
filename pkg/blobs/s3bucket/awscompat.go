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
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

//===========================================
// Google Cloud Storage (GCS) Compatability
//===========================================

// HACK: Google Cloud Storage can rewrite Accept-Encoding at its proxy after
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

// Returns true if the endpoint hostname is "storage.googleapis.com".
func isGCS(endpoint string) bool {
	if endpointURL, parseErr := url.Parse(endpoint); parseErr == nil {
		return strings.EqualFold(endpointURL.Hostname(), "storage.googleapis.com")
	}
	return false
}
