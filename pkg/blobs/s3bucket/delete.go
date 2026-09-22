package s3bucket

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.rtnl.ai/endeavor/pkg/blobs/internal/contentpath"
	"go.rtnl.ai/endeavor/pkg/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// Delete removes the object for uri. Removing an already-deleted blob succeeds
// (no error). Other failures return [errors.ErrBlobDeleteFailed] with a short
// caller-facing message; the underlying error is recorded on the span only.
func (s *Store) Delete(ctx context.Context, uri string) (err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.s3bucket.delete")
	var spanErr error
	defer func() {
		se := spanErr
		if se == nil {
			se = err
		}
		spanEnd("blob deleted", se)
	}()

	// Map uri to the object key for this store.
	key, err := s.ObjectKeyFromURI(uri)
	if err != nil {
		return err
	}
	span.SetAttributes(semconv.AWSS3Bucket(s.bucket), semconv.AWSS3Key(key))

	// Delete the object from the bucket.
	sr, err := s.deleteObject(ctx, key)
	if sr != nil {
		spanErr = sr
		teltrace.AddSpanEvent(ctx, "blobs.s3bucket.delete_failed",
			attribute.String("error.message", sr.Error()),
			semconv.AWSS3Bucket(s.bucket),
			semconv.AWSS3Key(key),
		)
	}
	return err
}

// DeleteByHash removes the blob for a digest string, using the same storage path
// as Put. Invalid digest input returns [errors.ErrInvalidBlobSHA256Hex] like
// GetByHash. Missing blobs are ignored (nil error), matching [Store.Delete] by
// URI. Other failures return [errors.ErrBlobDeleteFailed]; the underlying error
// is recorded on the span only.
func (s *Store) DeleteByHash(ctx context.Context, sha256Hex string) (err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.s3bucket.deleteByHash")
	var spanErr error
	defer func() {
		se := spanErr
		if se == nil {
			se = err
		}
		spanEnd("blob deleted by digest", se)
	}()

	// Resolve the digest to the object key (same steps as GetByHash, without reading).
	hexNorm, err := contentpath.NormalizeSHA256Hex(sha256Hex)
	if err != nil {
		return err
	}

	relPath, err := contentpath.RelPathFromHex(hexNorm)
	if err != nil {
		return err
	}
	key := s.objectKey(relPath)
	span.SetAttributes(semconv.AWSS3Bucket(s.bucket), semconv.AWSS3Key(key))

	// Delete the object from the bucket.
	sr, err := s.deleteObject(ctx, key)
	if sr != nil {
		spanErr = sr
		teltrace.AddSpanEvent(ctx, "blobs.s3bucket.delete_failed",
			attribute.String("error.message", sr.Error()),
			semconv.AWSS3Bucket(s.bucket),
			semconv.AWSS3Key(key),
		)
	}
	return err
}

// deleteObject removes key from the bucket. Missing keys succeed (nil, nil).
// On other API errors, spanRecord is the underlying error (for tracing) and err
// is [errors.ErrBlobDeleteFailed].
func (s *Store) deleteObject(ctx context.Context, key string) (spanRecord error, err error) {
	_, apiErr := s.api.DeleteObject(ctx, &awss3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if apiErr == nil {
		return nil, nil
	}
	if isNotFound(apiErr) {
		return nil, nil
	}
	return apiErr, errors.ErrBlobDeleteFailed
}
