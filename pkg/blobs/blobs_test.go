package blobs_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/blobs/filefolder"
	"go.rtnl.ai/endeavor/pkg/errors"
)

func TestOpenFileFolderBlobStore(t *testing.T) {
	tempDir := t.TempDir()
	cfg := blobs.Config{URI: "file://" + tempDir}
	blobstore, err := blobs.Open(cfg)
	require.NoError(t, err)
	fs, ok := blobstore.(*filefolder.Store)
	require.True(t, ok, "expected *filesystem.Store")
	require.Equal(t, tempDir, fs.Root.Name())
}

func TestPutGetDeleteBlob(t *testing.T) {
	tempDir := t.TempDir()
	cfg := blobs.Config{URI: "file://" + tempDir}
	blobstore, err := blobs.Open(cfg)
	require.NoError(t, err)

	uri, err := blobstore.Put(context.Background(), []byte("test"))
	require.NoError(t, err)
	require.Equal(t, "file://"+tempDir+"/2026/02/"+fmt.Sprintf("%x", sha256.Sum256([]byte("test"))), uri)

	data, err := blobstore.Get(context.Background(), uri)
	require.NoError(t, err)
	require.Equal(t, []byte("test"), data)

	err = blobstore.Delete(context.Background(), uri)
	require.NoError(t, err)

	_, err = blobstore.Get(context.Background(), uri)
	require.Error(t, err)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestAlreadyExists(t *testing.T) {
	tempDir := t.TempDir()
	cfg := blobs.Config{URI: "file://" + tempDir}
	blobstore, err := blobs.Open(cfg)
	require.NoError(t, err)

	uri, err := blobstore.Put(context.Background(), []byte("test"))
	require.NoError(t, err)
	require.Equal(t, "file://"+tempDir+"/2026/02/"+fmt.Sprintf("%x", sha256.Sum256([]byte("test"))), uri)

	_, err = blobstore.Put(context.Background(), []byte("test"))
	require.Error(t, err)
	require.ErrorIs(t, err, errors.ErrAlreadyExists)
}
