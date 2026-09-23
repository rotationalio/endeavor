package s3bucket

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

const Scheme = "s3"

// tracer instruments blob store operations for this package.
var tracer = otel.Tracer("go.rtnl.ai/endeavor/blobs/s3bucket")

// Store keeps blobs as objects in an S3-compatible bucket. Object keys use the
// same content-addressed layout as filefolder (xx/yy/<hex>), with an optional
// prefix in front of that path.
type Store struct {
	api    ObjectAPI
	bucket string
	prefix string
}

// New constructs a store that uses the given API client (typically *s3.Client)
// and stores blobs in the given bucket (e.g. "my-bucket") and prefix (e.g.
// "prod/blobs").
func New(api ObjectAPI, bucket, prefix string) *Store {
	return &Store{
		api:    api,
		bucket: bucket,
		prefix: trimSlashes(prefix),
	}
}

// Close releases resources for this store (no-op for HTTP-based clients).
func (s *Store) Close() error {
	return nil
}

// --- helpers ---

// objectKey returns the full S3 object key for a content-addressed path relative
// to the store's prefix (trimmed of leading/trailing slashes).
func (s *Store) objectKey(rel string) string {
	rel = trimSlashes(rel)
	if s.prefix == "" {
		return rel
	}
	if rel == "" {
		return s.prefix
	}
	return s.prefix + "/" + rel
}

// trimSlashes removes leading/trailing slashes from a string.
func trimSlashes(s string) string {
	for len(s) > 0 && s[0] == '/' {
		s = s[1:]
	}
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}

func addFailureEvent(ctx context.Context, operation string, err error, attrs ...attribute.KeyValue) {
	if err == nil {
		return
	}
	attrs = append(attrs, attribute.String("error.message", err.Error()))
	teltrace.AddSpanEvent(ctx, "blobs.s3bucket."+operation+"_failed", attrs...)
}
