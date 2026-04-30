// Package mock provides a minimal blob store test double. Each method delegates
// to the matching On field; a nil hook panics. Use blobs.Open with a mock:// URI.
package mock

import (
	"context"
	"io"
)

// Scheme is the DSN provider for mock blob stores (e.g. mock://); blobs.Open
// returns *Store as blobs.Store when the URI uses it.
const Scheme = "mock"

// Store is a test double; each method delegates to the matching On field (nil
// panics).
type Store struct {
	OnClose        func() error
	OnPut          func(ctx context.Context, src io.Reader) (uri string, err error)
	OnGet          func(ctx context.Context, uri string) (io.ReadCloser, error)
	OnGetByHash    func(ctx context.Context, sha256Hex string) (io.ReadCloser, error)
	OnDelete       func(ctx context.Context, uri string) error
	OnDeleteByHash func(ctx context.Context, sha256Hex string) error
}

// New returns an empty [Store]; set On* hooks before use.
func New() *Store {
	return &Store{}
}

func (s *Store) Close() error {
	if s.OnClose == nil {
		panic("OnClose not implemented")
	}
	return s.OnClose()
}

func (s *Store) Put(ctx context.Context, src io.Reader) (string, error) {
	if s.OnPut == nil {
		panic("OnPut not implemented")
	}
	return s.OnPut(ctx, src)
}

func (s *Store) Get(ctx context.Context, uri string) (io.ReadCloser, error) {
	if s.OnGet == nil {
		panic("OnGet not implemented")
	}
	return s.OnGet(ctx, uri)
}

func (s *Store) GetByHash(ctx context.Context, sha256Hex string) (io.ReadCloser, error) {
	if s.OnGetByHash == nil {
		panic("OnGetByHash not implemented")
	}
	return s.OnGetByHash(ctx, sha256Hex)
}

func (s *Store) Delete(ctx context.Context, uri string) error {
	if s.OnDelete == nil {
		panic("OnDelete not implemented")
	}
	return s.OnDelete(ctx, uri)
}

func (s *Store) DeleteByHash(ctx context.Context, sha256Hex string) error {
	if s.OnDeleteByHash == nil {
		panic("OnDeleteByHash not implemented")
	}
	return s.OnDeleteByHash(ctx, sha256Hex)
}
