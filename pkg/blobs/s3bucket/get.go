package s3bucket

import (
	"context"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.rtnl.ai/endeavor/pkg/blobs/internal/contentpath"
	"go.rtnl.ai/endeavor/pkg/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// Get opens the object for uri and returns a stream. The caller must close the
// stream. Missing blobs return [errors.ErrBlobNotFound] (no raw S3 error in the
// returned message). Other failures return [errors.ErrBlobReadFailed]; the
// underlying error is recorded on the span only.
func (s *Store) Get(ctx context.Context, uri string) (rc io.ReadCloser, err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.s3bucket.get")
	var spanErr error
	defer func() {
		se := spanErr
		if se == nil {
			se = err
		}
		spanEnd("blob read", se)
	}()

	// Map uri to the object key for this store.
	key, err := s.ObjectKeyFromURI(uri)
	if err != nil {
		return nil, err
	}
	span.SetAttributes(semconv.AWSS3Bucket(s.bucket), semconv.AWSS3Key(key))

	// Get the object from the bucket.
	rc, sr, err := s.getObjectStream(ctx, key)
	if sr != nil {
		spanErr = sr
		teltrace.AddSpanEvent(ctx, "blobs.s3bucket.get_failed",
			attribute.String("error.message", sr.Error()),
			semconv.AWSS3Bucket(s.bucket),
			semconv.AWSS3Key(key),
		)
	}
	return rc, err
}

// GetByHash opens the object for a 64-digit SHA-256 hex string using the same path
// rule as Put. It does not list the bucket; the path is computed from the hash
// alone. Invalid digest input returns [errors.ErrInvalidBlobSHA256Hex]. Missing
// blobs and other failures use the same errors as Get.
func (s *Store) GetByHash(ctx context.Context, sha256Hex string) (rc io.ReadCloser, err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.s3bucket.getByHash")
	var spanErr error
	defer func() {
		se := spanErr
		if se == nil {
			se = err
		}
		spanEnd("blob read by digest", se)
	}()

	// Accept common hex input shapes, then build the same path Put would use.
	hexNorm, err := contentpath.NormalizeSHA256Hex(sha256Hex)
	if err != nil {
		return nil, err
	}

	relPath, err := contentpath.RelPathFromHex(hexNorm)
	if err != nil {
		return nil, err
	}

	key := s.objectKey(relPath)
	span.SetAttributes(semconv.AWSS3Bucket(s.bucket), semconv.AWSS3Key(key))

	// Get the object from the bucket.
	rc, sr, err := s.getObjectStream(ctx, key)
	if sr != nil {
		spanErr = sr
		teltrace.AddSpanEvent(ctx, "blobs.s3bucket.get_failed",
			attribute.String("error.message", sr.Error()),
			semconv.AWSS3Bucket(s.bucket),
			semconv.AWSS3Key(key),
		)
	}
	return rc, err
}

// getObjectStream runs GetObject for key. On failure, spanRecord is the
// underlying API error (for tracing) and err is [errors.ErrBlobNotFound] or
// [errors.ErrBlobReadFailed].
func (s *Store) getObjectStream(ctx context.Context, key string) (body io.ReadCloser, spanRecord error, err error) {
	out, apiErr := s.api.GetObject(ctx, &awss3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if apiErr != nil {
		if isNotFound(apiErr) {
			return nil, apiErr, errors.ErrBlobNotFound
		}
		return nil, apiErr, errors.ErrBlobReadFailed
	}
	return out.Body, nil, nil
}
