package store

// Implements store and transaction operations for the Provider model.

import (
	"context"
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
)

const (
	providerTable                  = "providers"
	updateProviderStatusSQL        = "UPDATE providers SET status=:status, modified=:modified WHERE "
	updateProviderCatalogCachedSQL = "UPDATE providers SET catalog_cached=:catalog_cached, modified=:modified WHERE "
	clearDefaultProviderSQL        = "UPDATE providers SET is_default = FALSE WHERE is_default = TRUE"
	promoteDefaultProviderSQL      = "UPDATE providers SET is_default = TRUE, modified = :modified WHERE "
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListProviders(filter filter.ListFilter) (tidal.Cursor[*models.Provider], error) {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.ListProviders(filter)
	}
	return crud.Providers.List(tx.Tx, filter)
}

func (tx *Txn) CreateProvider(provider *models.Provider) (_ sql.Result, err error) {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.CreateProvider(provider)
	}

	if provider.Slug, err = tx.uniqueSlug(provider.Name, provider.Slug, providerTable, provider.ID); err != nil {
		return nil, err
	}
	return crud.Providers.Create(tx.Tx, provider)
}

// RetrieveProvider retrieves a provider by its ULID.
func (tx *Txn) RetrieveProvider(ulidOrSlug any) (_ *models.Provider, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.RetrieveProvider(arg)
	}
	return crud.Providers.Retrieve(tx.Tx, arg)
}

func (tx *Txn) UpdateProvider(provider *models.Provider) (err error) {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.UpdateProvider(provider)
	}

	if provider.Slug, err = tx.uniqueSlug(provider.Name, provider.Slug, providerTable, provider.ID); err != nil {
		return err
	}

	return crud.Providers.Update(tx.Tx, provider)
}

// UpdateProviderStatus sets status and the modified timestamp for id.
func (tx *Txn) UpdateProviderStatus(ulidOrSlug any, status types.Status) (err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return err
	}

	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.UpdateProviderStatus(arg, status)
	}

	query := updateProviderStatusSQL + arg.Name + "=:" + arg.Name
	params := []sql.NamedArg{
		{Name: "status", Value: status},
		{Name: "modified", Value: fields.TimeNow()},
		arg,
	}

	var result sql.Result
	if result, err = tx.Exec(query, params...); err != nil {
		return err
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.TidalErrNotFound
	}
	return nil
}

// UpdateProviderCatalogCached sets catalog_cached and the modified timestamp for id.
func (tx *Txn) UpdateProviderCatalogCached(id sql.NamedArg, cached time.Time) (err error) {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.UpdateProviderCatalogCached(id, cached)
	}

	query := updateProviderCatalogCachedSQL + id.Name + "=:" + id.Name
	params := []sql.NamedArg{
		{Name: "catalog_cached", Value: fields.Time(cached)},
		{Name: "modified", Value: fields.TimeNow()},
		id,
	}

	var result sql.Result
	if result, err = tx.Exec(query, params...); err != nil {
		return err
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.TidalErrNotFound
	}
	return nil
}

func (tx *Txn) DeleteProvider(ulidOrSlug any) (_ sql.Result, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	var result sql.Result
	if b, ok := tx.Tx.(ProviderStore); ok {
		result, err = b.DeleteProvider(arg)
	} else {
		result, err = crud.Providers.Delete(tx.Tx, arg)
	}
	if err != nil {
		return nil, err
	}

	if err = tx.CleanupOrphanModels(); err != nil {
		return nil, err
	}
	return result, nil
}

const (
	providerExistsSQL = "SELECT id FROM providers WHERE "
)

func (tx *Txn) ProviderExists(ulidOrSlug any) (id ulid.ULID, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return ulid.Zero, err
	}

	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.ProviderExists(arg)
	}

	query := providerExistsSQL + arg.Name + "=:" + arg.Name
	if err = tx.QueryRow(query, arg).Scan(&id); err != nil {
		return ulid.Zero, err
	}
	return id, nil
}

func (tx *Txn) SetDefaultProvider(ulidOrSlug any) error {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.SetDefaultProvider(ulidOrSlug)
	}

	var arg sql.NamedArg
	var err error
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return err
	}

	if _, err = tx.RetrieveProvider(arg); err != nil {
		return err
	}

	if _, err = tx.Exec(clearDefaultProviderSQL); err != nil {
		return err
	}

	modified := fields.TimeNow()
	query := promoteDefaultProviderSQL + arg.Name + "=:" + arg.Name
	result, err := tx.Exec(query,
		sql.Named("modified", modified),
		arg,
	)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.TidalErrNotFound
	}
	return nil
}

func (tx *Txn) RetrieveDefaultProvider() (*models.Provider, error) {
	if b, ok := tx.Tx.(ProviderStore); ok {
		return b.RetrieveDefaultProvider()
	}

	f := filter.Where("is_default", filter.Eq, true)
	cursor, err := tx.ListProviders(f)
	if err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	rows, err := cursor.List()
	if err != nil {
		return nil, err
	}
	switch len(rows) {
	case 0:
		return nil, errors.ErrNoDefaultProvider
	case 1:
		return rows[0], nil
	default:
		return nil, errors.ErrMultipleDefaultProviders
	}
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
func (s *Store) RetrieveProvider(ctx context.Context, ulidOrSlug any) (provider *models.Provider, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		provider, terr = tx.RetrieveProvider(ulidOrSlug)
		return terr
	})
	return provider, err
}

func (s *Store) UpdateProvider(ctx context.Context, provider *models.Provider) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateProvider(provider)
	})
}

func (s *Store) UpdateProviderStatus(ctx context.Context, ulidOrSlug any, status types.Status) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateProviderStatus(ulidOrSlug, status)
	})
}

func (s *Store) UpdateProviderCatalogCached(ctx context.Context, arg sql.NamedArg, cached time.Time) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateProviderCatalogCached(arg, cached)
	})
}

func (s *Store) DeleteProvider(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteProvider(ulidOrSlug)
		return err
	})
}

func (s *Store) ProviderExists(ctx context.Context, ulidOrSlug any) (id ulid.ULID, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		id, terr = tx.ProviderExists(ulidOrSlug)
		return terr
	})
	return id, err
}

func (s *Store) SetDefaultProvider(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.SetDefaultProvider(ulidOrSlug)
	})
}

func (s *Store) RetrieveDefaultProvider(ctx context.Context) (provider *models.Provider, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		provider, terr = tx.RetrieveDefaultProvider()
		return terr
	})
	return provider, err
}
