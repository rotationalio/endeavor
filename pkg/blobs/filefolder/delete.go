package filefolder

import (
	"context"
	"io/fs"
	"os"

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
	span.SetAttributes(semconv.FilePath(path))

	// Missing file is fine. Other remove failures return a short error; details
	// stay on the trace.
	removeErr := s.Root.Remove(path)
	if removeErr == nil {
		return nil
	}
	if errors.Is(removeErr, fs.ErrNotExist) || os.IsNotExist(removeErr) {
		return nil
	}
	spanErr = removeErr
	err = errors.ErrBlobDeleteFailed
	return err
}

// DeleteHash removes the blob for a digest string, using the same storage path
// as Put. Invalid digest input returns [errors.ErrInvalidBlobSHA256Hex] like
// GetHash. Missing blobs are ignored (nil error), matching [Store.Delete] by
// URI. Other failures return [errors.ErrBlobDeleteFailed]; the underlying error
// is recorded on the span only.
func (s *Store) DeleteHash(ctx context.Context, sha256Hex string) (err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.filefolder.deleteHash")
	var spanErr error
	defer func() {
		se := spanErr
		if se == nil {
			se = err
		}
		spanEnd("blob deleted by digest", se)
	}()

	// Resolve the digest to the on-disk path (same steps as GetHash, without
	// opening).
	hexNorm, err := contentpath.NormalizeSHA256Hex(sha256Hex)
	if err != nil {
		return err
	}

	relPath, err := contentpath.RelPathFromHex(hexNorm)
	if err != nil {
		return err
	}
	span.SetAttributes(semconv.FilePath(relPath))

	// Missing file is fine (idempotent), same as [Store.Delete] by URI.
	removeErr := s.Root.Remove(relPath)
	if removeErr == nil {
		return nil
	}
	if errors.Is(removeErr, fs.ErrNotExist) || os.IsNotExist(removeErr) {
		return nil
	}
	spanErr = removeErr
	err = errors.ErrBlobDeleteFailed
	return err
}
