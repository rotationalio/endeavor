package adapter

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	rootstore "go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Stored Models to Catalog Records
//=============================================================================

//-----------------------------------------------------------------------------
// Capability Records
//-----------------------------------------------------------------------------

// catalogTools converts stored tool rows into catalog records.
func catalogTools(tx *rootstore.Txn, tools []*models.MCPTool) ([]catalog.Tool, error) {
	out := make([]catalog.Tool, 0, len(tools))
	for _, tool := range tools {
		if tool == nil {
			continue
		}
		referenced, err := isReferenced(tx, catalog.KindTool, tool.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, catalog.Tool{
			State: catalog.State{
				ID:         tool.ID,
				Deprecated: tool.IsDeprecated,
				Referenced: referenced,
			},
			Metadata:     rawJSON(tool.Meta),
			Name:         tool.Name,
			Title:        tool.Title,
			Description:  nullableStringValue(tool.Description),
			Annotations:  catalogToolAnnotations(tool.Annotations),
			InputSchema:  rawSchema(tool.InputSchema),
			OutputSchema: rawSchema(tool.OutputSchema),
		})
	}
	return out, nil
}

// catalogResources converts stored resource rows into catalog records.
func catalogResources(tx *rootstore.Txn, resources []*models.MCPResource) ([]catalog.Resource, error) {
	out := make([]catalog.Resource, 0, len(resources))
	for _, resource := range resources {
		if resource == nil {
			continue
		}
		referenced, err := isReferenced(tx, catalog.KindResource, resource.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, catalog.Resource{
			State: catalog.State{
				ID:         resource.ID,
				Deprecated: resource.IsDeprecated,
				Referenced: referenced,
			},
			Metadata:    rawJSON(resource.Meta),
			URI:         resource.URI,
			Name:        resource.Name,
			Title:       resource.Title,
			Description: nullableStringValue(resource.Description),
			MimeType:    string(resource.MimeType),
			Size:        resource.Size,
			Annotations: catalogResourceAnnotations(resource.Annotations),
		})
	}
	return out, nil
}

// catalogPrompts converts stored prompt rows into catalog records.
func catalogPrompts(tx *rootstore.Txn, prompts []*models.MCPPrompt) ([]catalog.Prompt, error) {
	out := make([]catalog.Prompt, 0, len(prompts))
	for _, prompt := range prompts {
		if prompt == nil {
			continue
		}
		referenced, err := isReferenced(tx, catalog.KindPrompt, prompt.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, catalog.Prompt{
			State: catalog.State{
				ID:         prompt.ID,
				Deprecated: prompt.IsDeprecated,
				Referenced: referenced,
			},
			Metadata:    rawJSON(prompt.Meta),
			Name:        prompt.Name,
			Title:       prompt.Title,
			Description: nullableStringValue(prompt.Description),
			Arguments:   catalogPromptArguments(prompt.Arguments),
		})
	}
	return out, nil
}

//-----------------------------------------------------------------------------
// Catalog Value Helpers
//-----------------------------------------------------------------------------

// rawJSON copies a nullable JSON value into a catalog record.
func rawJSON(value fields.NullJSONB) json.RawMessage {
	if !value.Valid {
		return nil
	}
	return append(json.RawMessage(nil), value.JSONB.Normalize()...)
}

// rawSchema copies a stored schema payload into a catalog record.
func rawSchema(schema *models.Schema) json.RawMessage {
	if schema == nil || !schema.Data.Valid || schema.Data.String == "" {
		return nil
	}
	return append(json.RawMessage(nil), schema.Data.String...)
}

