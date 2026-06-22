package store

// Implements store and transaction operations for the Grant model.

import (
	"context"
	"database/sql"

	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var grants *tidal.CRUD[*models.Grant] = tidal.New[*models.Grant]("grants")

//===========================================================================
// SQL Statements
//===========================================================================

// TODO: we might want DeleteExpiredGrants for cleanup later.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListGrants(filter filter.ListFilter) (tidal.Cursor[*models.Grant], error) {
	if b, ok := tx.Tx.(GrantStoreCRUD); ok {
		return b.ListGrants(filter)
	}
	return grants.List(tx.Tx, filter)
}

func (tx *Txn) CreateGrant(grant *models.Grant) (sql.Result, error) {
	if b, ok := tx.Tx.(GrantStoreCRUD); ok {
		return b.CreateGrant(grant)
	}
	return grants.Create(tx.Tx, grant)
}

func (tx *Txn) RetrieveGrant(id ulid.ULID) (*models.Grant, error) {
	if b, ok := tx.Tx.(GrantStoreCRUD); ok {
		return b.RetrieveGrant(id)
	}
	return grants.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateGrant(grant *models.Grant) error {
	if b, ok := tx.Tx.(GrantStoreCRUD); ok {
		return b.UpdateGrant(grant)
	}
	return grants.Update(tx.Tx, grant)
}

func (tx *Txn) DeleteGrant(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(GrantStoreCRUD); ok {
		return b.DeleteGrant(id)
	}
	return grants.Delete(tx.Tx, sql.Named("id", id))
}

// RedeemGrant validates the raw URL token, locks the matching row, and either
// deletes the grant after its last allowed use or increments use_count.
// NOTE: not implemented in the interface; this is a backend-specific method and
// returns [errors.ErrUnimplemented] if the backend does not implement it.
func (tx *Txn) RedeemGrant(rawToken string) (*models.Redemption, error) {
	if b, ok := tx.Tx.(GrantStoreRedeem); ok {
		return b.RedeemGrant(rawToken)
	}
	return nil, eerrors.ErrUnimplemented
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListGrants(ctx context.Context, filter filter.ListFilter) (out []*models.Grant, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Grant]
		if cursor, terr = tx.ListGrants(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateGrant(ctx context.Context, grant *models.Grant) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateGrant(grant)
		return err
	})
}

func (s *Store) RetrieveGrant(ctx context.Context, id ulid.ULID) (grant *models.Grant, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		grant, terr = tx.RetrieveGrant(id)
		return terr
	})
	return grant, err
}

func (s *Store) UpdateGrant(ctx context.Context, grant *models.Grant) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateGrant(grant)
	})
}

func (s *Store) DeleteGrant(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteGrant(id)
		return err
	})
}

func (s *Store) RedeemGrant(ctx context.Context, rawToken string) (redemption *models.Redemption, err error) {
	err = s.WithTx(ctx, nil, func(tx *Txn) (terr error) {
		redemption, terr = tx.RedeemGrant(rawToken)
		return terr
	})
	return redemption, err
}
