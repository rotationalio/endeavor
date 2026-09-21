package filefolder

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"

	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.rtnl.ai/endeavor/pkg/blobs/internal/contentpath"
	"go.rtnl.ai/endeavor/pkg/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// Delete removes the file for uri. Removing an already-deleted blob succeeds
// (no error). Other failures return [errors.ErrBlobDeleteFailed] without
// wrapping the filesystem error; the underlying error is recorded on the span
// only.
func (s *Store) Delete(ctx context.Context, uri string) (err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.filefolder.delete")
	var spanErr error
	defer func() {
		se := spanErr
		if se == nil {
			se = err
		}
		spanEnd("blob deleted", se)
	}()

	var path string
	if path, err = s.filePath(uri); err != nil {
		return err
	}
	span.SetAttributes(semconv.FilePath(filepath.Join(s.Root.Name(), path)))

	// Delete the blob from the filesystem.
	sr, err := s.removeBlob(path)
	if sr != nil {
		spanErr = sr
		teltrace.AddSpanEvent(ctx, "blobs.filefolder.delete_failed",
			attribute.String("error.message", sr.Error()),
		)
	}
	return err
}

// DeleteByHash removes the blob identified by a 64-character SHA-256 hex
// digest, using the same storage path as Put. An invalid hex string returns
// [errors.ErrInvalidBlobSHA256Hex]. Missing blobs are ignored (nil error),
// matching [Store.Delete] by URI. Other failures return
// [errors.ErrBlobDeleteFailed]; the underlying error is recorded on the span
// only.
func (s *Store) DeleteByHash(ctx context.Context, sha256Hex string) (err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.filefolder.deleteByHash")
	var spanErr error
	defer func() {
		se := spanErr
		if se == nil {
			se = err
		}
		spanEnd("blob deleted by digest", se)
	}()

	// Resolve the digest to the on-disk path (same steps as GetByHash, without
	// opening).
	hexNorm, err := contentpath.NormalizeSHA256Hex(sha256Hex)
	if err != nil {
		return err
	}

	relPath, err := contentpath.RelPathFromHex(hexNorm)
	if err != nil {
		return err
	}
	span.SetAttributes(semconv.FilePath(filepath.Join(s.Root.Name(), relPath)))

	// Delete the blob from the filesystem.
	sr, err := s.removeBlob(relPath)
	if sr != nil {
		spanErr = sr
		teltrace.AddSpanEvent(ctx, "blobs.filefolder.delete_failed",
			attribute.String("error.message", sr.Error()),
		)
	}
	return err
}

// removeBlob deletes path under [Store.Root]. Missing paths succeed (nil, nil).
// On other failures, spanRecord is the underlying error (for tracing) and err is
// [errors.ErrBlobDeleteFailed].
func (s *Store) removeBlob(path string) (spanRecord error, err error) {
	removeErr := s.Root.Remove(path)
	if removeErr == nil {
		return nil, nil
	}
	if errors.Is(removeErr, fs.ErrNotExist) || os.IsNotExist(removeErr) {
		return nil, nil
	}
	return removeErr, errors.ErrBlobDeleteFailed
}
