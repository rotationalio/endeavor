package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Tool Transaction Methods
//===========================================================================

const (
	listToolsSQL = "SELECT id, name, slug, description, type, status, created, modified FROM tools"
)

func (t *Tx) ListTools(page *models.ULIDCursor) (out *models.ToolPage, err error) {
	// TODO: handle pagination
	out = &models.ToolPage{
		Tools: make([]*models.Tool, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listToolsSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		tool := &models.Tool{}
		if err = tool.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Tools = append(out.Tools, tool)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	createToolSQL = "INSERT INTO tools (id, name, slug, description, type, status, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)"
)

func (t *Tx) CreateTool(in *models.Tool) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createToolSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveToolByIDSQL   = "SELECT id, name, slug, description, type, status, created, modified FROM tools WHERE id=$1"
	retrieveToolBySlugSQL = "SELECT id, name, slug, description, type, status, created, modified FROM tools WHERE slug=$1"
)

func (t *Tx) RetrieveTool(identifier any) (out *models.Tool, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil, errors.ErrMissingID
		}

		stmt = retrieveToolByIDSQL
		arg = v
	case string:
		if v == "" {
			return nil, errors.ErrMissingID
		}

		stmt = retrieveToolBySlugSQL
		arg = v
	default:
		return nil, errors.ErrInvalidIdentifier
	}

	out = &models.Tool{}
	if err = out.Scan(t.QueryRow(stmt, arg)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateToolSQL = "UPDATE tools SET name=$1, slug=$2, description=$3, type=$4, status=$5, modified=$6 WHERE id=$7"
)

func (t *Tx) UpdateTool(in *models.Tool) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateToolSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteToolSQL = "DELETE FROM tools WHERE id=$1"
)

func (t *Tx) DeleteTool(toolID ulid.ULID) (err error) {
	if toolID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteToolSQL, toolID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Tool Store Methods
//===========================================================================

func (s *Store) ListTools(ctx context.Context, page *models.ULIDCursor) (out *models.ToolPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListTools(page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateTool(ctx context.Context, in *models.Tool) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateTool(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveTool(ctx context.Context, identifier any) (out *models.Tool, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveTool(identifier); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateTool(ctx context.Context, in *models.Tool) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateTool(in); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) DeleteTool(ctx context.Context, toolID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteTool(toolID); err != nil {
		return err
	}
	return tx.Commit()
}
