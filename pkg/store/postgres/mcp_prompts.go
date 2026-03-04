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
// MCP Prompt Transaction Methods
//===========================================================================

const (
	listMCPPromptsSQL = "SELECT id, integration_id, meta, name, title, description, arguments, created, modified FROM mcp_prompts WHERE integration_id=$1"
)

func (t *Tx) ListMCPPrompts(integrationID ulid.ULID, page *models.ULIDCursor) (out *models.MCPPromptPage, err error) {
	span, spanClose := t.Span("listMCPPrompts")
	defer func() { spanClose(err) }()

	// TODO: Handle pagination
	out = &models.MCPPromptPage{
		Prompts: make([]*models.MCPPrompt, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listMCPPromptsSQL, integrationID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		prompt := &models.MCPPrompt{}
		if err = prompt.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Prompts = append(out.Prompts, prompt)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("prompts.count", len(out.Prompts)))
	return out, nil
}

const (
	createMCPPromptSQL = "INSERT INTO mcp_prompts (id, integration_id, meta, name, title, description, arguments, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)"
)

func (t *Tx) CreateMCPPrompt(in *models.MCPPrompt) (err error) {
	_, spanClose := t.Span("createMCPPrompt")
	defer func() { spanClose(err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return dbe(err)
	}

	if _, err = t.Exec(createMCPPromptSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveMCPPromptByIDSQL = "SELECT id, integration_id, meta, name, title, description, arguments, created, modified FROM mcp_prompts WHERE id=$1"
)

func (t *Tx) RetrieveMCPPrompt(promptID ulid.ULID) (out *models.MCPPrompt, err error) {
	_, spanClose := t.Span("retrieveMCPPrompt")
	defer func() { spanClose(err) }()

	if promptID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.MCPPrompt{}
	if err = out.Scan(t.QueryRow(retrieveMCPPromptByIDSQL, promptID)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateMCPPromptSQL = "UPDATE mcp_prompts SET meta=$1, name=$2, title=$3, description=$4, arguments=$5, modified=$6 WHERE id=$7"
)

func (t *Tx) UpdateMCPPrompt(in *models.MCPPrompt) (err error) {
	_, spanClose := t.Span("updateMCPPrompt")
	defer func() { spanClose(err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return dbe(err)
	}

	var result sql.Result
	if result, err = t.Exec(updateMCPPromptSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteMCPPromptSQL = "DELETE FROM mcp_prompts WHERE id=$1"
)

func (t *Tx) DeleteMCPPrompt(promptID ulid.ULID) (err error) {
	_, spanClose := t.Span("deleteMCPPrompt")
	defer func() { spanClose(err) }()

	if promptID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteMCPPromptSQL, promptID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// MCP Prompt Store Methods
//===========================================================================

func (s *Store) ListMCPPrompts(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (out *models.MCPPromptPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListMCPPrompts(integrationID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) CreateMCPPrompt(ctx context.Context, in *models.MCPPrompt) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateMCPPrompt(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveMCPPrompt(ctx context.Context, promptID ulid.ULID) (out *models.MCPPrompt, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveMCPPrompt(promptID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateMCPPrompt(ctx context.Context, in *models.MCPPrompt) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateMCPPrompt(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteMCPPrompt(ctx context.Context, promptID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteMCPPrompt(promptID); err != nil {
		return err
	}

	return tx.Commit()
}
