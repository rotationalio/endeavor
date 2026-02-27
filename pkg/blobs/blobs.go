package blobs

import (
	"context"
	"fmt"
	"io"

	"go.rtnl.ai/endeavor/pkg/blobs/filefolder"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/dsn"
)

type Store interface {
	io.Closer

	Put(context.Context, []byte) (ulid.ULID, error)
	Get(context.Context, ulid.ULID) ([]byte, error)
	Delete(context.Context, ulid.ULID) error
}

// Possible schemes for [Config.URI]
const (
	// Store the blobs in a local filesystem folder (ed: "file:///path/to/folder")
	FileFolderScheme = "file"
)

func Open(config Config) (_ Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(config.URI); err != nil {
		return nil, err
	}

	switch uri.Provider {
	case FileFolderScheme:
		return filefolder.Open(uri.Host + "/" + uri.Path)
	default:
		return nil, errors.Join(errors.ErrUnknownScheme, fmt.Errorf("unhandled blobstore provider %q", uri.Provider))
	}
}
