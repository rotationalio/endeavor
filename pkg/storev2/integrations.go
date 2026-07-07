package store

// Implements store and transaction operations for the Integration model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var (
	integrations            = tidal.New[*models.Integration]("integrations")
	integrationRowLockScope = []byte("integrations")
)

const (
	updateIntegrationStatusSQL = "UPDATE integrations SET status = :status, modified = :modified WHERE id = :id"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListIntegrations(filter filter.ListFilter) (tidal.Cursor[*models.Integration], error) {
	if b, ok := tx.Tx.(IntegrationStore); ok {
		return b.ListIntegrations(filter)
	}
	return integrations.List(tx.Tx, filter)
}

func (tx *Txn) CreateIntegration(integration *models.Integration) (sql.Result, error) {
	if b, ok := tx.Tx.(IntegrationStore); ok {
		return b.CreateIntegration(integration)
	}
	return integrations.Create(tx.Tx, integration)
}

func (tx *Txn) RetrieveIntegration(id ulid.ULID) (*models.Integration, error) {
	if b, ok := tx.Tx.(IntegrationStore); ok {
		return b.RetrieveIntegration(id)
	}
	return integrations.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateIntegration(integration *models.Integration) error {
	if integration == nil {
		return tx.updateIntegration(integration)
	}

	return tx.withRowLock(integrationRowLockScope, func(tx *Txn) error {
		return tx.updateIntegration(integration)
	}, sql.Named("id", integration.ID))
}

func (tx *Txn) updateIntegration(integration *models.Integration) error {
	if b, ok := tx.Tx.(IntegrationStore); ok {
		return b.UpdateIntegration(integration)
	}
	return integrations.Update(tx.Tx, integration)
}

// UpdateIntegrationStatus sets status and the modified timestamp for id.
func (tx *Txn) UpdateIntegrationStatus(id ulid.ULID, status enum.ClientStatus) error {
	return tx.withRowLock(integrationRowLockScope, func(tx *Txn) error {
		return tx.updateIntegrationStatus(id, status)
	}, sql.Named("id", id))
}

func (tx *Txn) updateIntegrationStatus(id ulid.ULID, status enum.ClientStatus) error {
	if b, ok := tx.Tx.(IntegrationStore); ok {
		return b.UpdateIntegrationStatus(id, status)
	}
	if id.IsZero() {
		return errors.ErrMissingID
	}
	modified := fields.TimeNow()
	result, err := tx.Exec(updateIntegrationStatusSQL,
		sql.Named("status", status),
		sql.Named("modified", modified),
		sql.Named("id", id),
	)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.TidalErrNotFound
	}
	return nil
}

// AtomicUpdateIntegrationStatus sets next only when the current status equals expect.
func (tx *Txn) AtomicUpdateIntegrationStatus(id ulid.ULID, expect, next enum.ClientStatus) error {
	if id.IsZero() {
		return errors.ErrMissingID
	}

	return tx.withRowLock(integrationRowLockScope, func(tx *Txn) error {
		cur, err := tx.RetrieveIntegration(id)
		if err != nil {
			return err
		}
		if cur.Status != expect {
			return errors.ErrCASFailed
		}
		return tx.updateIntegrationStatus(id, next)
	}, sql.Named("id", id))
}

func (tx *Txn) DeleteIntegration(id ulid.ULID) (sql.Result, error) {
	var (
		result sql.Result
		err    error
	)

	err = tx.withRowLock(integrationRowLockScope, func(tx *Txn) error {
		result, err = tx.deleteIntegration(id)
		return err
	}, sql.Named("id", id))
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (tx *Txn) deleteIntegration(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(IntegrationStore); ok {
		return b.DeleteIntegration(id)
	}
	return integrations.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListIntegrations method return a tidal.Page[*models.Integration] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of integrations.
func (s *Store) ListIntegrations(ctx context.Context, filter filter.ListFilter) (out []*models.Integration, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Integration]
		if cursor, terr = tx.ListIntegrations(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateIntegration(ctx context.Context, integration *models.Integration) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateIntegration(integration)
		return err
	})
}

func (s *Store) RetrieveIntegration(ctx context.Context, id ulid.ULID) (integration *models.Integration, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		integration, terr = tx.RetrieveIntegration(id)
		return terr
	})
	return integration, err
}

func (s *Store) UpdateIntegration(ctx context.Context, integration *models.Integration) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateIntegration(integration)
	})
}

func (s *Store) UpdateIntegrationStatus(ctx context.Context, id ulid.ULID, status enum.ClientStatus) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateIntegrationStatus(id, status)
	})
}

func (s *Store) AtomicUpdateIntegrationStatus(ctx context.Context, id ulid.ULID, expect, next enum.ClientStatus) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.AtomicUpdateIntegrationStatus(id, expect, next)
	})
}

func (s *Store) DeleteIntegration(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteIntegration(id)
		return err
	})
}
