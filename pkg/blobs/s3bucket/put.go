package s3bucket

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.rtnl.ai/endeavor/pkg/blobs/internal/contentpath"
	"go.rtnl.ai/endeavor/pkg/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// Put reads src to the end, hashes the bytes, and stores one object under a path
// derived only from that hash (see [contentpath.RelPathFromHex]). It returns an
// s3:// URI that [Store.Get] accepts. If an object for that hash is already
// present, Put returns the same canonical URI with [errors.ErrAlreadyExists] and
// leaves the existing object unchanged.
func (s *Store) Put(ctx context.Context, src io.Reader) (uri string, err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.s3bucket.put")
	defer func() { spanEnd("blob written", err) }()

	if src == nil {
		return "", errors.ErrBlobPutNilReader
	}

	// Stream to a temp file and hash in one pass (same idea as filefolder pending/).
	tmp, err := os.CreateTemp("", "blobs-s3-put-*")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), src)
	if err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err = tmp.Close(); err != nil {
		return "", err
	}

	// Build the content-addressed object key (digest → rel path → key under prefix).
	hexDigest := fmt.Sprintf("%x", h.Sum(nil))
	relPath, err := contentpath.RelPathFromHex(hexDigest)
	if err != nil {
		return "", err
	}
	uri = s.canonicalURI(relPath)
	key := s.objectKey(relPath)
	span.SetAttributes(semconv.AWSS3Bucket(s.bucket), semconv.AWSS3Key(key), semconv.FileSizeKey.Int64(n))

	// Refuse Put if this digest is already stored.
	_, err = s.api.HeadObject(ctx, &awss3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err == nil {
		span.SetAttributes(semconv.URLFull(uri))
		return uri, errors.Join(errors.ErrAlreadyExists, fmt.Errorf("blob already exists at %q", key))
	}
	if !isNotFound(err) {
		teltrace.AddSpanEvent(ctx, "blobs.s3bucket.head_object_failed",
			attribute.String("error.message", err.Error()),
			semconv.AWSS3Bucket(s.bucket),
			semconv.AWSS3Key(key),
		)
		return "", errors.ErrBlobReadFailed
	}

	// Upload with If-None-Match when the API supports it (create-only).
	f, err := os.Open(tmpPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return "", err
	}

	_, err = s.api.PutObject(ctx, &awss3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          f,
		ContentLength: aws.Int64(st.Size()),
		IfNoneMatch:   aws.String("*"),
	})
	if err != nil {
		_ = f.Close()
		// Racy providers: treat precondition failure as duplicate if the object is present.
		if isPreconditionFailed(err) {
			_, headErr := s.api.HeadObject(ctx, &awss3.HeadObjectInput{
				Bucket: aws.String(s.bucket),
				Key:    aws.String(key),
			})
			if headErr == nil {
				span.SetAttributes(semconv.URLFull(uri))
				return uri, errors.Join(errors.ErrAlreadyExists, fmt.Errorf("blob already exists at %q", key))
			}
			teltrace.AddSpanEvent(ctx, "blobs.s3bucket.head_object_after_precondition_failed",
				attribute.String("error.message", headErr.Error()),
				semconv.AWSS3Bucket(s.bucket),
				semconv.AWSS3Key(key),
			)
		}
		return "", err
	}

	span.SetAttributes(semconv.URLFull(uri))
	return uri, nil
}
