package blobstore

import (
	"fmt"

	"go.rtnl.ai/endeavor/pkg/blobstore/folder"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/dsn"
)

type BlobStore interface {
	//FIXME: TODO:
}

// Possible schemes for [BlobStoreConfig.URI]
const (
	// Store the blobs in a folder in the local filesystem.
	FolderScheme = "folder"
)

func Open(config *BlobStoreConfig) (_ BlobStore, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(config.URI); err != nil {
		return nil, err
	}

	switch uri.Provider {
	case FolderScheme:
		// NOTE: Using a DSN for folders is kinda hacky, but it's useful for S3
		// and other blob stores we may implement in the future.
		return folder.Open(uri.Host + "/" + uri.Path)
	default:
		return nil, errors.Join(errors.ErrUnknownScheme, fmt.Errorf("unhandled database provider %q", uri.Provider))
	}
}
