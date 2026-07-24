package store

// Implements store and transaction operations for the Usage model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/resource"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListUsages(filter filter.ListFilter) (tidal.Cursor[*models.Usage], error) {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.ListUsages(filter)
	}
	return crud.Usage.List(tx.Tx, filter)
}

func (tx *Txn) CreateUsage(usage *models.Usage) (sql.Result, error) {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.CreateUsage(usage)
	}
	return crud.Usage.Create(tx.Tx, usage)
}

func (tx *Txn) UpsertUsage(usage *models.Usage) (_ sql.Result, err error) {
	if _, err = tx.RetrieveUsage(usage.ID); err != nil {
		if errors.Is(err, tidal.ErrNotFound) {
			usage.Created = fields.TimeNow()
			usage.Modified = usage.Created
			return tx.Exec(crud.Usage.Queries.Create, usage.Params(tidal.Create)...)
		}
		return nil, err
	}
	return nil, tx.UpdateUsage(usage)
}

// RetrieveUsage retrieves a usage row by its ULID.
func (tx *Txn) RetrieveUsage(id ulid.ULID) (*models.Usage, error) {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.RetrieveUsage(id)
	}
	return crud.Usage.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateUsage(usage *models.Usage) error {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.UpdateUsage(usage)
	}
	return crud.Usage.Update(tx.Tx, usage)
}

func (tx *Txn) DeleteUsage(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.DeleteUsage(id)
	}
	return crud.Usage.Delete(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) AggregateUsage(usage *models.Usage) error {
	if b, ok := tx.Tx.(UsageStoreBackend); ok {
		return b.AggregateUsage(usage)
	}
	return errors.ErrNotImplemented
}

func (tx *Txn) RecordUsage(ref resource.Reference, generation *models.Generation) error {
	if b, ok := tx.Tx.(UsageStoreBackend); ok {
		return b.RecordUsage(ref, generation)
	}
	return errors.ErrNotImplemented
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListUsages method return a tidal.Page[*models.Usage] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of usage records.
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

func (s *Store) UpsertUsage(ctx context.Context, usage *models.Usage) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.UpsertUsage(usage)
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

func (s *Store) AggregateUsage(ctx context.Context, usage *models.Usage) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.AggregateUsage(usage)
	})
}

func (s *Store) RecordUsage(ctx context.Context, ref resource.Reference, generation *models.Generation) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.RecordUsage(ref, generation)
	})
}
