package postgres

import (
	"context"
	"database/sql"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// User Transaction Methods
//===========================================================================

const (
	listUsersSQL = "SELECT id, name, email, avatar, cached, created, modified FROM users_v1"
)

func (t *Tx) ListUsers(page *models.ULIDCursor) (out *models.UserPage, err error) {
	span, spanEnd := t.Span("listUsers", ulidCursorAttrs(page)...)
	defer func() { spanEnd("listed users", err) }()

	// TODO: handle pagination
	out = &models.UserPage{
		Users: make([]*models.User, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listUsersSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		user := &models.User{}
		if err = user.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Users = append(out.Users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("users.count", len(out.Users)))
	return out, nil
}

const (
	createUserSQL = "INSERT INTO users_v1 (id, name, email, avatar, cached, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7)"
)

func (t *Tx) CreateUser(in *models.User) (err error) {
	span, spanEnd := t.Span("createUser")
	defer func() { spanEnd("created user", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(attrs.ULID(resource.User, in.ID))

	if _, err = t.Exec(createUserSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveUserSQL = "SELECT id, name, email, avatar, cached, created, modified FROM users_v1 WHERE id=$1"
)

func (t *Tx) RetrieveUser(id ulid.ULID) (out *models.User, err error) {
	_, spanEnd := t.Span("retrieveUser", attrs.ULID(resource.User, id))
	defer func() { spanEnd("retrieved user", err) }()

	out = &models.User{}

	row := t.QueryRow(retrieveUserSQL, id)
	if err = out.Scan(row); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateUserSQL = "UPDATE users_v1 SET name=$1, email=$2, avatar=$3, cached=$4, modified=$5 WHERE id=$6"
)

func (t *Tx) UpdateUser(in *models.User) (err error) {
	_, spanEnd := t.Span("updateUser", attrs.ULID(resource.User, in.ID))
	defer func() { spanEnd("updated user", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return dbe(err)
	}

	var result sql.Result
	if result, err = t.Exec(updateUserSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteUserSQL = "DELETE FROM users_v1 WHERE id=$1"
)

func (t *Tx) DeleteUser(id ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteUser", attrs.ULID(resource.User, id))
	defer func() { spanEnd("deleted user", err) }()

	var result sql.Result
	if result, err = t.Exec(deleteUserSQL, id); err != nil {
		return dbe(err)
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	listUsersExcludingExperimentReviewersSQL = `
		SELECT u.id, u.name, u.email, u.avatar, u.created, u.modified
		FROM users_v1 u
		WHERE NOT EXISTS (
			SELECT 1 FROM reviews_v1 r
			WHERE r.experiment_id = $1 AND r.user_id = u.id
		)
	`
)

// ListUsersExcludingExperimentReviewers get a list of users and checks if any were previously invited
// to review an experiment. If so, the user will be excluded from the list to prevent duplicate invites.
func (t *Tx) ListUsersExcludingExperimentReviewers(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.UserPage, err error) {
	kvs := ulidCursorAttrs(page)
	kvs = append(kvs, attrs.ULID(resource.Experiment, experimentID))
	span, spanEnd := t.Span("listUsersExcludingExperimentReviewers", kvs...)
	defer func() { spanEnd("listed users excluding experiment reviewers", err) }()

	if experimentID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.UserPage{
		Users: make([]*models.User, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listUsersExcludingExperimentReviewersSQL, experimentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		user := &models.User{}
		if err = user.ReviewerScan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Users = append(out.Users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("users.count", len(out.Users)))
	return out, nil
}

//===========================================================================
// User Store Methods
//===========================================================================

func (s *Store) ListUsers(ctx context.Context, page *models.ULIDCursor) (out *models.UserPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListUsers(page); err != nil {
		return nil, err
	}

	return out, tx.Commit()
}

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

func (s *Store) UpdateUser(ctx context.Context, in *models.User) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateUser(in); err != nil {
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

func (s *Store) DeleteUser(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteUser(id); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) ListUsersExcludingExperimentReviewers(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.UserPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListUsersExcludingExperimentReviewers(experimentID, page); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}
