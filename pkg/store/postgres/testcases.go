package postgres

import (
	"context"
	"database/sql"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// TestCases Transaction methods
//===========================================================================

const (
	listTestCasesSQL = "SELECT id, task_id, name, input_context, input_type, expected, output_type, created, modified FROM testcases WHERE task_id=$1"
)

func (t *Tx) ListTestCases(taskID ulid.ULID, page *models.ULIDCursor) (out *models.TestCasePage, err error) {
	span, spanClose := t.Span("listTestCases")
	defer func() { spanClose(err) }()

	// TODO: handle pagination
	out = &models.TestCasePage{
		TestCases: make([]*models.TestCase, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listTestCasesSQL, taskID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		tc := &models.TestCase{}
		if err = tc.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.TestCases = append(out.TestCases, tc)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("testcases.count", len(out.TestCases)))
	return out, nil
}

const (
	createTestCaseSQL = "INSERT INTO testcases (id, task_id, name, input_context, input_type, expected, output_type, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)"
)

func (t *Tx) CreateTestCase(in *models.TestCase) (err error) {
	_, spanClose := t.Span("createTestCase")
	defer func() { spanClose(err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return dbe(err)
	}

	if _, err = t.Exec(createTestCaseSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	// Check if the task state will need to be updated from the default state.
	if err = t.VerifyAndUpdateTaskState(in.TaskID); err != nil {
		return err
	}

	return nil
}

const (
	retrieveTestCaseByIDSQL = "SELECT id, task_id, name, input_context, input_type, expected, output_type, created, modified FROM testcases WHERE id=$1"
)

func (t *Tx) RetrieveTestCase(testcaseID ulid.ULID) (out *models.TestCase, err error) {
	_, spanClose := t.Span("retrieveTestCase")
	defer func() { spanClose(err) }()

	if testcaseID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.TestCase{}
	if err = out.Scan(t.QueryRow(retrieveTestCaseByIDSQL, testcaseID)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateTestCaseSQL = "UPDATE testcases SET name=$1, input_context=$2, input_type=$3, expected=$4, output_type=$5, modified=$6 WHERE id=$7"
)

func (t *Tx) UpdateTestCase(in *models.TestCase) (err error) {
	_, spanClose := t.Span("updateTestCase")
	defer func() { spanClose(err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return dbe(err)
	}

	var result sql.Result
	if result, err = t.Exec(updateTestCaseSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteTestCaseSQL = "DELETE FROM testcases WHERE id=$1"
)

func (t *Tx) DeleteTestCase(testcaseID ulid.ULID) (err error) {
	_, spanClose := t.Span("deleteTestCase")
	defer func() { spanClose(err) }()

	if testcaseID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteTestCaseSQL, testcaseID); err != nil {
		return dbe(err)
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// TestCases Store methods
//===========================================================================

func (s *Store) ListTestCases(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (out *models.TestCasePage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListTestCases(taskID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateTestCase(ctx context.Context, in *models.TestCase) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateTestCase(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveTestCase(ctx context.Context, testcaseID ulid.ULID) (out *models.TestCase, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveTestCase(testcaseID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateTestCase(ctx context.Context, in *models.TestCase) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateTestCase(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteTestCase(ctx context.Context, testcaseID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteTestCase(testcaseID); err != nil {
		return err
	}

	return tx.Commit()
}
