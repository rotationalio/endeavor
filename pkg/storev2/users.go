package store

// Implements store and transaction operations for the User model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var users *tidal.CRUD[*models.User] = tidal.New[*models.User]("users")

//===========================================================================
// SQL Statements
//===========================================================================

// None defined yet.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListUsers(filter filter.ListFilter) (tidal.Cursor[*models.User], error) {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.ListUsers(filter)
	}
	return users.List(tx.Tx, filter)
}

func (tx *Txn) CreateUser(user *models.User) (sql.Result, error) {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.CreateUser(user)
	}
	return users.Create(tx.Tx, user)
}

func (tx *Txn) RetrieveUser(id ulid.ULID) (*models.User, error) {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.RetrieveUser(id)
	}
	return users.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateUser(user *models.User) error {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.UpdateUser(user)
	}
	return users.Update(tx.Tx, user)
}

func (tx *Txn) DeleteUser(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.DeleteUser(id)
	}
	return users.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListUsers method return a tidal.Page[*models.User] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of users.
func (s *Store) ListUsers(ctx context.Context, filter filter.ListFilter) (out []*models.User, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.User]
		if cursor, terr = tx.ListUsers(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateUser(ctx context.Context, user *models.User) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateUser(user)
		return err
	})
}

func (s *Store) RetrieveUser(ctx context.Context, id ulid.ULID) (user *models.User, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		user, terr = tx.RetrieveUser(id)
		return terr
	})
	return user, err
}

func (s *Store) UpdateUser(ctx context.Context, user *models.User) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateUser(user)
	})
}

func (s *Store) DeleteUser(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteUser(id)
		return err
	})
}
