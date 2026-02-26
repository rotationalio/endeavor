package blobstore_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobstore"
	"go.rtnl.ai/endeavor/pkg/blobstore/folder"
	"go.rtnl.ai/ulid"
)

func TestOpenFolderBlobStore(t *testing.T) {
	tempDir := t.TempDir()
	cfg := blobstore.BlobStoreConfig{URI: "folder://" + tempDir}
	blobstore, err := blobstore.Open(cfg)
	require.NoError(t, err)
	fs, ok := blobstore.(*folder.FolderBlobStore)
	require.True(t, ok, "expected *folder.FolderBlobStore")
	require.Equal(t, tempDir, fs.Root.Name())
}

func TestPutGetDeleteBlob(t *testing.T) {
	tempDir := t.TempDir()
	cfg := blobstore.BlobStoreConfig{URI: "folder://" + tempDir}
	blobstore, err := blobstore.Open(cfg)
	require.NoError(t, err)

	id, err := blobstore.Put(context.Background(), []byte("test"))
	require.NoError(t, err)
	require.NotEqual(t, ulid.Zero, id)

	data, err := blobstore.Get(context.Background(), id)
	require.NoError(t, err)
	require.Equal(t, []byte("test"), data)

	err = blobstore.Delete(context.Background(), id)
	require.NoError(t, err)

	_, err = blobstore.Get(context.Background(), id)
	require.Error(t, err)
	require.ErrorIs(t, err, os.ErrNotExist)
}
