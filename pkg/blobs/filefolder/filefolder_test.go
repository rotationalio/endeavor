// Package filefolder_test covers the local-directory blob implementation:
// opening the store, wiring through [blobs.Open], digest string validation for
// this backend, and read-error normalization when the OS denies access. Shared
// digest behavior across backends also lives in package blobs_test.
package filefolder_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	stderrors "errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/blobs/filefolder"
	"go.rtnl.ai/endeavor/pkg/blobs/internal/contentpath"
	apperrors "go.rtnl.ai/endeavor/pkg/errors"
)

// --- tests ---

// TestOpenUsesGivenDirectoryAsRoot checks Open binds the store root to the
// given directory path (what [os.Root] reports as Name).
func TestOpenUsesGivenDirectoryAsRoot(t *testing.T) {
	// Store root must equal the directory we pass to Open (os.Root.Name).
	tempDir := t.TempDir()
	s, err := filefolder.Open(tempDir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	require.Equal(t, tempDir, s.Root.Name())
}

// --- tests: file root URI via [blobs.Open] ---

// TestBlobsOpenFileURLCanonicalForm checks [blobs.Open] with a file root URI
// built from [net/url.URL] (empty host, path only). That is the safe shape for
// absolute roots: ad hoc "file://" + path concatenation can interact badly
// with [go.rtnl.ai/x/dsn.Parse] for some slash counts, so this test locks in
// that the URL package’s String form round-trips through Open, Put, and Get
// for the filefolder backend.
func TestBlobsOpenFileURLCanonicalForm(t *testing.T) {
	root := t.TempDir()
	cfg := blobs.Config{
		URI: (&url.URL{Scheme: "file", Path: filepath.ToSlash(root)}).String(),
	}
	s, err := blobs.Open(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })

	ctx := context.Background()
	payload := []byte("canonical-file-uri")
	uri, err := s.Put(ctx, bytes.NewReader(payload))
	require.NoError(t, err)

	wantURI := expectedPutURIForRoot(root, payload)
	require.Equal(t, wantURI, uri)

	rc, err := s.Get(ctx, uri)
	require.NoError(t, err)
	got, err := io.ReadAll(rc)
	require.NoError(t, err)
	require.NoError(t, rc.Close())
	require.Equal(t, payload, got)
}

// TestInvalidDigestHexRejected asserts GetByHash and DeleteByHash share digest
// validation: reject strings that are not exactly 64 hex chars before any
// filesystem open or remove.
func TestInvalidDigestHexRejected(t *testing.T) {
	s, err := filefolder.Open(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	ctx := context.Background()

	// Non-hex and wrong length: reject before stat/open (no disk probe).
	_, err = s.GetByHash(ctx, "not-valid-hex")
	require.Error(t, err)
	require.ErrorIs(t, err, apperrors.ErrInvalidBlobSHA256Hex)
	err = s.DeleteByHash(ctx, "not-valid-hex")
	require.Error(t, err)
	require.ErrorIs(t, err, apperrors.ErrInvalidBlobSHA256Hex)

	// 63 hex chars: invalid length for SHA-256; same for both APIs.
	short := strings.Repeat("a", 63)
	_, err = s.GetByHash(ctx, short)
	require.Error(t, err)
	require.ErrorIs(t, err, apperrors.ErrInvalidBlobSHA256Hex)
	err = s.DeleteByHash(ctx, short)
	require.Error(t, err)
	require.ErrorIs(t, err, apperrors.ErrInvalidBlobSHA256Hex)
}

// TestGetReadFailedNormalizedErrors strips read permission on the stored file
// so Open fails for a reason other than "missing"; Get must return
// ErrBlobReadFailed without leaking path details in the returned error.
func TestGetReadFailedNormalizedErrors(t *testing.T) {
	// Root often bypasses permission bits; the scenario would not fail open as a
	// normal user would.
	if os.Getuid() == 0 {
		t.Skip("root can read mode-000 files on some systems")
	}

	s, err := filefolder.Open(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	ctx := context.Background()

	// Write a blob so we can break read access on the concrete file path.
	uri, err := s.Put(ctx, strings.NewReader("chmod-block"))
	require.NoError(t, err)

	// Strip file:// and store root from the URI to chmod the object file
	// directly (outside Store APIs).
	rel := strings.TrimPrefix(strings.TrimPrefix(uri, "file://"), s.Root.Name())
	rel = strings.TrimPrefix(rel, "/")
	full := filepath.Join(s.Root.Name(), filepath.FromSlash(rel))
	require.NoError(t, os.Chmod(full, 0))
	t.Cleanup(func() {
		// Restore mode so t.TempDir cleanup does not warn about permissions.
		_ = os.Chmod(full, 0644)
	})

	// Open exists but read fails: ErrBlobReadFailed, not PathError to callers.
	_, err = s.Get(ctx, uri)
	require.Error(t, err)
	require.ErrorIs(t, err, apperrors.ErrBlobReadFailed)
	requireNormalizedBlobReadFailed(t, err)
	// Returned message must not embed the host path (no information leak).
	require.NotContains(t, err.Error(), s.Root.Name())
}

// --- helpers ---

// expectedPutURIForRoot builds the file:// URI [filefolder.Store.Put] returns
// for payload under root ([contentpath.RelPathFromHex] layout).
func expectedPutURIForRoot(root string, payload []byte) string {
	sum := sha256.Sum256(payload)
	hex := fmt.Sprintf("%x", sum)
	rel, err := contentpath.RelPathFromHex(hex)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("file://%s/%s", root, rel)
}

// requireNormalizedBlobReadFailed checks read failures stay generic (no
// *fs.PathError leak).
func requireNormalizedBlobReadFailed(t *testing.T, err error) {
	t.Helper()
	var pe *fs.PathError
	require.False(t, stderrors.As(err, &pe), "API error must not be a *fs.PathError")
	require.Equal(t, apperrors.ErrBlobReadFailed.Error(), err.Error())
}
