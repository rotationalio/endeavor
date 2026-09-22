package blobs

import (
	"context"
	"fmt"
	"io"

	"go.rtnl.ai/endeavor/pkg/blobs/filefolder"
	blobmock "go.rtnl.ai/endeavor/pkg/blobs/mock"
	"go.rtnl.ai/endeavor/pkg/blobs/s3bucket"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/dsn"
)

// Hasher looks up and removes blobs by raw content digest rather than by the
// opaque URI returned from [Store.Put].
type Hasher interface {
	// GetByHash opens the blob identified by a 64-character SHA-256 hex digest;
	// the caller must close the stream. An invalid hex string returns
	// [errors.ErrInvalidBlobSHA256Hex]; an unknown digest returns
	// [errors.ErrBlobNotFound]; other read problems return
	// [errors.ErrBlobReadFailed].
	GetByHash(ctx context.Context, sha256Hex string) (io.ReadCloser, error)

	// DeleteByHash removes the blob identified by a 64-character SHA-256 hex
	// digest. Missing blobs are ignored (nil error). An invalid hex string
	// returns [errors.ErrInvalidBlobSHA256Hex]; other failures return
	// [errors.ErrBlobDeleteFailed].
	DeleteByHash(ctx context.Context, sha256Hex string) (err error)
}

// Store saves and loads binary blobs (files) by opaque URIs using [io] streaming
// interfaces. The exact URI format depends on the backend (for example, [filefolder]
// uses "file://" URIs). [Hasher.GetByHash] opens the same object that [Store.Put]
// would create for that content digest, which is useful alongside [Store.Put]
// when the same bytes are stored again.
type Store interface {
	io.Closer
	Hasher

	// Put streams src into storage keyed by content and returns its canonical URI.
	// If identical bytes are already stored, Put still returns that URI together
	// with [errors.ErrAlreadyExists] (callers may ignore the error when they only
	// need the URI). A nil reader returns [errors.ErrBlobPutNilReader].
	Put(ctx context.Context, src io.Reader) (uri string, err error)

	// Get opens the blob at uri; the caller must close the stream. A missing
	// blob returns [errors.ErrBlobNotFound]; other read problems return
	// [errors.ErrBlobReadFailed].
	Get(ctx context.Context, uri string) (io.ReadCloser, error)

	// Delete removes the blob at uri. Missing blobs are ignored (nil error);
	// other failures return [errors.ErrBlobDeleteFailed] without wrapping OS
	// errors.
	Delete(ctx context.Context, uri string) (err error)
}

func Open(config Config) (_ Store, err error) {
	if err = (&config).Validate(); err != nil {
		return nil, err
	}

	var uri *dsn.DSN
	if uri, err = dsn.Parse(config.URI); err != nil {
		return nil, err
	}

	switch uri.Provider {
	case filefolder.Scheme:
		return filefolder.Open(uri.Host + "/" + uri.Path)
	case s3bucket.Scheme:
		return s3bucket.Open(context.Background(), uri, config.Compatability)
	case blobmock.Scheme:
		return blobmock.New(), nil
	default:
		return nil, errors.Join(errors.ErrUnknownScheme, fmt.Errorf("unhandled blobstore provider %q", uri.Provider))
	}
}
