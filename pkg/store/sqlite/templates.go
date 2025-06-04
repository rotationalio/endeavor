package sqlite

import (
	"context"
	"database/sql"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

const listPromptTemplatesSQL = `
SELECT p.id, p.task_id, p.messages, p.created, p.modified
FROM prompt_templates p
WHERE p.task_id = :task_id
GROUP BY p.id
ORDER BY p.created DESC
`

func listPromptTemplates(tx *sql.Tx, task *models.Task) (err error) {
	var rows *sql.Rows
	if rows, err = tx.Query(listPromptTemplatesSQL, sql.Named("task_id", task.ID)); err != nil {
		return dbe(err)
	}
	defer rows.Close()

	promptTemplates := make([]*models.PromptTemplate, 0)
	for rows.Next() {
		promptTemplate := &models.PromptTemplate{}
		if err = promptTemplate.Scan(rows); err != nil {
			return dbe(err)
		}
		promptTemplate.SetTask(task)
		promptTemplates = append(promptTemplates, promptTemplate)
	}

	task.SetPromptTemplates(promptTemplates)
	return nil
}

func (s *Store) ListPromptTemplates(ctx context.Context, task *models.Task) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.ListPromptTemplates(ctx, task); err != nil {
		return err
	}

	return tx.Commit()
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
	var tx *Transaction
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
INSERT INTO prompt_templates (id, task_id, messages, created, modified)
VALUES (:id, :task_id, :messages, :created, :modified)
`

func createPromptTemplate(tx *sql.Tx, promptTemplate *models.PromptTemplate) (err error) {
	if _, err = tx.Exec(createPromptTemplateSQL, promptTemplate.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreatePromptTemplate(ctx context.Context, promptTemplate *models.PromptTemplate) (err error) {
	var tx *Transaction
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
SET messages = :messages, modified = :modified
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
	var tx *Transaction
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
	var tx *Transaction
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
