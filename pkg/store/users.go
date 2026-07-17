package store

// Implements store and transaction operations for the User model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

const sqlCreateUser = "INSERT INTO users (id, email, name, created, modified) VALUES (:id, :email, :name, :created, :modified)"

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListUsers(filter filter.ListFilter) (tidal.Cursor[*models.User], error) {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.ListUsers(filter)
	}
	return crud.Users.List(tx.Tx, filter)
}

func (tx *Txn) CreateUser(user *models.User) (sql.Result, error) {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.CreateUser(user)
	}
	return crud.Users.Create(tx.Tx, user)
}

// Creates a user as-is, with no prep or validation.
func (tx *Txn) CreateUserAsIs(user *models.User) (sql.Result, error) {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.CreateUserAsIs(user)
	}
	return tx.Exec(sqlCreateUser, user.Params(tidal.Create)...)
}

func (tx *Txn) RetrieveUser(id sql.NamedArg) (*models.User, error) {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.RetrieveUser(id)
	}
	return crud.Users.Retrieve(tx.Tx, id)
}

func (tx *Txn) UpdateUser(user *models.User) error {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.UpdateUser(user)
	}
	return crud.Users.Update(tx.Tx, user)
}

func (tx *Txn) DeleteUser(id sql.NamedArg) (sql.Result, error) {
	if b, ok := tx.Tx.(UserStore); ok {
		return b.DeleteUser(id)
	}
	return crud.Users.Delete(tx.Tx, id)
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

// Creates a user as-is, with no prep or validation.
func (s *Store) CreateUserAsIs(ctx context.Context, user *models.User) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateUserAsIs(user)
		return err
	})
}

func (s *Store) RetrieveUser(ctx context.Context, id sql.NamedArg) (user *models.User, err error) {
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

func (s *Store) DeleteUser(ctx context.Context, id sql.NamedArg) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteUser(id)
		return err
	})
}
