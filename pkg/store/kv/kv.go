package kv

import (
	"context"
	"fmt"
	"io"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/kv/bolt"
	"github.com/rotationalio/endeavor/pkg/store/kv/mock"
	"github.com/rotationalio/endeavor/pkg/store/kv/txn"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Open a key-value store with the specified URI.
func Open(databaseURL string) (s Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(databaseURL); err != nil {
		return nil, err
	}

	switch uri.Scheme {
	case dsn.Bolt:
		return bolt.Open(uri)
	case dsn.Mock:
		return mock.Open(uri)
	default:
		return nil, fmt.Errorf("unhandled database scheme %q", uri.Scheme)
	}
}

// Store is an interface to support key-value storage operations. The BeginTx method
// allows access to transaction methods.
type Store interface {
	io.Closer
	DocumentStore
	Begin(writeable bool) (txn.Txn, error)
}

// DocumentStore is an interface for storing and retrieving documents.
type DocumentStore interface {
	// Create a new document in the store.
	CreateDocument(ctx context.Context, doc *models.Document) error

	// Get a document by its ID.
	GetDocument(ctx context.Context, id ulid.ULID) (*models.Document, error)

	// ListDocuments retrieves all documents in the store.
	ListDocuments(ctx context.Context) ([]*models.Document, error)

	// Update an existing document in the store.
	UpdateDocument(ctx context.Context, doc *models.Document) error

	// Delete a document by its ID.
	DeleteDocument(ctx context.Context, id ulid.ULID) error
}

var (
	_ txn.Txn = &bolt.Transaction{}
)
