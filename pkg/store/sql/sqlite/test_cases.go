package sqlite

import (
	"context"
	"database/sql"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/store/sql/txn"
	"go.rtnl.ai/ulid"
)

const listTestCasesSQL = `
SELECT * FROM test_cases
WHERE task_id = :task_id
`

func listTestCases(tx *sql.Tx, taskID ulid.ULID, prevPage *models.ULIDCursor) (out *models.TestCasePage, err error) {
	sqlString, params := makePaginated(listTestCasesSQL, "id", prevPage, sql.Named("task_id", taskID))
	var rows *sql.Rows
	if rows, err = tx.Query(sqlString, params...); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	numRows := uint32(0)
	testCases := make([]*models.TestCase, 0)
	for rows.Next() {
		// Don't include rows beyond the page size
		numRows++
		if prevPage != nil && numRows > prevPage.PageSize() {
			continue
		}

		testCase := &models.TestCase{}
		if err = testCase.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		testCases = append(testCases, testCase)
	}

	// Create cursor for the next page if there are more results than the page size
	out = &models.TestCasePage{
		TestCases: testCases,
	}
	if prevPage != nil {
		if len(testCases) > 0 {
			out.Page = models.NewPage(prevPage, testCases[0].ID, testCases[len(testCases)-1].ID, numRows)
		} else {
			out.Page = models.NewPage(prevPage, ulid.Null, ulid.Null, numRows)
		}
	}

	return out, nil
}

func (s *Store) ListTestCases(ctx context.Context, taskID ulid.ULID, prevPage *models.ULIDCursor) (out *models.TestCasePage, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListTestCases(ctx, taskID, prevPage); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const getTestCaseSQL = `
SELECT * FROM test_cases
WHERE id = :id
`

func getTestCase(tx *sql.Tx, id ulid.ULID) (*models.TestCase, error) {
	testCase := &models.TestCase{}
	if err := testCase.Scan(tx.QueryRow(getTestCaseSQL, sql.Named("id", id))); err != nil {
		return nil, dbe(err)
	}
	return testCase, nil
}

func (s *Store) GetTestCase(ctx context.Context, id ulid.ULID) (testCase *models.TestCase, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if testCase, err = tx.GetTestCase(ctx, id); err != nil {
		return nil, err
	}

	tx.Commit()
	return testCase, nil
}

const createTestCaseSQL = `
INSERT INTO test_cases (id, task_id, inputs, output, output_type, created, modified)
VALUES (:id, :task_id, :inputs, :output, :output_type, :created, :modified)
`

func createTestCase(tx *sql.Tx, testCase *models.TestCase) (err error) {
	if _, err = tx.Exec(createTestCaseSQL, testCase.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreateTestCase(ctx context.Context, testCase *models.TestCase) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateTestCase(ctx, testCase); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const updateTestCaseSQL = `
UPDATE test_cases
SET inputs = :inputs, output = :output, output_type = :output_type, modified = :modified
WHERE id = :id
`

func updateTestCase(tx *sql.Tx, testCase *models.TestCase) (err error) {
	var result sql.Result
	if result, err = tx.Exec(updateTestCaseSQL, testCase.Params()...); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (s *Store) UpdateTestCase(ctx context.Context, testCase *models.TestCase) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateTestCase(ctx, testCase); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const deleteTestCaseSQL = `
DELETE FROM test_cases
WHERE id = :id
`

func deleteTestCase(tx *sql.Tx, id ulid.ULID) (err error) {
	var result sql.Result
	if result, err = tx.Exec(deleteTestCaseSQL, sql.Named("id", id)); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) DeleteTestCase(ctx context.Context, id ulid.ULID) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteTestCase(ctx, id); err != nil {
		return err
	}

	tx.Commit()
	return nil
}
