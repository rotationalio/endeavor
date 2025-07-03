package sqlite

import (
	"context"
	"database/sql"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/store/sql/txn"
	"go.rtnl.ai/ulid"
)

const listRunsSQL = `
SELECT r.id, r.task_id, r.status, r.created, r.modified, count(distinct m.id) as num_results
FROM runs r
LEFT JOIN model_results m ON r.id = m.run_id
WHERE r.task_id = :task_id
`

func listRuns(tx *sql.Tx, taskID ulid.ULID, prevPage *models.ULIDCursor) (out *models.RunPage, err error) {
	sqlString := listRunsSQL
	sqlParams := []any{
		sql.Named("task_id", taskID),
	}
	sqlString, sqlParams = makePaginated(sqlString, "r.id", prevPage, sqlParams...)

	var rows *sql.Rows
	if rows, err = tx.Query(sqlString, sqlParams...); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	numRows := uint32(0)
	runs := make([]*models.Run, 0)
	for rows.Next() {
		// Don't include rows beyond the page size
		numRows++
		if prevPage != nil && numRows > prevPage.PageSize() {
			continue
		}

		run := &models.Run{}
		if err = run.ScanWithCount(rows); err != nil {
			return nil, dbe(err)
		}
		runs = append(runs, run)
	}

	// Create cursor for the next page
	out = &models.RunPage{
		Runs: runs,
	}
	if prevPage != nil {
		if len(runs) > 0 {
			out.Page = models.NewPage(prevPage, runs[0].ID, runs[len(runs)-1].ID, numRows)
		} else {
			out.Page = models.NewPage(prevPage, ulid.Null, ulid.Null, numRows)
		}
	}

	return out, nil
}

func (s *Store) ListRuns(ctx context.Context, taskID ulid.ULID, prevPage *models.ULIDCursor) (out *models.RunPage, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListRuns(ctx, taskID, prevPage); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const listActiveRunsSQL = `
SELECT * FROM runs
WHERE status = 'running'
`

func listActiveRuns(tx *sql.Tx) (out []*models.Run, err error) {
	var rows *sql.Rows
	if rows, err = tx.Query(listActiveRunsSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	out = make([]*models.Run, 0)
	for rows.Next() {
		run := &models.Run{}
		if err = run.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out = append(out, run)
	}

	return out, nil
}

func (s *Store) ListActiveRuns(ctx context.Context) (out []*models.Run, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListActiveRuns(ctx); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const getRunSQL = `
SELECT * FROM runs
WHERE id = :id
`

func getRun(tx *sql.Tx, id ulid.ULID) (run *models.Run, err error) {
	run = &models.Run{}
	if err = run.Scan(tx.QueryRow(getRunSQL, sql.Named("id", id))); err != nil {
		return nil, dbe(err)
	}
	return run, nil
}

func (s *Store) GetRun(ctx context.Context, id ulid.ULID) (out *models.Run, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetRun(ctx, id); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

func (s *Store) GetRunArtifacts(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) (llms []*models.Model, templates []*models.PromptTemplate, testCases []*models.TestCase, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, nil, nil, err
	}
	defer tx.Rollback()

	if llms, templates, testCases, err = tx.GetRunArtifacts(ctx, taskID, modelIDs, promptTemplateIDs); err != nil {
		return nil, nil, nil, err
	}

	tx.Commit()
	return llms, templates, testCases, nil
}

const createRunSQL = `
INSERT INTO runs (id, task_id, status, created, modified)
VALUES (:id, :task_id, :status, :created, :modified)
`

func createRun(tx *sql.Tx, run *models.Run) (err error) {
	if _, err = tx.Exec(createRunSQL, run.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreateRun(ctx context.Context, run *models.Run) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateRun(ctx, run); err != nil {
		return err
	}

	return tx.Commit()
}

const updateRunSQL = `
UPDATE runs
SET status = :status, modified = :modified
WHERE id = :id
`

func updateRun(tx *sql.Tx, run *models.Run) (err error) {
	var res sql.Result
	if res, err = tx.Exec(updateRunSQL, run.Params()...); err != nil {
		return dbe(err)
	}

	if rows, _ := res.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) UpdateRun(ctx context.Context, run *models.Run) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateRun(ctx, run); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const deleteRunSQL = `
DELETE FROM runs
WHERE id = :id
`

func deleteRun(tx *sql.Tx, id ulid.ULID) (err error) {
	var res sql.Result
	if res, err = tx.Exec(deleteRunSQL, sql.Named("id", id)); err != nil {
		return dbe(err)
	}

	if rows, _ := res.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) DeleteRun(ctx context.Context, id ulid.ULID) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteRun(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}
