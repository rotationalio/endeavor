package mock

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Transaction struct {
	s *Store
}

func (t *Transaction) Commit() error {
	return nil
}

func (t *Transaction) Rollback() error {
	return nil
}

func (t *Transaction) Close() error {
	return nil
}

func (t *Transaction) CreateDocument(ctx context.Context, doc *models.Document) error {
	return t.s.CreateDocument(ctx, doc)
}

func (t *Transaction) GetDocument(ctx context.Context, id ulid.ULID) (*models.Document, error) {
	return t.s.GetDocument(ctx, id)
}

func (t *Transaction) ListDocuments(ctx context.Context) ([]*models.Document, error) {
	return t.s.ListDocuments(ctx)
}

func (t *Transaction) UpdateDocument(ctx context.Context, doc *models.Document) error {
	return t.s.UpdateDocument(ctx, doc)
}

func (t *Transaction) DeleteDocument(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteDocument(ctx, id)
}
