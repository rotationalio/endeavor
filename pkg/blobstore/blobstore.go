package blobstore

import (
	"context"
	"fmt"
	"io"

	"go.rtnl.ai/endeavor/pkg/blobstore/folder"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/dsn"
)

type BlobStore interface {
	io.Closer

	Put(context.Context, []byte) (ulid.ULID, error)
	Get(context.Context, ulid.ULID) ([]byte, error)
	Delete(context.Context, ulid.ULID) error
}

// Possible schemes for [BlobStoreConfig.URI]
const (
	// Store the blobs in a folder in the local filesystem.
	FolderScheme = "folder"
)

func Open(config BlobStoreConfig) (_ BlobStore, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(config.URI); err != nil {
		return nil, err
	}

	switch uri.Provider {
	case FolderScheme:
		return folder.Open(uri.Host + "/" + uri.Path)
	default:
		return nil, errors.Join(errors.ErrUnknownScheme, fmt.Errorf("unhandled blobstore provider %q", uri.Provider))
	}
}
