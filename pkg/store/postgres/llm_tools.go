package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// LLM Tool Transaction Methods
//===========================================================================

const (
	listLLMToolsSQL = "SELECT id, name, slug, description, type, status, icon, created, modified FROM llm_tools"
)

func (t *Tx) ListLLMTools(page *models.ULIDCursor) (out *models.LLMToolPage, err error) {
	// TODO: handle pagination
	out = &models.LLMToolPage{
		LLMTools: make([]*models.LLMTool, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listLLMToolsSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		llmTool := &models.LLMTool{}
		if err = llmTool.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.LLMTools = append(out.LLMTools, llmTool)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	createLLMToolSQL = "INSERT INTO llm_tools (id, name, slug, description, type, status, icon, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)"
)

func (t *Tx) CreateLLMTool(in *models.LLMTool) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	if _, err = t.Exec(createLLMToolSQL, in.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

const (
	retrieveLLMToolByIDSQL   = "SELECT id, name, slug, description, type, status, icon, created, modified FROM llm_tools WHERE id=$1"
	retrieveLLMToolBySlugSQL = "SELECT id, name, slug, description, type, status, icon, created, modified FROM llm_tools WHERE slug=$1"
)

func (t *Tx) RetrieveLLMTool(identifier any) (out *models.LLMTool, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil, errors.ErrMissingID
		}

		stmt = retrieveLLMToolByIDSQL
		arg = v
	case string:
		if v == "" {
			return nil, errors.ErrMissingID
		}

		stmt = retrieveLLMToolBySlugSQL
		arg = v
	default:
		return nil, errors.ErrInvalidIdentifier
	}

	out = &models.LLMTool{}
	if err = out.Scan(t.QueryRow(stmt, arg)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateLLMToolSQL = "UPDATE llm_tools SET name=$1, slug=$2, description=$3, type=$4, status=$5, icon=$6, modified=$7 WHERE id=$8"
)

func (t *Tx) UpdateLLMTool(in *models.LLMTool) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateLLMToolSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteLLMToolSQL = "DELETE FROM llm_tools WHERE id=$1"
)

func (t *Tx) DeleteLLMTool(llmToolID ulid.ULID) (err error) {
	if llmToolID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteLLMToolSQL, llmToolID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// LLM Tool Store Methods
//===========================================================================

func (s *Store) ListLLMTools(ctx context.Context, page *models.ULIDCursor) (out *models.LLMToolPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListLLMTools(page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateLLMTool(ctx context.Context, in *models.LLMTool) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateLLMTool(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveLLMTool(ctx context.Context, identifier any) (out *models.LLMTool, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveLLMTool(identifier); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateLLMTool(ctx context.Context, in *models.LLMTool) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateLLMTool(in); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) DeleteLLMTool(ctx context.Context, llmToolID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteLLMTool(llmToolID); err != nil {
		return err
	}
	return tx.Commit()
}
