package store

// Implements store and transaction operations for the Review model.

import (
	"context"
	"database/sql"
	"go.rtnl.ai/endeavor/pkg/storev2/crud"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListReviews(filter filter.ListFilter) (tidal.Cursor[*models.Review], error) {
	if b, ok := tx.Tx.(ReviewStore); ok {
		return b.ListReviews(filter)
	}
	return crud.Reviews.List(tx.Tx, filter)
}

func (tx *Txn) CreateReview(review *models.Review) (sql.Result, error) {
	if b, ok := tx.Tx.(ReviewStore); ok {
		return b.CreateReview(review)
	}
	return crud.Reviews.Create(tx.Tx, review)
}

func (tx *Txn) RetrieveReview(id ulid.ULID) (*models.Review, error) {
	if b, ok := tx.Tx.(ReviewStore); ok {
		return b.RetrieveReview(id)
	}
	return crud.Reviews.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateReview(review *models.Review) error {
	if b, ok := tx.Tx.(ReviewStore); ok {
		return b.UpdateReview(review)
	}
	return crud.Reviews.Update(tx.Tx, review)
}

func (tx *Txn) DeleteReview(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ReviewStore); ok {
		return b.DeleteReview(id)
	}
	return crud.Reviews.Delete(tx.Tx, sql.Named("id", id))
}

// TODO: implement LookupReview(experimentID, userID) for v1 parity if needed

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListReviews(ctx context.Context, filter filter.ListFilter) (out []*models.Review, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Review]
		if cursor, terr = tx.ListReviews(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateReview(ctx context.Context, review *models.Review) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateReview(review)
		return err
	})
}

func (s *Store) RetrieveReview(ctx context.Context, id ulid.ULID) (review *models.Review, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		review, terr = tx.RetrieveReview(id)
		return terr
	})
	return review, err
}

func (s *Store) UpdateReview(ctx context.Context, review *models.Review) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateReview(review)
	})
}

func (s *Store) DeleteReview(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteReview(id)
		return err
	})
}
