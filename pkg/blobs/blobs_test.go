// Package blobs_test exercises [blobs.Store] across registered backends:
// content addressing, streaming I/O, digest lookups, delete behavior, and
// normalized API errors (not backend-specific types or messages).
package blobs_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/blobs/s3bucket"
	"go.rtnl.ai/endeavor/pkg/blobs/s3bucket/testharness"
	apperrors "go.rtnl.ai/endeavor/pkg/errors"
)

// --- backends ---

var backends = []storeBackend{
	{name: "filefolder", open: openTestStoreFilefolder},
	{name: "s3bucket", open: openTestStoreS3Bucket},
}

// --- tests ---

// --- tests: lifecycle and content addressing ---

// TestPutGetDeleteBlob stores bytes, reads them back with Get(uri), deletes
// by that URI, then asserts Get returns a normalized ErrBlobNotFound.
func TestPutGetDeleteBlob(t *testing.T) {
	for _, be := range backends {
		t.Run(be.name, func(t *testing.T) {
			ctx := context.Background()
			s, assertPutURI := be.open(t)

			payload := []byte("test")
			uri, err := s.Put(ctx, bytes.NewReader(payload))
			require.NoError(t, err)
			assertPutURI(t, uri, payload)

			rc, err := s.Get(ctx, uri)
			require.NoError(t, err)
			data, err := io.ReadAll(rc)
			require.NoError(t, err)
			require.NoError(t, rc.Close())
			require.Equal(t, payload, data)

			require.NoError(t, s.Delete(ctx, uri))

			_, err = s.Get(ctx, uri)
			require.Error(t, err)
			requireNormalizedBlobNotFound(t, err)
		})
	}
}

// TestPutGetByHashDeleteByHash stores bytes, reads them via GetByHash(digest),
// removes the object with DeleteByHash, then proves both Get(uri) and GetByHash
// report normalized not-found.
func TestPutGetByHashDeleteByHash(t *testing.T) {
	for _, be := range backends {
		t.Run(be.name, func(t *testing.T) {
			ctx := context.Background()
			s, assertPutURI := be.open(t)

			payload := []byte("test")
			wantHex := sha256HexLower(payload)

			uri, err := s.Put(ctx, bytes.NewReader(payload))
			require.NoError(t, err)
			assertPutURI(t, uri, payload)

			hashRC, err := s.GetByHash(ctx, wantHex)
			require.NoError(t, err)
			hashData, err := io.ReadAll(hashRC)
			require.NoError(t, err)
			require.NoError(t, hashRC.Close())
			require.Equal(t, payload, hashData)

			require.NoError(t, s.DeleteByHash(ctx, wantHex))

			_, err = s.Get(ctx, uri)
			require.Error(t, err)
			requireNormalizedBlobNotFound(t, err)

			_, err = s.GetByHash(ctx, wantHex)
			require.Error(t, err)
			requireNormalizedBlobNotFound(t, err)
		})
	}
}

// TestAlreadyExists asserts a second Put of identical bytes hits
// ErrAlreadyExists and does not duplicate storage.
func TestAlreadyExists(t *testing.T) {
	for _, be := range backends {
		t.Run(be.name, func(t *testing.T) {
			ctx := context.Background()
			s, assertPutURI := be.open(t)

			payload := []byte("test")
			uri, err := s.Put(ctx, bytes.NewReader(payload))
			require.NoError(t, err)
			assertPutURI(t, uri, payload)

			_, err = s.Put(ctx, bytes.NewReader(payload))
			require.Error(t, err)
			require.ErrorIs(t, err, apperrors.ErrAlreadyExists)
		})
	}
}

