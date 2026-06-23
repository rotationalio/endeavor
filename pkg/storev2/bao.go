package store

// Implements store and transaction operations for the BAO model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var baos *tidal.CRUD[*models.BAO] = tidal.New[*models.BAO]("business_aligned_objectives")

//===========================================================================
// SQL Statements
//===========================================================================

// None defined yet.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListBAOs(filter filter.ListFilter) (tidal.Cursor[*models.BAO], error) {
	if b, ok := tx.Tx.(BAOStore); ok {
		return b.ListBAOs(filter)
	}
	return baos.List(tx.Tx, filter)
}

func (tx *Txn) CreateBAO(bao *models.BAO) (sql.Result, error) {
	if b, ok := tx.Tx.(BAOStore); ok {
		return b.CreateBAO(bao)
	}
	return baos.Create(tx.Tx, bao)
}

func (tx *Txn) RetrieveBAO(id ulid.ULID) (*models.BAO, error) {
	if b, ok := tx.Tx.(BAOStore); ok {
		return b.RetrieveBAO(id)
	}
	return baos.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateBAO(bao *models.BAO) error {
	if b, ok := tx.Tx.(BAOStore); ok {
		return b.UpdateBAO(bao)
	}
	return baos.Update(tx.Tx, bao)
}

func (tx *Txn) DeleteBAO(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(BAOStore); ok {
		return b.DeleteBAO(id)
	}
	return baos.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListBAOs method return a tidal.Page[*models.BAO] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of BAOs.
func (s *Store) ListBAOs(ctx context.Context, filter filter.ListFilter) (out []*models.BAO, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.BAO]
		if cursor, terr = tx.ListBAOs(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateBAO(ctx context.Context, bao *models.BAO) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateBAO(bao)
		return err
	})
}

func (s *Store) RetrieveBAO(ctx context.Context, id ulid.ULID) (bao *models.BAO, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		bao, terr = tx.RetrieveBAO(id)
		return terr
	})
	return bao, err
}

func (s *Store) UpdateBAO(ctx context.Context, bao *models.BAO) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateBAO(bao)
	})
}

func (s *Store) DeleteBAO(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteBAO(id)
		return err
	})
}
