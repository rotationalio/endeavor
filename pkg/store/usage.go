package store

// Implements store and transaction operations for the Usage model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	usageinternal "go.rtnl.ai/endeavor/pkg/store/internal"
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

func (tx *Txn) RetrieveUsage(id ulid.ULID) (*models.Usage, error) {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.RetrieveUsage(id)
	}
	return crud.Usage.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateUsage(usage *models.Usage) error {
	if b, ok := tx.Tx.(UsageStoreBackend); ok {
		return b.UpdateUsage(usage)
	}
	return crud.Usage.Update(tx.Tx, usage)
}

func (tx *Txn) DeleteUsage(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(UsageStoreBackend); ok {
		return b.DeleteUsage(id)
	}
	return crud.Usage.Delete(tx.Tx, sql.Named("id", id))
}

// Records a generation's usage statistics for the generation's parent tree. This
// includes: experiment usage, task usage, release usage, agent usage, and
// global usage. If the generation has no task or experiment associated with it,
// then the usage will be recorded only as global usage. If the provider and/or
// model IDs or slugs are given, then the associated usages will be updated as
// well.
func (tx *Txn) RecordUsage(generation *models.Generation, provider, model string) error {
	if b, ok := tx.Tx.(UsageStore); ok {
		return b.RecordUsage(generation, provider, model)
	}

	// Collect the usage IDs in a shared method for all backends (basic SQL)
	usageIDs, err := usageinternal.CollectUsageIDs(tx.Tx, generation, provider, model)
	if err != nil {
		return err
	}

	// Perform the updates using backend-specific locking.
	delta := generation.Usage()
	return tx.AggregateUsages(&delta, usageIDs)
}

// RecordUsageDelta adds usage to global and optional provider/model aggregates.
func (tx *Txn) RecordUsageDelta(delta *models.Usage, provider, model string) error {
	if delta == nil {
		return errors.New("usage delta is required")
	}
	usageIDs, err := usageinternal.CollectGlobalUsageIDs(tx.Tx, provider, model)
	if err != nil {
		return err
	}
	return tx.AggregateUsages(delta, usageIDs)
}

// AggregateUsages merges the delta into each usage identified by usageIDs.
func (tx *Txn) AggregateUsages(delta *models.Usage, usageIDs []ulid.ULID) error {
	if b, ok := tx.Tx.(UsageStoreBackend); ok {
		return b.AggregateUsages(delta, usageIDs)
	}
	// NOTE: must be implemented by the backend due to locking requirements
	return errors.ErrNotImplemented
}

// Records the tool usage for the integration's usage statistics.
func (tx *Txn) RecordToolUsage(integrationID ulid.ULID, usage *models.Usage) error {
	if b, ok := tx.Tx.(UsageStoreBackend); ok {
		return b.RecordToolUsage(integrationID, usage)
	}
	// NOTE: must be implemented by the backend due to locking requirements
	return errors.ErrNotImplemented
}

//===========================================================================
// Store Methods
//===========================================================================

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

// Records a generation's usage statistics for the generation's parent tree. This
// includes: experiment usage, task usage, release usage, agent usage, and
// global usage. If the generation has no task or experiment associated with it,
// then the usage will be recorded only as global usage. If the provider and/or
// model IDs or slugs are given, then the associated usages will be updated as
// well.
func (s *Store) RecordUsage(ctx context.Context, generation *models.Generation, provider, model string) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.RecordUsage(generation, provider, model)
	})
}

// RecordUsageDelta adds usage to global and optional provider/model aggregates.
func (s *Store) RecordUsageDelta(ctx context.Context, delta *models.Usage, provider, model string) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.RecordUsageDelta(delta, provider, model)
	})
}

// AggregateUsages merges the delta into each usage identified by usageIDs.
func (s *Store) AggregateUsages(ctx context.Context, delta *models.Usage, usageIDs []ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.AggregateUsages(delta, usageIDs)
	})
}

// Records the tool usage for the integration's usage statistics.
func (s *Store) RecordToolUsage(ctx context.Context, integrationID ulid.ULID, usage *models.Usage) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.RecordToolUsage(integrationID, usage)
	})
}