// TestGetByHashCaseInsensitive stores with Put then reads the same bytes via
// GetByHash using uppercase A-F hex (API must accept case-insensitive digests).
func TestGetByHashCaseInsensitive(t *testing.T) {
	for _, be := range backends {
		t.Run(be.name, func(t *testing.T) {
			ctx := context.Background()
			s, assertPutURI := be.open(t)

			payload := []byte("hello")
			hexLower := sha256HexLower(payload)
			uri, err := s.Put(ctx, bytes.NewReader(payload))
			require.NoError(t, err)
			assertPutURI(t, uri, payload)

			hexUpper := strings.ToUpper(hexLower)
			rc, err := s.GetByHash(ctx, hexUpper)
			require.NoError(t, err)
			got, err := io.ReadAll(rc)
			require.NoError(t, err)
			require.NoError(t, rc.Close())
			require.Equal(t, payload, got)
		})
	}
}

// --- tests: digest validation ---

// TestInvalidDigestGetByHashDeleteByHashRejected asserts GetByHash and DeleteByHash
// reject invalid digest strings for every backend (shared contentpath rules).
func TestInvalidDigestGetByHashDeleteByHashRejected(t *testing.T) {
	for _, be := range backends {
		t.Run(be.name, func(t *testing.T) {
			ctx := context.Background()
			s, _ := be.open(t)

			_, err := s.GetByHash(ctx, "not-64-hex")
			require.Error(t, err)
			require.ErrorIs(t, err, apperrors.ErrInvalidBlobSHA256Hex)
			err = s.DeleteByHash(ctx, "not-64-hex")
			require.Error(t, err)
			require.ErrorIs(t, err, apperrors.ErrInvalidBlobSHA256Hex)

			short := strings.Repeat("a", 63)
			_, err = s.GetByHash(ctx, short)
			require.Error(t, err)
			require.ErrorIs(t, err, apperrors.ErrInvalidBlobSHA256Hex)
			err = s.DeleteByHash(ctx, short)
			require.Error(t, err)
			require.ErrorIs(t, err, apperrors.ErrInvalidBlobSHA256Hex)
		})
	}
}

// --- tests: not found ---

// TestUnknownDigestGetByHashNotFound covers an empty store: syntactically valid
// digests that were never Put must yield ErrBlobNotFound for GetByHash, with the
// same normalized API error as Get on a missing URI.
func TestUnknownDigestGetByHashNotFound(t *testing.T) {
	for _, be := range backends {
		t.Run(be.name, func(t *testing.T) {
			ctx := context.Background()
			s, _ := be.open(t)

			neverStored := strings.Repeat("0", 64)
			_, err := s.GetByHash(ctx, neverStored)
			require.Error(t, err)
			requireNormalizedBlobNotFound(t, err)
		})
	}
}

// TestUnknownDigestDeleteByHashSucceeds ensures DeleteByHash by digest is
// idempotent on an empty store like Delete by URI: removing a digest that was
// never stored does not error.
func TestUnknownDigestDeleteByHashSucceeds(t *testing.T) {
	for _, be := range backends {
		t.Run(be.name, func(t *testing.T) {
			ctx := context.Background()
			s, _ := be.open(t)

			neverStored := strings.Repeat("f", 64)
			require.NoError(t, s.DeleteByHash(ctx, neverStored))
		})
	}
}

// --- tests: Delete and DeleteByHash ---

// TestDeleteMissingBlobSucceeds ensures Delete by URI is idempotent: removing
// a missing blob does not error.
func TestDeleteMissingBlobSucceeds(t *testing.T) {
	for _, be := range backends {
		t.Run(be.name, func(t *testing.T) {
			ctx := context.Background()
			s, _ := be.open(t)

			uri, err := s.Put(ctx, strings.NewReader("once"))
			require.NoError(t, err)

			require.NoError(t, s.Delete(ctx, uri))
			require.NoError(t, s.Delete(ctx, uri))
		})
	}
}