// nullableStringValue returns the value held by a nullable database string.
func nullableStringValue(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

//-----------------------------------------------------------------------------
// Catalog Annotation Helpers
//-----------------------------------------------------------------------------

// catalogToolAnnotations converts stored tool annotations into catalog values.
func catalogToolAnnotations(source *models.ToolAnnotations) []catalog.ToolAnnotation {
	if source == nil {
		return nil
	}
	out := make([]catalog.ToolAnnotation, 0, len(*source))
	for _, annotation := range *source {
		if annotation == nil {
			continue
		}
		out = append(out, catalog.ToolAnnotation{
			DestructiveHint: annotation.DestructiveHint,
			IdempotentHint:  annotation.IdempotentHint,
			OpenWorldHint:   annotation.OpenWorldHint,
			ReadOnlyHint:    annotation.ReadOnlyHint,
			Title:           annotation.Title,
		})
	}
	return out
}

// catalogResourceAnnotations converts stored resource annotations into catalog values.
func catalogResourceAnnotations(source *models.ResourceAnnotations) []catalog.ResourceAnnotation {
	if source == nil {
		return nil
	}
	out := make([]catalog.ResourceAnnotation, 0, len(*source))
	for _, annotation := range *source {
		if annotation == nil {
			continue
		}
		audience := make([]string, len(annotation.Audience))
		for index, role := range annotation.Audience {
			audience[index] = string(role)
		}
		out = append(out, catalog.ResourceAnnotation{
			Audience:     audience,
			LastModified: annotation.LastModified,
			Priority:     annotation.Priority,
		})
	}
	return out
}

// catalogPromptArguments converts stored prompt arguments into catalog values.
func catalogPromptArguments(source *models.Arguments) []catalog.PromptArgument {
	if source == nil {
		return nil
	}
	out := make([]catalog.PromptArgument, 0, len(*source))
	for _, argument := range *source {
		if argument == nil {
			continue
		}
		out = append(out, catalog.PromptArgument{
			Name:        argument.Name,
			Title:       argument.Title,
			Description: argument.Description,
			Required:    argument.Required,
		})
	}
	return out
}

//=============================================================================
// Catalog Records to Stored Models
//=============================================================================

//-----------------------------------------------------------------------------
// Tool Persistence
//-----------------------------------------------------------------------------

// createTool inserts one tool and its schemas.
func createTool(tx *rootstore.Txn, integrationID ulid.ULID, source catalog.Tool) error {
	inputSchema, err := newSchema(integrationID, source.Name, "input", source.InputSchema)
	if err != nil {
		return err
	}
	outputSchema, err := newSchema(integrationID, source.Name, "output", source.OutputSchema)
	if err != nil {
		return err
	}
	if inputSchema != nil {
		if _, err := tx.CreateSchema(inputSchema); err != nil {
			return fmt.Errorf("create MCP tool input schema: %w", err)
		}
	}
	if outputSchema != nil {
		if _, err := tx.CreateSchema(outputSchema); err != nil {
			return fmt.Errorf("create MCP tool output schema: %w", err)
		}
	}

	tool := toolModel(integrationID, source)
	if inputSchema != nil {
		tool.InputSchemaID = ulid.NullULID{ULID: inputSchema.ID, Valid: true}
	}
	if outputSchema != nil {
		tool.OutputSchemaID = ulid.NullULID{ULID: outputSchema.ID, Valid: true}
	}
	if _, err := tx.CreateMCPTool(tool); err != nil {
		return fmt.Errorf("create MCP tool %q: %w", source.Name, err)
	}
	return nil
}

// updateTool replaces one tool's server-owned fields and schemas.
func updateTool(tx *rootstore.Txn, integrationID ulid.ULID, change catalog.Update[catalog.Tool]) error {
	tool, err := tx.RetrieveMCPTool(change.Previous.State.ID)
	if err != nil {
		return err
	}
	if tool == nil {
		return fmt.Errorf("MCP tool %s does not exist", change.Previous.State.ID)
	}
	inputID, staleInput, err := syncSchema(tx, integrationID, change.Current.Name, "input", tool.InputSchemaID, change.Current.InputSchema)
	if err != nil {
		return err
	}
	outputID, staleOutput, err := syncSchema(tx, integrationID, change.Current.Name, "output", tool.OutputSchemaID, change.Current.OutputSchema)
	if err != nil {
		return err
	}

	replacement := toolModel(integrationID, change.Current)
	tool.Meta = replacement.Meta
	tool.Description = replacement.Description
	tool.Title = replacement.Title
	tool.Annotations = replacement.Annotations
	tool.InputSchemaID = inputID
	tool.OutputSchemaID = outputID
	tool.IsDeprecated = false
	if err := tx.UpdateMCPTool(tool); err != nil {
		return fmt.Errorf("update MCP tool %q: %w", tool.Name, err)
	}
	return deleteSchemas(tx, staleInput, staleOutput)
}

// setToolDeprecated changes whether one tool is available for execution.
func setToolDeprecated(tx *rootstore.Txn, id ulid.ULID, deprecated bool) error {
	tool, err := tx.RetrieveMCPTool(id)
	if err != nil {
		return err
	}
	if tool == nil {
		return fmt.Errorf("MCP tool %s does not exist", id)
	}
	tool.IsDeprecated = deprecated
	return tx.UpdateMCPTool(tool)
}

// deleteTool removes one tool and the schemas that only it references.
func deleteTool(tx *rootstore.Txn, id ulid.ULID) error {
	tool, err := tx.RetrieveMCPTool(id)
	if err != nil {
		return err
	}
	if tool == nil {
		return fmt.Errorf("MCP tool %s does not exist", id)
	}
	if _, err := tx.DeleteMCPTool(id); err != nil {
		return fmt.Errorf("delete MCP tool %q: %w", tool.Name, err)
	}
	return deleteSchemas(tx, tool.InputSchemaID, tool.OutputSchemaID)
}

//-----------------------------------------------------------------------------
// Resource Persistence
//-----------------------------------------------------------------------------

// createResource inserts one resource.
func createResource(tx *rootstore.Txn, integrationID ulid.ULID, source catalog.Resource) error {
	if _, err := tx.CreateMCPResource(resourceModel(integrationID, source)); err != nil {
		return fmt.Errorf("create MCP resource %q: %w", source.URI, err)
	}
	return nil
}

// updateResource replaces one resource's server-owned fields.
func updateResource(tx *rootstore.Txn, integrationID ulid.ULID, change catalog.Update[catalog.Resource]) error {
	resource, err := tx.RetrieveMCPResource(change.Previous.State.ID)
	if err != nil {
		return err
	}
	if resource == nil {
		return fmt.Errorf("MCP resource %s does not exist", change.Previous.State.ID)
	}
	replacement := resourceModel(integrationID, change.Current)
	resource.Meta = replacement.Meta
	resource.Description = replacement.Description
	resource.MimeType = replacement.MimeType
	resource.Name = replacement.Name
	resource.Title = replacement.Title
	resource.Size = replacement.Size
	resource.Annotations = replacement.Annotations
	resource.IsDeprecated = false
	if err := tx.UpdateMCPResource(resource); err != nil {
		return fmt.Errorf("update MCP resource %q: %w", resource.URI, err)
	}
	return nil
}

// setResourceDeprecated changes whether one resource is hidden from selection.
func setResourceDeprecated(tx *rootstore.Txn, id ulid.ULID, deprecated bool) error {
	resource, err := tx.RetrieveMCPResource(id)
	if err != nil {
		return err
	}
	if resource == nil {
		return fmt.Errorf("MCP resource %s does not exist", id)
	}
	resource.IsDeprecated = deprecated
	return tx.UpdateMCPResource(resource)
}

// deleteResource removes one unreferenced resource.
func deleteResource(tx *rootstore.Txn, id ulid.ULID) error {
	if _, err := tx.DeleteMCPResource(id); err != nil {
		return fmt.Errorf("delete MCP resource %s: %w", id, err)
	}
	return nil
}

//-----------------------------------------------------------------------------
// Prompt Persistence
//-----------------------------------------------------------------------------

// createPrompt inserts one prompt.
func createPrompt(tx *rootstore.Txn, integrationID ulid.ULID, source catalog.Prompt) error {
	if _, err := tx.CreateMCPPrompt(promptModel(integrationID, source)); err != nil {
		return fmt.Errorf("create MCP prompt %q: %w", source.Name, err)
	}
	return nil
}

// updatePrompt replaces one prompt's server-owned fields.
func updatePrompt(tx *rootstore.Txn, integrationID ulid.ULID, change catalog.Update[catalog.Prompt]) error {
	prompt, err := tx.RetrieveMCPPrompt(change.Previous.State.ID)
	if err != nil {
		return err
	}
	if prompt == nil {
		return fmt.Errorf("MCP prompt %s does not exist", change.Previous.State.ID)
	}
	replacement := promptModel(integrationID, change.Current)
	prompt.Meta = replacement.Meta
	prompt.Title = replacement.Title
	prompt.Description = replacement.Description
	prompt.Arguments = replacement.Arguments
	prompt.IsDeprecated = false
	if err := tx.UpdateMCPPrompt(prompt); err != nil {
		return fmt.Errorf("update MCP prompt %q: %w", prompt.Name, err)
	}
	return nil
}

// setPromptDeprecated changes whether one prompt is hidden from selection.
func setPromptDeprecated(tx *rootstore.Txn, id ulid.ULID, deprecated bool) error {
	prompt, err := tx.RetrieveMCPPrompt(id)
	if err != nil {
		return err
	}
	if prompt == nil {
		return fmt.Errorf("MCP prompt %s does not exist", id)
	}
	prompt.IsDeprecated = deprecated
	return tx.UpdateMCPPrompt(prompt)
}

// deletePrompt removes one unreferenced prompt.
func deletePrompt(tx *rootstore.Txn, id ulid.ULID) error {
	if _, err := tx.DeleteMCPPrompt(id); err != nil {
		return fmt.Errorf("delete MCP prompt %s: %w", id, err)
	}
	return nil
}

//-----------------------------------------------------------------------------
// Stored Model Builders
//-----------------------------------------------------------------------------

// toolModel builds a stored tool model from one catalog record.
func toolModel(integrationID ulid.ULID, source catalog.Tool) *models.MCPTool {
	return &models.MCPTool{
		IntegrationID: integrationID,
		Meta:          nullableJSON(source.Metadata),
		Name:          source.Name,
		Title:         source.Title,
		Description:   nullableString(source.Description),
		Annotations:   modelToolAnnotations(source.Annotations),
	}
}

// resourceModel builds a stored resource model from one catalog record.
func resourceModel(integrationID ulid.ULID, source catalog.Resource) *models.MCPResource {
	return &models.MCPResource{
		IntegrationID: integrationID,
		Meta:          nullableJSON(source.Metadata),
		URI:           source.URI,
		Name:          source.Name,
		Title:         source.Title,
		Description:   nullableString(source.Description),
		MimeType:      media.Type(source.MimeType),
		Size:          source.Size,
		Annotations:   modelResourceAnnotations(source.Annotations),
	}
}

// promptModel builds a stored prompt model from one catalog record.
func promptModel(integrationID ulid.ULID, source catalog.Prompt) *models.MCPPrompt {
	return &models.MCPPrompt{
		IntegrationID: integrationID,
		Meta:          nullableJSON(source.Metadata),
		Name:          source.Name,
		Title:         source.Title,
		Description:   nullableString(source.Description),
		Arguments:     modelPromptArguments(source.Arguments),
	}
}

//-----------------------------------------------------------------------------
// Stored Value Helpers
//-----------------------------------------------------------------------------

// nullableJSON returns a normalized nullable database JSON value.
func nullableJSON(value json.RawMessage) fields.NullJSONB {
	normalized := fields.JSONB(value).Normalize()
	if len(normalized) == 0 || bytes.Equal(normalized, []byte("null")) {
		return fields.NullJSONB{}
	}
	return fields.NullJSONB{JSONB: normalized, Valid: true}
}

// nullableString returns a nullable database string.
func nullableString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

//-----------------------------------------------------------------------------
// Stored Annotation Helpers
//-----------------------------------------------------------------------------

// modelToolAnnotations converts catalog tool annotations into stored values.
func modelToolAnnotations(source []catalog.ToolAnnotation) *models.ToolAnnotations {
	if len(source) == 0 {
		return nil
	}
	out := make(models.ToolAnnotations, 0, len(source))
	for _, annotation := range source {
		out = append(out, &models.ToolAnnotation{
			DestructiveHint: annotation.DestructiveHint,
			IdempotentHint:  annotation.IdempotentHint,
			OpenWorldHint:   annotation.OpenWorldHint,
			ReadOnlyHint:    annotation.ReadOnlyHint,
			Title:           annotation.Title,
		})
	}
	return &out
}

// modelResourceAnnotations converts catalog resource annotations into stored values.
func modelResourceAnnotations(source []catalog.ResourceAnnotation) *models.ResourceAnnotations {
	if len(source) == 0 {
		return nil
	}
	out := make(models.ResourceAnnotations, 0, len(source))
	for _, annotation := range source {
		audience := make([]models.Role, len(annotation.Audience))
		for index, role := range annotation.Audience {
			audience[index] = models.Role(role)
		}
		out = append(out, &models.ResourceAnnotation{
			Audience:     audience,
			LastModified: annotation.LastModified,
			Priority:     annotation.Priority,
		})
	}
	return &out
}

// modelPromptArguments converts catalog prompt arguments into stored values.
func modelPromptArguments(source []catalog.PromptArgument) *models.Arguments {
	if len(source) == 0 {
		return nil
	}
	out := make(models.Arguments, 0, len(source))
	for _, argument := range source {
		out = append(out, &models.Argument{
			Name:        argument.Name,
			Title:       argument.Title,
			Description: argument.Description,
			Required:    argument.Required,
		})
	}
	return &out
}

//=============================================================================
// Tool Schema Persistence
//=============================================================================

// newSchema creates a schema model for a non-empty catalog schema payload.
func newSchema(integrationID ulid.ULID, toolName, direction string, payload json.RawMessage) (*models.Schema, error) {
	if len(payload) == 0 {
		return nil, nil
	}
	schema := &models.Schema{
		Name:     fmt.Sprintf("MCP %s %s schema %s", integrationID, toolName, direction),
		MimeType: string(media.ApplicationSchemaJSON),
		Version:  "1.0.0",
	}
	schema.ID = ulid.MakeSecure()
	if err := schema.SetJSONData(payload); err != nil {
		return nil, fmt.Errorf("encode MCP %s schema for tool %q: %w", direction, toolName, err)
	}
	return schema, nil
}

// syncSchema replaces a tool schema and returns the new and stale references.
func syncSchema(
	tx *rootstore.Txn,
	integrationID ulid.ULID,
	toolName, direction string,
	previousID ulid.NullULID,
	current json.RawMessage,
) (ulid.NullULID, ulid.NullULID, error) {
	if len(current) == 0 {
		return ulid.NullULID{}, previousID, nil
	}
	schema, err := newSchema(integrationID, toolName, direction, current)
	if err != nil {
		return ulid.NullULID{}, ulid.NullULID{}, err
	}
	if previousID.Valid {
		schema.ID = previousID.ULID
		if err := tx.UpdateSchema(schema); err != nil {
			return ulid.NullULID{}, ulid.NullULID{}, fmt.Errorf("update MCP %s schema: %w", direction, err)
		}
		return previousID, ulid.NullULID{}, nil
	}
	if _, err := tx.CreateSchema(schema); err != nil {
		return ulid.NullULID{}, ulid.NullULID{}, fmt.Errorf("create MCP %s schema: %w", direction, err)
	}
	return ulid.NullULID{ULID: schema.ID, Valid: true}, ulid.NullULID{}, nil
}

// deleteSchemas removes schema rows after their tool references are cleared.
func deleteSchemas(tx *rootstore.Txn, ids ...ulid.NullULID) error {
	seen := make(map[ulid.ULID]struct{}, len(ids))
	for _, id := range ids {
		if !id.Valid {
			continue
		}
		if _, exists := seen[id.ULID]; exists {
			continue
		}
		seen[id.ULID] = struct{}{}
		if _, err := tx.DeleteSchema(id.ULID); err != nil {
			return fmt.Errorf("delete MCP schema %s: %w", id.ULID, err)
		}
	}
	return nil
}

//=============================================================================
// Integration Metadata
//=============================================================================

// updateIntegrationFromCatalog copies discovered server metadata into an integration.
func updateIntegrationFromCatalog(target *models.Integration, source catalog.Integration) error {
	metadata, err := objectFromJSON(source.Metadata)
	if err != nil {
		return fmt.Errorf("decode MCP metadata: %w", err)
	}
	serverInfo, err := objectFromJSON(source.ServerInfo)
	if err != nil {
		return fmt.Errorf("decode MCP server information: %w", err)
	}
	return target.UpdateFromDiscovery(&models.MCPDiscovery{
		ProtocolVersion: source.ProtocolVersion,
		Metadata:        metadata,
		ServerInfo:      serverInfo,
		Capabilities:    modelServerCapabilities(source.Capabilities),
		Instructions:    source.Instructions,
	})
}

// objectFromJSON decodes an optional JSON object used by integration metadata.
func objectFromJSON(source json.RawMessage) (map[string]any, error) {
	if len(source) == 0 || bytes.Equal(source, []byte("null")) {
		return nil, nil
	}
	out := make(map[string]any)
	if err := json.Unmarshal(source, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// modelServerCapabilities converts catalog capability flags into stored values.
func modelServerCapabilities(source *catalog.ServerCapabilities) *models.MCPServerCapabilities {
	if source == nil {
		return nil
	}
	out := &models.MCPServerCapabilities{
		Completions:  source.Completions,
		Experimental: source.Experimental,
	}
	if source.Prompts != nil {
		out.Prompts = &models.PromptCapability{ListChanged: source.Prompts.ListChanged}
	}
	if source.Resources != nil {
		out.Resources = &models.ResourceCapability{
			ListChanged: source.Resources.ListChanged,
			Subscribe:   source.Resources.Subscribe,
		}
	}
	if source.Tools != nil {
		out.Tools = &models.ToolCapability{ListChanged: source.Tools.ListChanged}
	}
	return out
}
