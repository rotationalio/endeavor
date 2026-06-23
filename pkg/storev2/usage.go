package store

// Implements store and transaction operations for the Usage model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var usages *tidal.CRUD[*models.Usage] = tidal.New[*models.Usage]("usage")

//===========================================================================
// SQL Statements
//===========================================================================

// None defined yet.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListUsages(filter filter.ListFilter) (tidal.Cursor[*models.Usage], error) {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.ListUsages(filter)
	}
	return usages.List(tx.Tx, filter)
}

func (tx *Txn) CreateUsage(usage *models.Usage) (sql.Result, error) {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.CreateUsage(usage)
	}
	return usages.Create(tx.Tx, usage)
}

// RetrieveUsage retrieves a usage row by its ULID.
func (tx *Txn) RetrieveUsage(id ulid.ULID) (*models.Usage, error) {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.RetrieveUsage(id)
	}
	return usages.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateUsage(usage *models.Usage) error {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.UpdateUsage(usage)
	}
	return usages.Update(tx.Tx, usage)
}

func (tx *Txn) DeleteUsage(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.DeleteUsage(id)
	}
	return usages.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListUsages method return a tidal.Page[*models.Usage] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of usages.
func (s *Store) ListUsages(ctx context.Context, filter filter.ListFilter) (out []*models.Usage, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Usage]
		if cursor, terr = tx.ListUsages(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateUsage(ctx context.Context, usage *models.Usage) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateUsage(usage)
		return err
	})
}

// RetrieveUsage retrieves a usage row by its ULID.
func (s *Store) RetrieveUsage(ctx context.Context, id ulid.ULID) (usage *models.Usage, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		usage, terr = tx.RetrieveUsage(id)
		return terr
	})
	return usage, err
}

func (s *Store) UpdateUsage(ctx context.Context, usage *models.Usage) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateUsage(usage)
	})
}

func (s *Store) DeleteUsage(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteUsage(id)
		return err
	})
}
