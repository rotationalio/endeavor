package postgres

import (
	"context"
	"database/sql"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCP Tool Transaction Methods
//===========================================================================

const (
	listMCPToolsSQL = "SELECT id, integration_id, meta, description, name, title, input_schema, output_schema, annotations, created, modified FROM mcp_tools_v1 WHERE integration_id=$1"
)

func (t *Tx) ListMCPTools(integrationID ulid.ULID, page *models.ULIDCursor) (out *models.MCPToolPage, err error) {
	span, spanEnd := t.Span("listMCPTools", concatAttrs(teltrace.UlidAttrs("integration.id", integrationID), ulidCursorAttrs(page))...)
	defer func() { spanEnd("listed MCP tools", err) }()

	// TODO: Handle pagination
	out = &models.MCPToolPage{
		Tools: make([]*models.MCPTool, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listMCPToolsSQL, integrationID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		tool := &models.MCPTool{}
		if err = tool.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Tools = append(out.Tools, tool)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("tools.count", len(out.Tools)))
	return out, nil
}

const (
	createMCPToolSQL = "INSERT INTO mcp_tools_v1 (id, integration_id, meta, description, name, title, input_schema, output_schema, annotations, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)"
)

func (t *Tx) CreateMCPTool(in *models.MCPTool) (err error) {
	span, spanEnd := t.Span("createMCPTool", teltrace.UlidAttrs("integration.id", in.IntegrationID)...)
	defer func() { spanEnd("created MCP tool", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return dbe(err)
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("mcp_tool.id", in.ID), teltrace.UlidAttrs("integration.id", in.IntegrationID))...)

	if _, err = t.Exec(createMCPToolSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveMCPToolByIDSQL = "SELECT id, integration_id, meta, description, name, title, input_schema, output_schema, annotations, created, modified FROM mcp_tools_v1 WHERE id=$1"
)

func (t *Tx) RetrieveMCPTool(toolID ulid.ULID) (out *models.MCPTool, err error) {
	span, spanEnd := t.Span("retrieveMCPTool", teltrace.UlidAttrs("mcp_tool.id", toolID)...)
	defer func() { spanEnd("retrieved MCP tool", err) }()

	if toolID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.MCPTool{}
	if err = out.Scan(t.QueryRow(retrieveMCPToolByIDSQL, toolID)); err != nil {
		return nil, dbe(err)
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("mcp_tool.id", out.ID), teltrace.UlidAttrs("integration.id", out.IntegrationID))...)
	return out, nil
}

const (
	updateMCPToolSQL = "UPDATE mcp_tools_v1 SET meta=$1, description=$2, name=$3, title=$4, input_schema=$5, output_schema=$6, annotations=$7, modified=$8 WHERE id=$9"
)

func (t *Tx) UpdateMCPTool(in *models.MCPTool) (err error) {
	_, spanEnd := t.Span("updateMCPTool", concatAttrs(teltrace.UlidAttrs("mcp_tool.id", in.ID), teltrace.UlidAttrs("integration.id", in.IntegrationID))...)
	defer func() { spanEnd("updated MCP tool", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return dbe(err)
	}

	var result sql.Result
	if result, err = t.Exec(updateMCPToolSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteMCPToolSQL = "DELETE FROM mcp_tools_v1 WHERE id=$1"
)

func (t *Tx) DeleteMCPTool(toolID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteMCPTool", teltrace.UlidAttrs("mcp_tool.id", toolID)...)
	defer func() { spanEnd("deleted MCP tool", err) }()

	if toolID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteMCPToolSQL, toolID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// MCP Tool Store methods
//===========================================================================

func (s *Store) ListMCPTools(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (out *models.MCPToolPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListMCPTools(integrationID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) CreateMCPTool(ctx context.Context, in *models.MCPTool) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateMCPTool(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveMCPTool(ctx context.Context, toolID ulid.ULID) (out *models.MCPTool, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveMCPTool(toolID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) UpdateMCPTool(ctx context.Context, in *models.MCPTool) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateMCPTool(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteMCPTool(ctx context.Context, toolID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteMCPTool(toolID); err != nil {
		return err
	}

	return tx.Commit()
}
