package sqlite

import (
	"context"
	"database/sql"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/store/sql/txn"
	"go.rtnl.ai/ulid"
)

const listPromptTemplatesSQL = `
SELECT p.id, p.task_id, p.name, p.messages, p.created, p.modified
FROM prompt_templates p
WHERE p.task_id = :task_id
`

func listPromptTemplates(tx *sql.Tx, taskID ulid.ULID, prevPage *models.ULIDCursor) (out *models.PromptTemplatePage, err error) {
	sqlString := listPromptTemplatesSQL
	sqlParams := []any{sql.Named("task_id", taskID)}

	if prevPage != nil {
		sqlString, sqlParams = makePaginated(sqlString, "p.id", prevPage, sqlParams...)
	}

	var rows *sql.Rows
	if rows, err = tx.Query(sqlString, sqlParams...); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	numRows := uint32(0)
	templates := make([]*models.PromptTemplate, 0)
	for rows.Next() {
		// Don't include rows beyond the page size
		numRows++
		if prevPage != nil && numRows > prevPage.PageSize() {
			continue
		}

		promptTemplate := &models.PromptTemplate{}
		if err = promptTemplate.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		templates = append(templates, promptTemplate)
	}

	// Create cursor for the next page
	out = &models.PromptTemplatePage{
		PromptTemplates: templates,
	}
	if prevPage != nil {
		if len(templates) > 0 {
			out.Page = models.NewPage(prevPage, templates[0].ID, templates[len(templates)-1].ID, numRows)
		} else {
			out.Page = models.NewPage(prevPage, ulid.Null, ulid.Null, numRows)
		}
	}

	return out, nil
}

