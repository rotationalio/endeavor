package filefolder

import (
	"context"
	"io"
	"io/fs"
	"os"

	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.rtnl.ai/endeavor/pkg/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// Get opens the file for uri and returns a stream. The caller must close the
// stream. Missing blobs return [errors.ErrBlobNotFound] (no filesystem error
// chain). Other open failures return [errors.ErrBlobReadFailed]; the
// underlying error is recorded on the span only.
func (s *Store) Get(ctx context.Context, uri string) (rc io.ReadCloser, err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.filefolder.get")
	var spanErr error
	defer func() {
		se := spanErr
		if se == nil {
			se = err
		}
		spanEnd("blob read", se)
	}()

	// Turn the caller's URI into a path under this store's root.
	var path string
	if path, err = s.filePath(uri); err != nil {
		return nil, err
	}
	span.SetAttributes(semconv.FilePath(path))

	// Return a short error to callers; the real open failure is still recorded
	// for tracing.
	var f *os.File
	var openErr error
	if f, openErr = s.Root.Open(path); openErr != nil {
		if errors.Is(openErr, fs.ErrNotExist) || os.IsNotExist(openErr) {
			spanErr = openErr
			return nil, errors.ErrBlobNotFound
		}
		spanErr = openErr
		return nil, errors.ErrBlobReadFailed
	}
	return f, nil
}

// GetByHash opens the blob identified by a 64-character SHA-256 hex digest;
// the caller must close the stream. The path is computed from the hash alone
// using the same rule as Put — no directory scan is performed. An invalid hex
// string returns [errors.ErrInvalidBlobSHA256Hex]; an unknown digest returns
// [errors.ErrBlobNotFound]; other read problems return [errors.ErrBlobReadFailed];
// the underlying error is recorded on the span only.
func (s *Store) GetByHash(ctx context.Context, sha256Hex string) (rc io.ReadCloser, err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.filefolder.getByHash")
	var spanErr error
	defer func() {
		se := spanErr
		if se == nil {
			se = err
		}
		spanEnd("blob read by digest", se)
	}()

	// Accept common hex input shapes, then build the same path Put would use.
	hexNorm, err := normalizeSHA256Hex(sha256Hex)
	if err != nil {
		return nil, err
	}

	relPath, err := relPathFromHex(hexNorm)
	if err != nil {
		return nil, err
	}
	span.SetAttributes(semconv.FilePath(relPath))

	// Open the blob file (same outcomes as Get).
	var f *os.File
	var openErr error
	if f, openErr = s.Root.Open(relPath); openErr != nil {
		if errors.Is(openErr, fs.ErrNotExist) || os.IsNotExist(openErr) {
			spanErr = openErr
			return nil, errors.ErrBlobNotFound
		}
		spanErr = openErr
		return nil, errors.ErrBlobReadFailed
	}
	return f, nil
}
