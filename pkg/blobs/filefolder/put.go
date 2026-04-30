package filefolder

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"

	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.rtnl.ai/endeavor/pkg/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

// pendingUploadPath picks a random file name under pending/ for an in-progress
// upload.
func pendingUploadPath() (string, error) {
	var rnd [16]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("pending/%x", rnd[:]), nil
}

// Put reads src to the end, hashes the bytes, and stores one file under a path
// derived only from that hash (see relPathFromHex). It returns a file:// URI
// that [Store.Get] accepts. If a file for that hash is already present, Put
// returns [errors.ErrAlreadyExists] and leaves the existing file unchanged.
func (s *Store) Put(ctx context.Context, src io.Reader) (uri string, err error) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "blobs.filefolder.put")
	defer func() { spanEnd("blob written", err) }()

	if src == nil {
		return "", errors.ErrBlobPutNilReader
	}

	// Staging area for the temp file we fill before moving it to the final
	// hash-based path.
	if err = s.Root.MkdirAll("pending", defaultDirMode); err != nil && !os.IsExist(err) {
		return "", err
	}

	tmpRel, err := pendingUploadPath()
	if err != nil {
		return "", err
	}

	tmpFile, err := s.Root.OpenFile(tmpRel, os.O_CREATE|os.O_EXCL|os.O_WRONLY, defaultFileMode)
	if err != nil {
		return "", err
	}
	removePending := true
	defer func() {
		// Ensure the temp file is closed.
		if cerr := tmpFile.Close(); cerr != nil {
			// Ignore errors about already-closed files.
			if !errors.Is(cerr, fs.ErrClosed) {
				err = errors.Join(err, cerr)
				rlog.ErrorAttrs(ctx, "error closing pending file", slog.String("path", tmpRel), slog.Any("error", cerr))
			}
		}

		// Remove the temp file if it wasn't moved to the final path.
		if removePending {
			rerr := s.Root.Remove(tmpRel)
			if rerr != nil {
				err = errors.Join(err, rerr)
				rlog.ErrorAttrs(ctx, "error removing pending file", slog.String("path", tmpRel), slog.Any("error", rerr))
				return
			}
			rlog.DebugContext(ctx, "removed pending file")
		}
	}()

	// Stream input into the temp file and hash it in one pass.
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmpFile, h), src)
	if err != nil {
		return "", err
	}
	if err = tmpFile.Close(); err != nil {
		return "", err
	}

	// Final folder and file name come only from the computed hash.
	hexDigest := fmt.Sprintf("%x", h.Sum(nil))
	relPath, err := relPathFromHex(hexDigest)
	if err != nil {
		return "", err
	}

	shardDir := relPath[0:5] // "xx/yy" prefix
	if err = s.Root.MkdirAll(shardDir, defaultDirMode); err != nil {
		return "", err
	}

	// Same bytes as an existing file: refuse a second copy.
	if _, statErr := s.Root.Stat(relPath); statErr == nil {
		return "", errors.Join(errors.ErrAlreadyExists, fmt.Errorf("blob already exists at %q", relPath))
	} else if !os.IsNotExist(statErr) {
		return "", statErr
	}

	// Atomic move from staging to the content-addressed path.
	if err = s.Root.Rename(tmpRel, relPath); err != nil {
		return "", err
	}
	removePending = false

	// Record path, size, and URI on the span for trace inspection.
	span.SetAttributes(semconv.FilePath(relPath), teltrace.EndeavorInt64("blob.size_bytes", n))
	uri = fmt.Sprintf("file://%s/%s", s.Root.Name(), relPath)
	span.SetAttributes(semconv.URLFull(uri))

	return uri, nil
}