func (s *Store) ListPromptTemplates(ctx context.Context, taskID ulid.ULID, prevPage *models.ULIDCursor) (out *models.PromptTemplatePage, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListPromptTemplates(ctx, taskID, prevPage); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const getMultiplePromptTemplatesSQL = `
SELECT *
FROM prompt_templates p
`

func getMultiplePromptTemplates(tx *sql.Tx, ids []ulid.ULID) (promptTemplates []*models.PromptTemplate, err error) {
	if len(ids) == 0 {
		return nil, nil
	}

	query, params := makeNamedInClause(getMultiplePromptTemplatesSQL, "p.id", ids)

	var rows *sql.Rows
	if rows, err = tx.Query(query, params...); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	promptTemplates = make([]*models.PromptTemplate, 0)
	for rows.Next() {
		promptTemplate := &models.PromptTemplate{}
		if err = promptTemplate.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		promptTemplates = append(promptTemplates, promptTemplate)
	}

	if len(promptTemplates) != len(ids) {
		return nil, dberr.ErrMissingResults
	}

	return promptTemplates, nil
}

const getPromptTemplateSQL = `
SELECT *
FROM prompt_templates p
WHERE p.id = :id
`

func getPromptTemplate(tx *sql.Tx, id ulid.ULID) (promptTemplate *models.PromptTemplate, err error) {
	promptTemplate = &models.PromptTemplate{}
	if err = promptTemplate.Scan(tx.QueryRow(getPromptTemplateSQL, sql.Named("id", id))); err != nil {
		return nil, dbe(err)
	}

	return promptTemplate, nil
}

func (s *Store) GetPromptTemplate(ctx context.Context, id ulid.ULID) (promptTemplate *models.PromptTemplate, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if promptTemplate, err = tx.GetPromptTemplate(ctx, id); err != nil {
		return nil, err
	}

	tx.Commit()
	return promptTemplate, nil
}

const createPromptTemplateSQL = `
INSERT INTO prompt_templates (id, task_id, name, messages, created, modified)
VALUES (:id, :task_id, :name, :messages, :created, :modified)
`

func createPromptTemplate(tx *sql.Tx, promptTemplate *models.PromptTemplate) (err error) {
	if _, err = tx.Exec(createPromptTemplateSQL, promptTemplate.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreatePromptTemplate(ctx context.Context, promptTemplate *models.PromptTemplate) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreatePromptTemplate(ctx, promptTemplate); err != nil {
		return err
	}

	return tx.Commit()
}

const updatePromptTemplateSQL = `
UPDATE prompt_templates
SET name = :name, messages = :messages, modified = :modified
WHERE id = :id
`

func updatePromptTemplate(tx *sql.Tx, promptTemplate *models.PromptTemplate) (err error) {
	var result sql.Result
	if result, err = tx.Exec(updatePromptTemplateSQL, promptTemplate.Params()...); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) UpdatePromptTemplate(ctx context.Context, promptTemplate *models.PromptTemplate) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdatePromptTemplate(ctx, promptTemplate); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const deletePromptTemplateSQL = `
DELETE FROM prompt_templates
WHERE id = :id
`

func deletePromptTemplate(tx *sql.Tx, id ulid.ULID) (err error) {
	var result sql.Result
	if result, err = tx.Exec(deletePromptTemplateSQL, sql.Named("id", id)); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) DeletePromptTemplate(ctx context.Context, id ulid.ULID) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeletePromptTemplate(ctx, id); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const listTaskTemplatesSQL = `
SELECT *
FROM task_templates t
`

func listTaskTemplates(tx *sql.Tx, prevPage *models.ULIDCursor) (out *models.TaskTemplatePage, err error) {
	sqlString := listTaskTemplatesSQL
	sqlParams := []any{}

	if prevPage != nil {
		sqlString, sqlParams = makePaginated(sqlString, "t.id", prevPage, sqlParams...)
	}

	var rows *sql.Rows
	if rows, err = tx.Query(sqlString, sqlParams...); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	numRows := uint32(0)
	templates := make([]*models.TaskTemplate, 0)
	for rows.Next() {
		// Don't include rows beyond the page size
		numRows++
		if prevPage != nil && numRows > prevPage.PageSize() {
			continue
		}

		template := &models.TaskTemplate{}
		if err = template.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		templates = append(templates, template)
	}

	out = &models.TaskTemplatePage{
		TaskTemplates: templates,
	}
	if prevPage != nil {
		if len(templates) > 0 {
			out.Page = models.NewPage(prevPage, templates[0].ID, templates[len(templates)-1].ID, numRows)
		} else {
			out.Page = models.NewPage(prevPage, ulid.Null, ulid.Null, numRows)
		}
	}

	return out, nil
}

func (s *Store) ListTaskTemplates(ctx context.Context, prevPage *models.ULIDCursor) (out *models.TaskTemplatePage, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListTaskTemplates(ctx, prevPage); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const getTaskTemplateSQL = `
SELECT *
FROM task_templates t
WHERE t.id = :id
`

func getTaskTemplate(tx *sql.Tx, id ulid.ULID) (template *models.TaskTemplate, err error) {
	template = &models.TaskTemplate{}
	if err = template.Scan(tx.QueryRow(getTaskTemplateSQL, sql.Named("id", id))); err != nil {
		return nil, dbe(err)
	}

	return template, nil
}

func (s *Store) GetTaskTemplate(ctx context.Context, id ulid.ULID) (template *models.TaskTemplate, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if template, err = tx.GetTaskTemplate(ctx, id); err != nil {
		return nil, err
	}

	tx.Commit()
	return template, nil
}

const createTaskTemplateSQL = `
INSERT INTO task_templates (id, name, description, type, messages, metrics, model_parameters, created, modified)
VALUES (:id, :name, :description, :type, :messages, :metrics, :model_parameters, :created, :modified)
`

func createTaskTemplate(tx *sql.Tx, template *models.TaskTemplate) (err error) {
	if _, err = tx.Exec(createTaskTemplateSQL, template.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreateTaskTemplate(ctx context.Context, template *models.TaskTemplate) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateTaskTemplate(ctx, template); err != nil {
		return err
	}

	return tx.Commit()
}
