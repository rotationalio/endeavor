package store

// Implements store and transaction operations for the MCPTool model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var mcpTools *tidal.CRUD[*models.MCPTool] = tidal.New[*models.MCPTool]("mcp_tools")

//===========================================================================
// SQL Statements
//===========================================================================

// None defined yet.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListMCPTools(filter filter.ListFilter) (tidal.Cursor[*models.MCPTool], error) {
	if b, ok := tx.Tx.(MCPToolStore); ok {
		return b.ListMCPTools(filter)
	}
	return mcpTools.List(tx.Tx, filter)
}

func (tx *Txn) CreateMCPTool(tool *models.MCPTool) (sql.Result, error) {
	if b, ok := tx.Tx.(MCPToolStore); ok {
		return b.CreateMCPTool(tool)
	}
	return mcpTools.Create(tx.Tx, tool)
}

func (tx *Txn) RetrieveMCPTool(id ulid.ULID) (*models.MCPTool, error) {
	if b, ok := tx.Tx.(MCPToolStore); ok {
		return b.RetrieveMCPTool(id)
	}
	return mcpTools.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateMCPTool(tool *models.MCPTool) error {
	if b, ok := tx.Tx.(MCPToolStore); ok {
		return b.UpdateMCPTool(tool)
	}
	return mcpTools.Update(tx.Tx, tool)
}

func (tx *Txn) DeleteMCPTool(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(MCPToolStore); ok {
		return b.DeleteMCPTool(id)
	}
	return mcpTools.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListMCPTools(ctx context.Context, filter filter.ListFilter) (out []*models.MCPTool, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.MCPTool]
		if cursor, terr = tx.ListMCPTools(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateMCPTool(ctx context.Context, tool *models.MCPTool) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateMCPTool(tool)
		return err
	})
}

func (s *Store) RetrieveMCPTool(ctx context.Context, id ulid.ULID) (tool *models.MCPTool, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		tool, terr = tx.RetrieveMCPTool(id)
		return terr
	})
	return tool, err
}

func (s *Store) UpdateMCPTool(ctx context.Context, tool *models.MCPTool) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateMCPTool(tool)
	})
}

func (s *Store) DeleteMCPTool(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteMCPTool(id)
		return err
	})
}
