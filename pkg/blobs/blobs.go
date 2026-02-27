package blobs

import (
	"context"
	"fmt"
	"io"

	"go.rtnl.ai/endeavor/pkg/blobs/filefolder"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/dsn"
)

type Store interface {
	io.Closer

	Put(ctx context.Context, data []byte) (uri string, err error)
	Get(ctx context.Context, uri string) (data []byte, err error)
	Delete(ctx context.Context, uri string) (err error)
}

func Open(config Config) (_ Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(config.URI); err != nil {
		return nil, err
	}

	switch uri.Provider {
	case filefolder.Scheme:
		return filefolder.Open(uri.Host + "/" + uri.Path)
	default:
		return nil, errors.Join(errors.ErrUnknownScheme, fmt.Errorf("unhandled blobstore provider %q", uri.Provider))
	}
}
