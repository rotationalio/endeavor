package store

// Implements store and transaction operations for the Media model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var media *tidal.CRUD[*models.Media] = tidal.New[*models.Media]("media")

//===========================================================================
// SQL Statements
//===========================================================================

// None defined yet.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListMedia(filter filter.ListFilter) (tidal.Cursor[*models.Media], error) {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.ListMedia(filter)
	}
	return media.List(tx.Tx, filter)
}

func (tx *Txn) CreateMedia(m *models.Media) (sql.Result, error) {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.CreateMedia(m)
	}
	return media.Create(tx.Tx, m)
}

func (tx *Txn) RetrieveMedia(id ulid.ULID) (*models.Media, error) {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.RetrieveMedia(id)
	}
	return media.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateMedia(m *models.Media) error {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.UpdateMedia(m)
	}
	return media.Update(tx.Tx, m)
}

func (tx *Txn) DeleteMedia(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.DeleteMedia(id)
	}
	return media.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListMedia(ctx context.Context, filter filter.ListFilter) (out []*models.Media, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Media]
		if cursor, terr = tx.ListMedia(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateMedia(ctx context.Context, m *models.Media) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateMedia(m)
		return err
	})
}

func (s *Store) RetrieveMedia(ctx context.Context, id ulid.ULID) (m *models.Media, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		m, terr = tx.RetrieveMedia(id)
		return terr
	})
	return m, err
}

func (s *Store) UpdateMedia(ctx context.Context, m *models.Media) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateMedia(m)
	})
}

func (s *Store) DeleteMedia(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteMedia(id)
		return err
	})
}
