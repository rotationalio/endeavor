package sqlite

import (
	"context"
	"database/sql"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/store/sql/txn"
	"go.rtnl.ai/ulid"
)

const listModelResultsSQL = `
SELECT * FROM model_results
WHERE run_id = :run_id
`

func listModelResults(tx *sql.Tx, runID, classID ulid.ULID, prevPage *models.ULIDCursor) (out *models.GenerationsPage, err error) {
	sqlString := listModelResultsSQL
	sqlParams := []any{
		sql.Named("run_id", runID),
	}

	// Include the class ID filter if provided
	if !classID.IsZero() {
		sqlString, sqlParams = addFilters(sqlString, sqlParams, sql.Named("class_id", classID))
	}
	sqlString, sqlParams = makePaginated(sqlString, "id", prevPage, sqlParams...)

	var rows *sql.Rows
	if rows, err = tx.Query(sqlString, sqlParams...); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	numRows := uint32(0)
	modelResults := make([]*models.Generation, 0)
	for rows.Next() {
		// Don't include rows beyond the page size
		numRows++
		if prevPage != nil && numRows > prevPage.PageSize() {
			continue
		}

		result := &models.Generation{}
		if err = result.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		modelResults = append(modelResults, result)
	}

	// Create cursor for the next page
	out = &models.GenerationsPage{
		Generations: modelResults,
	}
	if prevPage != nil {
		if len(modelResults) > 0 {
			out.Page = models.NewPage(prevPage, modelResults[0].ID, modelResults[len(modelResults)-1].ID, numRows)
		} else {
			out.Page = models.NewPage(prevPage, ulid.Null, ulid.Null, numRows)
		}
	}

	return out, nil
}

func (s *Store) ListGenerations(ctx context.Context, id ulid.ULID, prevPage *models.ULIDCursor) (out *models.GenerationsPage, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	tx.Commit()
	return out, nil
}

const listRunningModelResultsSQL = `
SELECT * FROM model_results m
WHERE m.status = 'running'
`

func listRunningModelResults(tx *sql.Tx) (out []*models.Generation, err error) {
	out = make([]*models.Generation, 0)

	var rows *sql.Rows
	if rows, err = tx.Query(listRunningModelResultsSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		result := &models.Generation{}
		if err = result.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out = append(out, result)
	}

	return out, nil
}

func (s *Store) ListRunningModelResults(ctx context.Context) (out []*models.Generation, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	tx.Commit()
	return out, nil
}

const getModelResultSQL = `
SELECT * FROM model_results
WHERE id = :id
`

func getModelResult(tx *sql.Tx, id ulid.ULID) (result *models.Generation, err error) {
	result = &models.Generation{}
	if err = result.Scan(tx.QueryRow(getModelResultSQL, sql.Named("id", id))); err != nil {
		return nil, dbe(err)
	}
	return result, nil
}

func (s *Store) GetGeneration(ctx context.Context, id ulid.ULID) (out *models.Generation, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetGeneration(ctx, id); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const createModelResultSQL = `
INSERT INTO model_results (id, run_id, model_id, test_case_id, prompt_template_id, class_id, async_task_id, status, model_parameters, rendered_prompt, output, created, modified, input_tokens, output_tokens, total_tokens, inference_start, inference_end, api_cost, energy_cost)
VALUES (:id, :run_id, :model_id, :test_case_id, :prompt_template_id, :class_id, :async_task_id, :status, :model_parameters, :rendered_prompt, :output, :created, :modified, :input_tokens, :output_tokens, :total_tokens, :inference_start, :inference_end, :api_cost, :energy_cost)
`

func createModelResult(tx *sql.Tx, result *models.Generation) (err error) {
	if _, err = tx.Exec(createModelResultSQL, result.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreateGeneration(ctx context.Context, result *models.Generation) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateGeneration(ctx, result); err != nil {
		return err
	}

	return tx.Commit()
}

const updateModelResultSQL = `
UPDATE model_results
SET status = :status, output = :output, error = :error, input_tokens = :input_tokens, output_tokens = :output_tokens, total_tokens = :total_tokens, inference_start = :inference_start, inference_end = :inference_end, api_cost = :api_cost, energy_cost = :energy_cost, modified = :modified
WHERE id = :id
`

func updateModelResult(tx *sql.Tx, result *models.Generation) (err error) {
	var res sql.Result
	if res, err = tx.Exec(updateModelResultSQL, result.Params()...); err != nil {
		return dbe(err)
	}

	if rows, _ := res.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (s *Store) UpdateGeneration(ctx context.Context, result *models.Generation) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateGeneration(ctx, result); err != nil {
		return err
	}

	return tx.Commit()
}

const deleteModelResultSQL = `
DELETE FROM model_results
WHERE id = :id
`

func deleteModelResult(tx *sql.Tx, id ulid.ULID) (err error) {
	var res sql.Result
	if res, err = tx.Exec(deleteModelResultSQL, sql.Named("id", id)); err != nil {
		return dbe(err)
	}

	if rows, _ := res.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (s *Store) DeleteGeneration(ctx context.Context, id ulid.ULID) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteGeneration(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}

const getMultipleModelsSQL = `
SELECT *
FROM models m
`

func getMultipleModels(tx *sql.Tx, ids []ulid.ULID) (out []*models.Model, err error) {
	out = make([]*models.Model, 0, len(ids))
	if len(ids) == 0 {
		return out, nil
	}

	// Include only the specified IDs in the query
	query, params := makeNamedInClause(getMultipleModelsSQL, "m.id", ids)

	var rows *sql.Rows
	if rows, err = tx.Query(query, params...); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		model := &models.Model{}
		if err = model.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out = append(out, model)
	}

	if len(out) != len(ids) {
		return nil, dberr.ErrMissingResults
	}

	return out, nil
}
