package txn

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Txn is an interface that allows multiple operations to be performed inside of a single
// transaction.
type Txn interface {
	DocumentTxn
	Commit() error
	Rollback() error
}

// DocumentTxn allows for multiple document operations to be performed inside of a
// single transaction.
type DocumentTxn interface {
	CreateDocument(ctx context.Context, doc *models.Document) error
	GetDocument(ctx context.Context, id ulid.ULID) (*models.Document, error)
	ListDocuments(ctx context.Context) ([]*models.Document, error)
	UpdateDocument(ctx context.Context, doc *models.Document) error
	DeleteDocument(ctx context.Context, id ulid.ULID) error
}
