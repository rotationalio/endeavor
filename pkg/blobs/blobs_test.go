package blobs_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/blobs/filefolder"
)

func TestOpenFolderBlobStore(t *testing.T) {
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
	require.NotZero(t, uri)

	data, err := blobstore.Get(context.Background(), uri)
	require.NoError(t, err)
	require.Equal(t, []byte("test"), data)

	err = blobstore.Delete(context.Background(), uri)
	require.NoError(t, err)

	_, err = blobstore.Get(context.Background(), uri)
	require.Error(t, err)
	require.ErrorIs(t, err, os.ErrNotExist)
}
