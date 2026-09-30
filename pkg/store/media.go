package store

// Implements store and transaction operations for the Media model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const sqlCountMediaByChecksum = `SELECT COUNT(1) FROM media WHERE checksum = :checksum`

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListMedia(filter filter.ListFilter) (tidal.Cursor[*models.Media], error) {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.ListMedia(filter)
	}
	return crud.Media.List(tx.Tx, filter)
}

func (tx *Txn) CreateMedia(m *models.Media) (sql.Result, error) {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.CreateMedia(m)
	}
	return crud.Media.Create(tx.Tx, m)
}

func (tx *Txn) RetrieveMedia(id ulid.ULID) (*models.Media, error) {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.RetrieveMedia(id)
	}
	return crud.Media.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) RetrieveMediaByURI(uri string) (*models.Media, error) {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.RetrieveMediaByURI(uri)
	}
	return crud.Media.Retrieve(tx.Tx, sql.Named("uri", uri))
}

func (tx *Txn) CountMediaByChecksum(checksum []byte) (int64, error) {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.CountMediaByChecksum(checksum)
	}
	var count int64
	if err := tx.QueryRow(sqlCountMediaByChecksum, sql.Named("checksum", checksum)).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (tx *Txn) UpdateMedia(m *models.Media) error {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.UpdateMedia(m)
	}
	return crud.Media.Update(tx.Tx, m)
}

func (tx *Txn) DeleteMedia(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(MediaStore); ok {
		return b.DeleteMedia(id)
	}
	return crud.Media.Delete(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) SearchMedia(query string, filter filter.ListFilter) (tidal.Cursor[*models.Media], error) {
	if b, ok := tx.Tx.(MediaStoreBackend); ok {
		return b.SearchMedia(query, filter)
	}
	// NOTE: must be implemented by backend because text search is backend-specific.
	return nil, errors.ErrNotImplemented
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

func (s *Store) RetrieveMediaByURI(ctx context.Context, uri string) (m *models.Media, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		m, terr = tx.RetrieveMediaByURI(uri)
		return terr
	})
	return m, err
}

func (s *Store) CountMediaByChecksum(ctx context.Context, checksum []byte) (count int64, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		count, terr = tx.CountMediaByChecksum(checksum)
		return terr
	})
	return count, err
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

func (s *Store) SearchMedia(ctx context.Context, query string, filter filter.ListFilter) (out []*models.Media, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Media]
		if cursor, terr = tx.SearchMedia(query, filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}
