package adapter

import (
	"context"
	"database/sql"
	"fmt"

	clientauth "go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	clienttypes "go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	rootstore "go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Catalog Read
//=============================================================================

// LoadCatalog returns the complete stored capability catalog for an integration.
func (s *Storage) LoadCatalog(ctx context.Context, integrationID ulid.ULID) (snapshot catalog.Snapshot, err error) {
	err = s.store.WithReadOnly(ctx, func(tx *rootstore.Txn) error {
		tools, err := loadTools(tx, integrationID)
		if err != nil {
			return err
		}
		resources, err := loadResources(tx, integrationID)
		if err != nil {
			return err
		}
		prompts, err := loadPrompts(tx, integrationID)
		if err != nil {
			return err
		}

		snapshot.Tools, err = catalogTools(tx, tools)
		if err != nil {
			return err
		}
		snapshot.Resources, err = catalogResources(tx, resources)
		if err != nil {
			return err
		}
		snapshot.Prompts, err = catalogPrompts(tx, prompts)
		return err
	})
	return snapshot, err
}

// loadTools returns all tools and their schema associations for one integration.
func loadTools(tx *rootstore.Txn, integrationID ulid.ULID) ([]*models.MCPTool, error) {
	cursor, err := tx.ListMCPTools(filter.Where("integration_id", filter.Eq, integrationID))
	if err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	tools, err := cursor.List()
	if err != nil {
		return nil, err
	}
	if err := tx.LoadMCPToolAssociations(tools, nil); err != nil {
		return nil, err
	}
	return tools, nil
}

// loadResources returns all resources for one integration.
func loadResources(tx *rootstore.Txn, integrationID ulid.ULID) ([]*models.MCPResource, error) {
	cursor, err := tx.ListMCPResources(filter.Where("integration_id", filter.Eq, integrationID))
	if err != nil {
		return nil, err
	}
	defer cursor.CloseRows()
	return cursor.List()
}

// loadPrompts returns all prompts for one integration.
func loadPrompts(tx *rootstore.Txn, integrationID ulid.ULID) ([]*models.MCPPrompt, error) {
	cursor, err := tx.ListMCPPrompts(filter.Where("integration_id", filter.Eq, integrationID))
	if err != nil {
		return nil, err
	}
	defer cursor.CloseRows()
	return cursor.List()
}

//=============================================================================
// Catalog Write
//=============================================================================

// ApplyCatalog atomically stores a complete catalog reconciliation plan.
func (s *Storage) ApplyCatalog(ctx context.Context, integrationID ulid.ULID, plan catalog.Plan) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		if err := applyTools(tx, integrationID, plan.Tools); err != nil {
			return err
		}
		if err := applyResources(tx, integrationID, plan.Resources); err != nil {
			return err
		}
		if err := applyPrompts(tx, integrationID, plan.Prompts); err != nil {
			return err
		}
		return applyIntegration(tx, integrationID, plan.Integration)
	})
}

// applyTools applies every planned tool lifecycle change.
func applyTools(tx *rootstore.Txn, integrationID ulid.ULID, plan catalog.CollectionPlan[catalog.Tool]) error {
	return applyCollection(
		plan,
		func(tool catalog.Tool) error {
			return createTool(tx, integrationID, tool)
		},
		func(change catalog.Update[catalog.Tool]) error {
			return updateTool(tx, integrationID, change)
		},
		func(tool catalog.Tool) error {
			return setToolDeprecated(tx, tool.State.ID, false)
		},
		func(tool catalog.Tool) error {
			return setToolDeprecated(tx, tool.State.ID, true)
		},
		func(tool catalog.Tool) error {
			return deleteTool(tx, tool.State.ID)
		},
	)
}

// applyResources applies every planned resource lifecycle change.
func applyResources(tx *rootstore.Txn, integrationID ulid.ULID, plan catalog.CollectionPlan[catalog.Resource]) error {
	return applyCollection(
		plan,
		func(resource catalog.Resource) error {
			return createResource(tx, integrationID, resource)
		},
		func(change catalog.Update[catalog.Resource]) error {
			return updateResource(tx, integrationID, change)
		},
		func(resource catalog.Resource) error {
			return setResourceDeprecated(tx, resource.State.ID, false)
		},
		func(resource catalog.Resource) error {
			return setResourceDeprecated(tx, resource.State.ID, true)
		},
		func(resource catalog.Resource) error {
			return deleteResource(tx, resource.State.ID)
		},
	)
}

