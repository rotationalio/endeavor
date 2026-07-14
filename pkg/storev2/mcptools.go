package store

// Implements store and transaction operations for the MCPTool model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/crud"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListMCPTools(filter filter.ListFilter) (tidal.Cursor[*models.MCPTool], error) {
	if b, ok := tx.Tx.(MCPToolStore); ok {
		return b.ListMCPTools(filter)
	}
	return crud.MCPTools.List(tx.Tx, filter)
}

func (tx *Txn) CreateMCPTool(tool *models.MCPTool) (sql.Result, error) {
	if b, ok := tx.Tx.(MCPToolStore); ok {
		return b.CreateMCPTool(tool)
	}
	return crud.MCPTools.Create(tx.Tx, tool)
}

func (tx *Txn) RetrieveMCPTool(id ulid.ULID) (*models.MCPTool, error) {
	if b, ok := tx.Tx.(MCPToolStore); ok {
		return b.RetrieveMCPTool(id)
	}
	return crud.MCPTools.Retrieve(tx.Tx, sql.Named("id", id))
}

// LoadMCPToolAssociations populates the in-memory integration and schema
// associations for the provided tools within the current transaction.
func (tx *Txn) LoadMCPToolAssociations(tools []*models.MCPTool, integration *models.Integration) error {
	schemas := make(map[ulid.ULID]*models.Schema)
	integrations := make(map[ulid.ULID]*models.Integration)
	if integration != nil {
		integrations[integration.ID] = integration
	}
	retrieveSchema := func(id ulid.ULID) (*models.Schema, error) {
		if schema, ok := schemas[id]; ok {
			return schema, nil
		}

		schema, err := tx.RetrieveSchema(id)
		if err != nil {
			return nil, err
		}
		schemas[id] = schema
		return schema, nil
	}

	for _, tool := range tools {
		if tool == nil {
			continue
		}

		tool.Integration = nil
		tool.InputSchema = nil
		tool.OutputSchema = nil

		if !tool.IntegrationID.IsZero() {
			if parent, ok := integrations[tool.IntegrationID]; ok {
				tool.Integration = parent
			} else {
				parent, err := tx.RetrieveIntegration(tool.IntegrationID)
				if err != nil {
					return err
				}
				integrations[tool.IntegrationID] = parent
				tool.Integration = parent
			}
		}

		if tool.InputSchemaID.Valid {
			schema, err := retrieveSchema(tool.InputSchemaID.ULID)
			if err != nil {
				return err
			}
			tool.InputSchema = schema
		}

		if tool.OutputSchemaID.Valid {
			schema, err := retrieveSchema(tool.OutputSchemaID.ULID)
			if err != nil {
				return err
			}
			tool.OutputSchema = schema
		}
	}
	return nil
}

func (tx *Txn) UpdateMCPTool(tool *models.MCPTool) error {
	if b, ok := tx.Tx.(MCPToolStore); ok {
		return b.UpdateMCPTool(tool)
	}
	return crud.MCPTools.Update(tx.Tx, tool)
}

func (tx *Txn) DeleteMCPTool(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(MCPToolStore); ok {
		return b.DeleteMCPTool(id)
	}
	return crud.MCPTools.Delete(tx.Tx, sql.Named("id", id))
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
		if terr == nil {
			terr = tx.LoadMCPToolAssociations([]*models.MCPTool{tool}, nil)
		}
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
