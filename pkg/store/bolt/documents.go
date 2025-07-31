package bolt

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// TODO: Support pagination for documents
func (s *Store) ListDocuments(ctx context.Context) (out []*models.Document, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListDocuments(ctx); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) CreateDocument(ctx context.Context, in *models.Document) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateDocument(ctx, in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) GetDocument(ctx context.Context, id ulid.ULID) (out *models.Document, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetDocument(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) UpdateDocument(ctx context.Context, in *models.Document) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateDocument(ctx, in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteDocument(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteDocument(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}