// applyPrompts applies every planned prompt lifecycle change.
func applyPrompts(tx *rootstore.Txn, integrationID ulid.ULID, plan catalog.CollectionPlan[catalog.Prompt]) error {
	return applyCollection(
		plan,
		func(prompt catalog.Prompt) error {
			return createPrompt(tx, integrationID, prompt)
		},
		func(change catalog.Update[catalog.Prompt]) error {
			return updatePrompt(tx, integrationID, change)
		},
		func(prompt catalog.Prompt) error {
			return setPromptDeprecated(tx, prompt.State.ID, false)
		},
		func(prompt catalog.Prompt) error {
			return setPromptDeprecated(tx, prompt.State.ID, true)
		},
		func(prompt catalog.Prompt) error {
			return deletePrompt(tx, prompt.State.ID)
		},
	)
}

// applyCollection applies a type's create, update, revive, deprecate, and
// delete actions in a predictable order.
func applyCollection[T any](
	plan catalog.CollectionPlan[T],
	create func(T) error,
	update func(catalog.Update[T]) error,
	revive func(T) error,
	deprecate func(T) error,
	delete func(T) error,
) error {
	for _, capability := range plan.Create {
		if err := create(capability); err != nil {
			return err
		}
	}
	for _, change := range plan.Update {
		if err := update(change); err != nil {
			return err
		}
	}
	for _, capability := range plan.Revive {
		if err := revive(capability); err != nil {
			return err
		}
	}
	for _, capability := range plan.Deprecate {
		if err := deprecate(capability); err != nil {
			return err
		}
	}
	for _, capability := range plan.Delete {
		if err := delete(capability); err != nil {
			return err
		}
	}
	return nil
}

// applyIntegration stores the server metadata after every capability change is valid.
func applyIntegration(tx *rootstore.Txn, integrationID ulid.ULID, source catalog.Integration) error {
	integration, err := tx.RetrieveIntegration(integrationID)
	if err != nil {
		return err
	}
	if integration == nil {
		return fmt.Errorf("MCP integration %s does not exist", integrationID)
	}
	if err := updateIntegrationFromCatalog(integration, source); err != nil {
		return err
	}
	if integration.AuthType == clientauth.TypeUnknown {
		integration.AuthType = clientauth.TypeNone
	}
	integration.Status = clienttypes.StatusConnected
	return tx.UpdateIntegration(integration)
}

//=============================================================================
// Capability Reference Checks
//=============================================================================

var capabilityReferenceSQL = map[catalog.Kind][]string{
	catalog.KindTool: {
		"SELECT EXISTS (SELECT 1 FROM experiment_tools WHERE tool_id = :id)",
		"SELECT EXISTS (SELECT 1 FROM release_tools WHERE tool_id = :id)",
	},
	catalog.KindResource: {
		"SELECT EXISTS (SELECT 1 FROM experiment_resources WHERE resource_id = :id)",
		"SELECT EXISTS (SELECT 1 FROM release_resources WHERE resource_id = :id)",
	},
	catalog.KindPrompt: {
		"SELECT EXISTS (SELECT 1 FROM experiment_prompts WHERE prompt_id = :id)",
		"SELECT EXISTS (SELECT 1 FROM release_prompts WHERE prompt_id = :id)",
	},
}

// isReferenced reports whether an experiment or release still selects a capability.
func isReferenced(tx *rootstore.Txn, kind catalog.Kind, id ulid.ULID) (bool, error) {
	for _, query := range capabilityReferenceSQL[kind] {
		var exists bool
		if err := tx.QueryRow(query, sql.Named("id", id)).Scan(&exists); err != nil {
			return false, err
		}
		if exists {
			return true, nil
		}
	}
	return false, nil
}
