package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCP Server Transaction Methods
//===========================================================================

const (
	listMCPServersSQL = "SELECT tool_id, server_type, stdio_params, remote_params, protocol_version, capabilities, server_info, instructions, created, modified FROM mcp_servers"
)

func (t *Tx) ListMCPServers(page *models.ULIDCursor) (out *models.MCPServerPage, err error) {
	// TODO: handle pagination with page cursor
	out = &models.MCPServerPage{
		MCPServers: make([]*models.MCPServer, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listMCPServersSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		mcp := &models.MCPServer{}
		if err = mcp.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.MCPServers = append(out.MCPServers, mcp)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	createMCPServerSQL = "INSERT INTO mcp_servers (tool_id, server_type, stdio_params, remote_params, protocol_version, capabilities, server_info, instructions) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)"
)

func (t *Tx) CreateMCPServer(in *models.MCPServer) (err error) {
	if in.ToolID.IsZero() {
		return errors.ErrMissingAssociation
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createMCPServerSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveMCPServerByToolIDSQL = "SELECT tool_id, server_type, stdio_params, remote_params, protocol_version, capabilities, server_info, instructions, created, modified FROM mcp_servers WHERE tool_id=$1"
)

func (t *Tx) RetrieveMCPServer(toolID ulid.ULID) (out *models.MCPServer, err error) {
	if toolID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.MCPServer{}
	if err = out.Scan(t.QueryRow(retrieveMCPServerByToolIDSQL, toolID)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateMCPServerSQL = "UPDATE mcp_servers SET server_type=$1, stdio_params=$2, remote_params=$3, protocol_version=$4, capabilities=$5, server_info=$6, instructions=$7, modified=NOW() WHERE tool_id=$8"
)

func (t *Tx) UpdateMCPServer(in *models.MCPServer) (err error) {
	if in.ToolID.IsZero() {
		return errors.ErrMissingAssociation
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateMCPServerSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteMCPServerSQL = "DELETE FROM mcp_servers WHERE tool_id=$1"
)

func (t *Tx) DeleteMCPServer(toolID ulid.ULID) (err error) {
	if toolID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteMCPServerSQL, toolID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// MCP Server Store Methods
//===========================================================================

func (s *Store) ListMCPServers(ctx context.Context, page *models.ULIDCursor) (out *models.MCPServerPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListMCPServers(page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateMCPServer(ctx context.Context, in *models.MCPServer) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateMCPServer(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveMCPServer(ctx context.Context, toolID ulid.ULID) (out *models.MCPServer, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveMCPServer(toolID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) UpdateMCPServer(ctx context.Context, in *models.MCPServer) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateMCPServer(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteMCPServer(ctx context.Context, toolID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteMCPServer(toolID); err != nil {
		return err
	}

	return tx.Commit()
}
