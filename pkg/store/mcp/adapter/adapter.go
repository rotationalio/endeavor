// Package adapter bridges the root store to the MCP persistence ports.
package adapter

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	"go.rtnl.ai/endeavor/pkg/store"
	mcpstore "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Storage adapts store transactions to the MCP storage contract.
type Storage struct {
	store *store.Store
}

// New constructs an MCP storage adapter over the root store.
func New(store *store.Store) *Storage {
	return &Storage{store: store}
}

var _ mcpstore.Storage = (*Storage)(nil)

//=============================================================================
// Simple Alias Operations
//=============================================================================

func (s *Storage) RetrieveIntegration(ctx context.Context, id ulid.ULID) (*models.Integration, error) {
	return s.store.RetrieveIntegration(ctx, id)
}

func (s *Storage) SetIntegrationStatus(ctx context.Context, id ulid.ULID, status types.Status) error {
	return s.store.UpdateIntegrationStatus(ctx, id, status)
}

// Records the authentication mechanism for an integration.
func (s *Storage) SetIntegrationAuthType(ctx context.Context, id ulid.ULID, authType auth.Type) error {
	return s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		integration, err := tx.RetrieveIntegration(id)
		if err != nil {
			return err
		}
		if integration == nil {
			return fmt.Errorf("MCP integration %s does not exist", id)
		}
		integration.AuthType = authType
		return tx.UpdateIntegration(integration)
	})
}

func (s *Storage) ListIntegrations(ctx context.Context) ([]*models.Integration, error) {
	return s.store.ListIntegrations(ctx, filter.New())
}

//=============================================================================
// LoadSelection
//=============================================================================

// String aliases for the persisted association scopes in [mcp.ScopeRef].
type scopeName string

const (
	scopeNameExperiment scopeName = "experiment"
	scopeNameRelease    scopeName = "release"
)

// LoadSelection loads the complete persisted capability records from one
// experiment, release, or explicit task capability selection using a read-only
// transaction.
func (s *Storage) LoadSelection(ctx context.Context, scope mcpstore.ScopeRef) (selection mcpstore.Selection, err error) {
	scopeCount := 0
	if scope.ExperimentID.Valid {
		scopeCount++
	}
	if scope.ReleaseID.Valid {
		scopeCount++
	}
	if scope.Capabilities != nil {
		scopeCount++
	}
	if scopeCount != 1 {
		return selection, fmt.Errorf("mcp: exactly one selection scope is required")
	}

	var scopeName scopeName
	switch {
	case scope.ExperimentID.Valid:
		scopeName = scopeNameExperiment
	case scope.ReleaseID.Valid:
		scopeName = scopeNameRelease
	}

	err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		var toolIDs, resourceIDs, promptIDs []ulid.ULID
		if scope.Capabilities != nil {
			toolIDs = append([]ulid.ULID(nil), scope.Capabilities.Tools...)
			resourceIDs = append([]ulid.ULID(nil), scope.Capabilities.Resources...)
			promptIDs = append([]ulid.ULID(nil), scope.Capabilities.Prompts...)
		} else {
			scopeID := scope.ExperimentID.ULID
			if scope.ReleaseID.Valid {
				scopeID = scope.ReleaseID.ULID
			}
			toolIDs, err = queryIDs(tx, scopeName, catalog.KindTool, scopeID)
			if err != nil {
				return err
			}
			resourceIDs, err = queryIDs(tx, scopeName, catalog.KindResource, scopeID)
			if err != nil {
				return err
			}
			promptIDs, err = queryIDs(tx, scopeName, catalog.KindPrompt, scopeID)
			if err != nil {
				return err
			}
		}

		var err error
		selection.Tools, err = retrieveTools(tx, toolIDs)
		if err != nil {
			return err
		}
		if err := tx.LoadMCPToolAssociations(selection.Tools, nil); err != nil {
			return err
		}
		selection.Resources, err = retrieveResources(tx, resourceIDs)
		if err != nil {
			return err
		}
		selection.Prompts, err = retrievePrompts(tx, promptIDs)
		if err != nil {
			return err
		}
		selection.Integrations, err = retrieveIntegrations(tx, selection)
		return err
	})
	return selection, err
}

func retrieveIntegrations(tx *store.Txn, selection mcpstore.Selection) ([]*models.Integration, error) {
	ids := make(map[ulid.ULID]struct{})
	for _, tool := range selection.Tools {
		if tool != nil {
			ids[tool.IntegrationID] = struct{}{}
		}
	}
	for _, resource := range selection.Resources {
		if resource != nil {
			ids[resource.IntegrationID] = struct{}{}
		}
	}
	for _, prompt := range selection.Prompts {
		if prompt != nil {
			ids[prompt.IntegrationID] = struct{}{}
		}
	}

	integrations := make([]*models.Integration, 0, len(ids))
	for id := range ids {
		integration, err := tx.RetrieveIntegration(id)
		if err != nil {
			return nil, err
		}
		if integration != nil {
			integrations = append(integrations, integration)
		}
	}
	return integrations, nil
}

func retrieveTools(tx *store.Txn, ids []ulid.ULID) ([]*models.MCPTool, error) {
	tools := make([]*models.MCPTool, 0, len(ids))
	for _, id := range ids {
		tool, err := tx.RetrieveMCPTool(id)
		if err != nil {
			return nil, err
		}
		if tool == nil {
			return nil, fmt.Errorf("mcp tool %s was not found", id)
		}
		tools = append(tools, tool)
	}
	return tools, nil
}

func retrieveResources(tx *store.Txn, ids []ulid.ULID) ([]*models.MCPResource, error) {
	resources := make([]*models.MCPResource, 0, len(ids))
	for _, id := range ids {
		resource, err := tx.RetrieveMCPResource(id)
		if err != nil {
			return nil, err
		}
		if resource == nil {
			return nil, fmt.Errorf("mcp resource %s was not found", id)
		}
		resources = append(resources, resource)
	}
	return resources, nil
}

func retrievePrompts(tx *store.Txn, ids []ulid.ULID) ([]*models.MCPPrompt, error) {
	prompts := make([]*models.MCPPrompt, 0, len(ids))
	for _, id := range ids {
		prompt, err := tx.RetrieveMCPPrompt(id)
		if err != nil {
			return nil, err
		}
		if prompt == nil {
			return nil, fmt.Errorf("mcp prompt %s was not found", id)
		}
		prompts = append(prompts, prompt)
	}
	return prompts, nil
}

const queryIDSQL = "SELECT %s FROM %s WHERE %s = :scope_id ORDER BY created"

// Returns the IDs of the given capability name in the given scope name.
func queryIDs(tx *store.Txn, scope scopeName, capability catalog.Kind, scopeID ulid.ULID) ([]ulid.ULID, error) {
	idColumn := string(capability) + "_id"
	table := string(scope) + "_" + string(capability) + "s"
	scopeColumn := string(scope) + "_id"

	rows, err := tx.Query(
		fmt.Sprintf(queryIDSQL, idColumn, table, scopeColumn),
		sql.Named("scope_id", scopeID),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]ulid.ULID, 0)
	for rows.Next() {
		var id ulid.ULID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
