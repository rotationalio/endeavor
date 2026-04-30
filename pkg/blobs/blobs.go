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

// Store saves and loads binary blobs (files) by opaque location strings
// called URIs. Implementations stream data so large files do not need to fit
// in memory at once. Callers that already have a byte slice can use
// [bytes.NewReader] or [strings.NewReader] with [Store.Put].
//
// The exact URI format depends on the backend (for example, filefolder uses
// file:// URLs). [Store.GetHash] opens the same on-disk object that
// [Store.Put] would create for that content digest, which is useful when
// [Store.Put] reports that the bytes are already stored.
type Store interface {
	io.Closer

	// Put streams src into storage keyed by content, returns its URI, or
	// [errors.ErrAlreadyExists] if identical bytes are already stored. A nil
	// reader returns [errors.ErrBlobPutNilReader].
	Put(ctx context.Context, src io.Reader) (uri string, err error)

	// Get opens the blob at uri; the caller must close the stream. A missing
	// blob returns [errors.ErrBlobNotFound]; other read problems return
	// [errors.ErrBlobReadFailed].
	Get(ctx context.Context, uri string) (io.ReadCloser, error)

	// GetHash opens the blob for a 64-character SHA-256 hex string (any letter
	// case), using the same path rule as [Store.Put]. Invalid hex returns
	// [errors.ErrInvalidBlobSHA256Hex]; a valid unknown digest yields
	// [errors.ErrBlobNotFound] like [Store.Get] on a missing uri.
	GetHash(ctx context.Context, sha256Hex string) (io.ReadCloser, error)

	// Delete removes the blob at uri. Missing blobs are ignored (nil error);
	// other failures return [errors.ErrBlobDeleteFailed] without wrapping OS
	// errors.
	Delete(ctx context.Context, uri string) (err error)

	// DeleteHash removes the blob for a 64-character SHA-256 hex string (any
	// letter case), using the same path rule as [Store.Put]. Invalid hex
	// returns [errors.ErrInvalidBlobSHA256Hex]. Missing blobs are ignored (nil
	// error), matching [Store.Delete] by URI. Other failures return
	// [errors.ErrBlobDeleteFailed].
	DeleteHash(ctx context.Context, sha256Hex string) (err error)
}

func Open(config Config) (_ Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(config.URI); err != nil {
		return nil, err
	}

	switch uri.Provider {
	case filefolder.Scheme:
		return filefolder.Open(uri.Host + "/" + uri.Path)
	case s3bucket.Scheme:
		return s3bucket.Open(context.Background(), uri)
	case blobmock.Scheme:
		return blobmock.New(), nil
	default:
		return nil, errors.Join(errors.ErrUnknownScheme, fmt.Errorf("unhandled blobstore provider %q", uri.Provider))
	}
}
