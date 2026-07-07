package store

// Implements store and transaction operations for the Provider model.

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var providers *tidal.CRUD[*models.Provider] = tidal.New[*models.Provider]("providers")

//===========================================================================
// SQL Statements
//===========================================================================

const updateProviderStatusSQL = "UPDATE providers SET status = :status, modified = :modified WHERE id = :id"

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListProviders(filter filter.ListFilter) (tidal.Cursor[*models.Provider], error) {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.ListProviders(filter)
	}
	return providers.List(tx.Tx, filter)
}

func (tx *Txn) CreateProvider(provider *models.Provider) (sql.Result, error) {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.CreateProvider(provider)
	}
	var err error
	if provider.Slug, err = tx.uniqueSlug(provider.Name, provider.Slug, "providers"); err != nil {
		return nil, err
	}
	return providers.Create(tx.Tx, provider)
}

// RetrieveProvider retrieves a provider by its ULID.
func (tx *Txn) RetrieveProvider(id ulid.ULID) (*models.Provider, error) {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.RetrieveProvider(id)
	}
	return providers.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateProvider(provider *models.Provider) error {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.UpdateProvider(provider)
	}
	return providers.Update(tx.Tx, provider)
}

// UpdateProviderStatus sets status and the modified timestamp for id.
func (tx *Txn) UpdateProviderStatus(id ulid.ULID, status enum.ClientStatus) error {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.UpdateProviderStatus(id, status)
	}
	if id.IsZero() {
		return errors.ErrMissingID
	}
	modified := fields.TimeNow()
	result, err := tx.Exec(updateProviderStatusSQL,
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

func (tx *Txn) DeleteProvider(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.DeleteProvider(id)
	}
	return providers.Delete(tx.Tx, sql.Named("id", id))
}

const (
	providerExistsSQL = "SELECT id FROM providers WHERE %s = :%s"
)

// Returns true if the provider exists.
func (tx *Txn) ProviderExists(ulidOrSlug any) (uid ulid.ULID, err error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return ulid.Zero, err
	}

	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.ProviderExists(arg)
	}

	if err = tx.QueryRow(fmt.Sprintf(providerExistsSQL, arg.Name, arg.Name), arg).Scan(&uid); err != nil {
		return ulid.Zero, err
	}
	return uid, nil
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListProviders method return a tidal.Page[*models.Provider] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of providers.
func (s *Store) ListProviders(ctx context.Context, filter filter.ListFilter) (out []*models.Provider, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Provider]
		if cursor, terr = tx.ListProviders(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateProvider(ctx context.Context, provider *models.Provider) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateProvider(provider)
		return err
	})
}

// RetrieveProvider retrieves a provider by its ULID.
func (s *Store) RetrieveProvider(ctx context.Context, id ulid.ULID) (provider *models.Provider, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		provider, terr = tx.RetrieveProvider(id)
		return terr
	})
	return provider, err
}

func (s *Store) UpdateProvider(ctx context.Context, provider *models.Provider) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateProvider(provider)
	})
}

func (s *Store) UpdateProviderStatus(ctx context.Context, id ulid.ULID, status enum.ClientStatus) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateProviderStatus(id, status)
	})
}

func (s *Store) DeleteProvider(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteProvider(id)
		return err
	})
}

func (s *Store) ProviderExists(ctx context.Context, ulidOrSlug any) (uid ulid.ULID, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		uid, terr = tx.ProviderExists(ulidOrSlug)
		return terr
	})
	return uid, err
}
