package sqlite

import (
	"context"
	"database/sql"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/store/sql/txn"
	"go.rtnl.ai/ulid"
)

const listModelsSQL = `
SELECT * FROM models
`

func listModels(tx *sql.Tx, prevPage *models.ULIDCursor) (out *models.ModelPage, err error) {
	sqlString := listModelsSQL
	sqlParams := []any{}

	// Add pagination if a previous page cursor is provided
	if prevPage != nil {
		sqlString, sqlParams = makePaginated(sqlString, "id", prevPage, sqlParams...)
	}

	var rows *sql.Rows
	if rows, err = tx.Query(sqlString, sqlParams...); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	numRows := uint32(0)
	modelsList := make([]*models.Model, 0)
	for rows.Next() {
		numRows++
		if prevPage != nil && numRows > prevPage.PageSize() {
			continue
		}

		model := &models.Model{}
		if err = model.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		modelsList = append(modelsList, model)
	}

	out = &models.ModelPage{
		Models: modelsList,
	}
	if prevPage != nil {
		if len(modelsList) > 0 {
			out.Page = models.NewPage(prevPage, modelsList[0].ID, modelsList[len(modelsList)-1].ID, numRows)
		} else {
			out.Page = models.NewPage(prevPage, ulid.Null, ulid.Null, numRows)
		}
	}

	return out, nil
}

func (s *Store) ListModels(ctx context.Context, prevPage *models.ULIDCursor) (out *models.ModelPage, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListModels(ctx, prevPage); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const getModelSQL = `
SELECT * FROM models
WHERE id = :id
`

func getModel(tx *sql.Tx, id ulid.ULID) (model *models.Model, err error) {
	model = &models.Model{}
	if err = model.Scan(tx.QueryRow(getModelSQL, sql.Named("id", id))); err != nil {
		return nil, dbe(err)
	}
	return model, nil
}

func (s *Store) GetModel(ctx context.Context, id ulid.ULID) (model *models.Model, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if model, err = tx.GetModel(ctx, id); err != nil {
		return nil, err
	}

	tx.Commit()
	return model, nil
}

const createModelSQL = `
INSERT INTO models (id, name, description, provider, author, slug, endpoint, num_parameters, vocab_size, context_size, created, modified)
VALUES (:id, :name, :description, :provider, :author, :slug, :endpoint, :num_parameters, :vocab_size, :context_size, :created, :modified)
`

func createModel(tx *sql.Tx, model *models.Model) (err error) {
	if _, err = tx.Exec(createModelSQL, model.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreateModel(ctx context.Context, model *models.Model) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateModel(ctx, model); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const updateModelSQL = `
UPDATE models
SET name = :name, description = :description, endpoint = :endpoint, modified = :modified
WHERE id = :id
`

func updateModel(tx *sql.Tx, model *models.Model) (err error) {
	var res sql.Result
	if res, err = tx.Exec(updateModelSQL, model.Params()...); err != nil {
		return dbe(err)
	}

	if rows, _ := res.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) UpdateModel(ctx context.Context, model *models.Model) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateModel(ctx, model); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const deleteModelSQL = `
DELETE FROM models
WHERE id = :id
`

func deleteModel(tx *sql.Tx, id ulid.ULID) (err error) {
	var res sql.Result
	if res, err = tx.Exec(deleteModelSQL, sql.Named("id", id)); err != nil {
		return dbe(err)
	}

	if rows, _ := res.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) DeleteModel(ctx context.Context, id ulid.ULID) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteModel(ctx, id); err != nil {
		return err
	}

	tx.Commit()
	return nil
}
