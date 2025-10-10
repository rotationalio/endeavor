package postgres

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// User Transaction Methods
//===========================================================================

const (
	createUserSQL = "INSERT INTO users (id, name, email, avatar, cached, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7)"
)

func (t *Tx) CreateUser(in *models.User) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createUserSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveUserSQL = "SELECT id, name, email, avatar, cached, created, modified FROM users WHERE id=$1"
)

func (t *Tx) RetrieveUser(id ulid.ULID) (out *models.User, err error) {
	out = &models.User{}

	row := t.QueryRow(retrieveUserSQL, id)
	if err = out.Scan(row); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

//===========================================================================
// User Store Methods
//===========================================================================

func (s *Store) CreateUser(ctx context.Context, in *models.User) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateUser(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveUser(ctx context.Context, id ulid.ULID) (out *models.User, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveUser(id); err != nil {
		return nil, err
	}

	return out, tx.Commit()
}
