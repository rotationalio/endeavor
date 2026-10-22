package adapter

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

var (
	_ mcp.ToolStore     = (*Storage)(nil)
	_ mcp.UsageRecorder = (*Storage)(nil)
)

// LoadTools loads the selected tools records.
func (s *Storage) LoadTools(ctx context.Context, ids []mcp.ToolID) (records []mcp.ToolRecord, err error) {
	records = make([]mcp.ToolRecord, 0, len(ids))
	if len(ids) == 0 {
		return records, nil
	}

	err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		tools := make([]*models.MCPTool, 0, len(ids))
		for _, id := range ids {
			tool, err := tx.RetrieveMCPTool(id)
			if err != nil {
				return fmt.Errorf("retrieve MCP tool %s: %w", id, err)
			}
			if tool == nil {
				return fmt.Errorf("MCP tool %s was not found", id)
			}
			tools = append(tools, tool)
		}

		if err := tx.LoadMCPToolAssociations(tools, nil); err != nil {
			return fmt.Errorf("load selected MCP tool associations: %w", err)
		}

		for _, tool := range tools {
			record, err := toolRecord(tool, tool.Integration)
			if err != nil {
				return fmt.Errorf("load MCP tool %s: %w", tool.ID, err)
			}
			records = append(records, record)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

// ExperimentTools loads an experiment's selected tool IDs.
func (s *Storage) ExperimentTools(ctx context.Context, id ulid.ULID) ([]mcp.ToolID, error) {
	return s.selectedTools(ctx, "experiment_tools", "experiment_id", id)
}

// ReleaseTools loads a release's selected tool IDs.
func (s *Storage) ReleaseTools(ctx context.Context, id ulid.ULID) ([]mcp.ToolID, error) {
	return s.selectedTools(ctx, "release_tools", "release_id", id)
}

// RecordToolUsage saves tool usage for MCP servers atomically.
func (s *Storage) RecordToolUsage(ctx context.Context, usage []mcp.ToolUsage) error {
	if len(usage) == 0 {
		return nil
	}

	return s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		for _, item := range usage {
			if item.ServerID.IsZero() {
				return errors.New("MCP tool usage has no server ID")
			}

			delta := &models.Usage{Invocations: item.Invocations, Errors: item.Errors}
			for _, latency := range item.Latencies {
				delta.Latency.Update(latency)
			}
			if err := tx.RecordToolUsage(item.ServerID, delta); err != nil {
				return fmt.Errorf("record MCP tool usage for server %s: %w", item.ServerID, err)
			}
		}
		return nil
	})
}

// toolRecord translates a persisted tool and its configured server into the
// neutral runtime contract.
func toolRecord(tool *models.MCPTool, integration *models.Integration) (mcp.ToolRecord, error) {
	if tool == nil || tool.ID.IsZero() {
		return mcp.ToolRecord{}, errors.New("MCP tool record is missing its ID")
	}
	if tool.IsDeprecated {
		return mcp.ToolRecord{}, fmt.Errorf("MCP tool %s is deprecated", tool.ID)
	}
	if integration == nil || integration.ID.IsZero() || integration.ID != tool.IntegrationID {
		return mcp.ToolRecord{}, fmt.Errorf("MCP tool %s has no valid integration", tool.ID)
	}

	var schema []byte
	if tool.InputSchema != nil {
		if tool.InputSchema.Data.Valid {
			schema = []byte(tool.InputSchema.Data.String)
		} else if tool.InputSchema.URI.Valid && tool.InputSchema.URI.String != "" {
			return mcp.ToolRecord{}, fmt.Errorf("MCP tool %s input schema has no stored data", tool.ID)
		}
	}

	return mcp.ToolRecord{
		Tool: mcp.Tool{
			ID:          tool.ID,
			ServerName:  integration.Name,
			Name:        tool.Name,
			Description: tool.Description.String,
			InputSchema: append([]byte(nil), schema...),
		},
		ServerID: integration.ID,
	}, nil
}

// selectedTools returns tool IDs associated with one experiment or release.
func (s *Storage) selectedTools(ctx context.Context, table, scopeColumn string, id ulid.ULID) (ids []mcp.ToolID, err error) {
	query := fmt.Sprintf("SELECT tool_id FROM %s WHERE %s = :id ORDER BY created, tool_id", table, scopeColumn)
	ids = make([]mcp.ToolID, 0)
	err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		rows, err := tx.Query(query, sql.Named("id", id))
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var toolID mcp.ToolID
			if err := rows.Scan(&toolID); err != nil {
				return err
			}
			ids = append(ids, toolID)
		}
		return rows.Err()
	})
	return ids, err
}