// TestDeleteByHashMissingBlobSucceeds ensures DeleteByHash by digest is idempotent
// like Delete by URI: a second remove after the file is already gone does not
// error.
func TestDeleteByHashMissingBlobSucceeds(t *testing.T) {
	for _, be := range backends {
		t.Run(be.name, func(t *testing.T) {
			ctx := context.Background()
			s, _ := be.open(t)

			payload := []byte("twice")
			hex := sha256HexLower(payload)
			_, err := s.Put(ctx, bytes.NewReader(payload))
			require.NoError(t, err)

			require.NoError(t, s.DeleteByHash(ctx, hex))
			require.NoError(t, s.DeleteByHash(ctx, hex))
		})
	}
}

// --- helpers ---

// --- helpers: backends ---

// storeBackend names one [blobs.Store] implementation and opens an isolated
// store for a single subtest (fresh root, Close on cleanup).
type storeBackend struct {
	name string
	open func(t *testing.T) (store blobs.Store, assertPutURI func(t *testing.T, uri string, payload []byte))
}

// --- helpers: filefolder ---

// expectedURIAndHex builds the file:// URI and lowercase SHA-256 hex for a
// payload under root, using the filefolder xx/yy/<hex> layout.
func expectedURIAndHex(root string, payload []byte) (uri, hex string) {
	hex = sha256HexLower(payload)
	rel := hex[0:2] + "/" + hex[2:4] + "/" + hex
	uri = fmt.Sprintf("file://%s/%s", root, rel)
	return uri, hex
}

// openTestStoreFilefolder opens an isolated filefolder-backed store via
// [blobs.Open] and asserts Put URIs match that backend's canonical layout.
func openTestStoreFilefolder(t *testing.T) (blobs.Store, func(t *testing.T, uri string, payload []byte)) {
	t.Helper()
	root := t.TempDir()
	s, err := blobs.Open(blobs.Config{URI: "file://" + root})
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return s, func(t *testing.T, uri string, payload []byte) {
		t.Helper()
		want, _ := expectedURIAndHex(root, payload)
		require.Equal(t, want, uri)
	}
}

// --- helpers: s3bucket ---

var _ s3bucket.ObjectAPI = (*testharness.MemObjectAPI)(nil)

const testS3Bucket = "test-bucket"

// openTestStoreS3Bucket opens an in-memory S3 API backed [s3bucket.Store] (no network).
func openTestStoreS3Bucket(t *testing.T) (blobs.Store, func(t *testing.T, uri string, payload []byte)) {
	t.Helper()
	mem := testharness.NewMemObjectAPI()
	s := s3bucket.New(mem, testS3Bucket, "")
	t.Cleanup(func() { _ = s.Close() })
	return s, func(t *testing.T, uri string, payload []byte) {
		t.Helper()
		want, _ := expectedS3URIAndHex(testS3Bucket, payload)
		require.Equal(t, want, uri)
	}
}

// expectedS3URIAndHex builds the s3:// URI and lowercase SHA-256 hex for a payload
// (xx/yy/<hex> layout, no key prefix).
func expectedS3URIAndHex(bucket string, payload []byte) (uri, hex string) {
	hex = sha256HexLower(payload)
	rel := hex[0:2] + "/" + hex[2:4] + "/" + hex
	uri = fmt.Sprintf("s3://%s/%s", bucket, rel)
	return uri, hex
}

// --- helpers: digests and assertions ---

// sha256HexLower returns the lowercase hex encoding of SHA-256(payload).
func sha256HexLower(payload []byte) string {
	sum := sha256.Sum256(payload)
	return fmt.Sprintf("%x", sum)
}

// requireNormalizedBlobNotFound asserts the public Store contract for missing
// blobs: callers get [apperrors.ErrBlobNotFound] with a stable message, not
// backend-specific error types or wrapped OS details.
func requireNormalizedBlobNotFound(t *testing.T, err error) {
	t.Helper()
	require.ErrorIs(t, err, apperrors.ErrBlobNotFound)
	require.Equal(t, apperrors.ErrBlobNotFound.Error(), err.Error())
}
