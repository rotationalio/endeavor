package blobstore_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobstore"
	"go.rtnl.ai/endeavor/pkg/blobstore/folder"
)

func TestOpenFolderURIsWithDSN(t *testing.T) {
	t.Run("absolute path", func(t *testing.T) {
		cfg := &blobstore.BlobStoreConfig{URI: "folder:///tmp/blobstore"}
		store, err := blobstore.Open(cfg)
		require.NoError(t, err)
		fs, ok := store.(*folder.FolderBlobStore)
		require.True(t, ok, "expected *folder.FolderBlobStore")
		require.Equal(t, "/tmp/blobstore", fs.Path)
	})

	t.Run("relative path", func(t *testing.T) {
		cfg := &blobstore.BlobStoreConfig{URI: "folder://./blobstore"}
		store, err := blobstore.Open(cfg)
		require.NoError(t, err)
		fs, ok := store.(*folder.FolderBlobStore)
		require.True(t, ok, "expected *folder.FolderBlobStore")
		require.Equal(t, "./blobstore", fs.Path)
	})
}
