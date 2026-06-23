package store

// Implements store and transaction operations for the Category model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var categories *tidal.CRUD[*models.Category] = tidal.New[*models.Category]("categories")

//===========================================================================
// SQL Statements
//===========================================================================

// None defined yet.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListCategories(filter filter.ListFilter) (tidal.Cursor[*models.Category], error) {
	if b, ok := tx.Tx.(CategoryStore); ok {
		return b.ListCategories(filter)
	}
	return categories.List(tx.Tx, filter)
}

func (tx *Txn) CreateCategory(category *models.Category) (sql.Result, error) {
	if b, ok := tx.Tx.(CategoryStore); ok {
		return b.CreateCategory(category)
	}
	return categories.Create(tx.Tx, category)
}

func (tx *Txn) RetrieveCategory(id ulid.ULID) (*models.Category, error) {
	if b, ok := tx.Tx.(CategoryStore); ok {
		return b.RetrieveCategory(id)
	}
	return categories.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateCategory(category *models.Category) error {
	if b, ok := tx.Tx.(CategoryStore); ok {
		return b.UpdateCategory(category)
	}
	return categories.Update(tx.Tx, category)
}

func (tx *Txn) DeleteCategory(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(CategoryStore); ok {
		return b.DeleteCategory(id)
	}
	return categories.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListCategories method return a tidal.Page[*models.Category] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of categories.
func (s *Store) ListCategories(ctx context.Context, filter filter.ListFilter) (out []*models.Category, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Category]
		if cursor, terr = tx.ListCategories(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateCategory(ctx context.Context, category *models.Category) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateCategory(category)
		return err
	})
}

func (s *Store) RetrieveCategory(ctx context.Context, id ulid.ULID) (category *models.Category, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		category, terr = tx.RetrieveCategory(id)
		return terr
	})
	return category, err
}

func (s *Store) UpdateCategory(ctx context.Context, category *models.Category) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateCategory(category)
	})
}

func (s *Store) DeleteCategory(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteCategory(id)
		return err
	})
}
