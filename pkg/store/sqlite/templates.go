package sqlite

import (
	"context"
	"database/sql"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

const listPromptTemplatesSQL = `
SELECT p.id, p.task_id, p.created, p.modified, count(m.id) as num_messages
FROM prompt_templates p
LEFT JOIN message_templates m ON p.id = m.prompt_template_id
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
		if err = promptTemplate.ScanWithCount(rows); err != nil {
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
INSERT INTO prompt_templates (id, task_id, created, modified)
VALUES (:id, :task_id, :created, :modified)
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
SET modified = :modified
WHERE id = :id
`

func updatePromptTemplate(tx *sql.Tx, promptTemplate *models.PromptTemplate) (err error) {
	if _, err = tx.Exec(updatePromptTemplateSQL, promptTemplate.Params()...); err != nil {
		return dbe(err)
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
	if _, err = tx.Exec(deletePromptTemplateSQL, sql.Named("id", id)); err != nil {
		return dbe(err)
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

const listMessageTemplatesSQL = `
SELECT m.id, m.prompt_template_id, m.idx, m.role, m.content, m.type, m.created, m.modified
FROM message_templates m
WHERE m.prompt_template_id = :prompt_template_id
ORDER BY m.idx ASC
`

func listMessageTemplates(tx *sql.Tx, promptTemplate *models.PromptTemplate) (err error) {
	var rows *sql.Rows
	if rows, err = tx.Query(listMessageTemplatesSQL, sql.Named("prompt_template_id", promptTemplate.ID)); err != nil {
		return dbe(err)
	}
	defer rows.Close()

	messages := make([]*models.MessageTemplate, 0)
	for rows.Next() {
		message := &models.MessageTemplate{}
		if err = message.Scan(rows); err != nil {
			return dbe(err)
		}
		message.SetPromptTemplate(promptTemplate)
		messages = append(messages, message)
	}

	promptTemplate.SetMessages(messages)
	return nil
}

func (s *Store) ListMessageTemplates(ctx context.Context, promptTemplate *models.PromptTemplate) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.ListMessageTemplates(ctx, promptTemplate); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const createMessageTemplateSQL = `
INSERT INTO message_templates (id, prompt_template_id, idx, role, content, type, created, modified)
VALUES (:id, :prompt_template_id, :idx, :role, :content, :type, :created, :modified)
`

func createMessageTemplate(tx *sql.Tx, message *models.MessageTemplate) (err error) {
	if _, err = tx.Exec(createMessageTemplateSQL, message.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreateMessageTemplate(ctx context.Context, message *models.MessageTemplate) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateMessageTemplate(ctx, message); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const getMessageTemplateSQL = `
SELECT *
FROM message_templates m
WHERE m.id = :id
`

func getMessageTemplate(tx *sql.Tx, id ulid.ULID) (message *models.MessageTemplate, err error) {
	message = &models.MessageTemplate{}
	if err = message.Scan(tx.QueryRow(getMessageTemplateSQL, sql.Named("id", id))); err != nil {
		return nil, dbe(err)
	}
	return message, nil
}

func (s *Store) GetMessageTemplate(ctx context.Context, id ulid.ULID) (message *models.MessageTemplate, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if message, err = tx.GetMessageTemplate(ctx, id); err != nil {
		return nil, err
	}

	tx.Commit()
	return message, nil
}

const updateMessageTemplateSQL = `
UPDATE message_templates
SET idx = :idx, role = :role, content = :content, type = :type, modified = :modified
WHERE id = :id
`

func updateMessageTemplate(tx *sql.Tx, message *models.MessageTemplate) (err error) {
	var result sql.Result
	if result, err = tx.Exec(updateMessageTemplateSQL, message.Params()...); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) UpdateMessageTemplate(ctx context.Context, message *models.MessageTemplate) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateMessageTemplate(ctx, message); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const deleteMessageTemplateSQL = `
DELETE FROM message_templates
WHERE id = :id
`

func deleteMessageTemplate(tx *sql.Tx, id ulid.ULID) (err error) {
	var result sql.Result
	if result, err = tx.Exec(deleteMessageTemplateSQL, sql.Named("id", id)); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (s *Store) DeleteMessageTemplate(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteMessageTemplate(ctx, id); err != nil {
		return err
	}

	tx.Commit()
	return nil
}
