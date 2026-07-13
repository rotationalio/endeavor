package compare

import (
	"bytes"
	"crypto/sha256"
	"hash"
	"maps"
	"slices"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
)

// A comparison structure for a [models.Integration].
type IntegrationCompare struct {
	RootHash hash.Hash

	ToolsHash hash.Hash
	ToolsNode map[string]*models.MCPTool

	InputSchemasHash hash.Hash
	InputSchemasNode map[string]*ToolSchemaData

	OutputSchemasHash hash.Hash
	OutputSchemasNode map[string]*ToolSchemaData

	ResourcesHash hash.Hash
	ResourcesNode map[string]*models.MCPResource

	PromptsHash hash.Hash
	PromptsNode map[string]*models.MCPPrompt
}

// ToolSchemaData contains one normalized schema for an MCP tool.
type ToolSchemaData struct {
	ToolName string
	Schema   *models.Schema
}

// Hash returns a stable hash of the tool schema data.
func (s *ToolSchemaData) Hash() hash.Hash {
	h := sha256.New()
	h.Write(s.HashDataBytes())
	return h
}

// HashDataBytes returns the data used to compare tool schemas.
func (s *ToolSchemaData) HashDataBytes() []byte {
	if s == nil {
		return nil
	}

	data := []byte(s.ToolName)
	if s.Schema != nil {
		data = append(data, s.Schema.HashDataBytes()...)
	}
	return data
}

// New builds comparison hashes from integration capabilities. Per-capability
// aggregate hashes (ToolsHash, etc.) use each name map with names in sorted
// order so list order matches create/update/delete logic (last slice entry wins
// when the same name appears twice).
func New(
	_ *models.Integration,
	tools []*models.MCPTool,
	resources []*models.MCPResource,
	prompts []*models.MCPPrompt,
	inputSchemas []*ToolSchemaData,
	outputSchemas []*ToolSchemaData,
) (cmp *IntegrationCompare) {
	cmp = &IntegrationCompare{
		RootHash:          sha256.New(),
		ToolsHash:         sha256.New(),
		ToolsNode:         make(map[string]*models.MCPTool, len(tools)),
		InputSchemasHash:  sha256.New(),
		InputSchemasNode:  make(map[string]*ToolSchemaData, len(inputSchemas)),
		OutputSchemasHash: sha256.New(),
		OutputSchemasNode: make(map[string]*ToolSchemaData, len(outputSchemas)),
		ResourcesHash:     sha256.New(),
		ResourcesNode:     make(map[string]*models.MCPResource, len(resources)),
		PromptsHash:       sha256.New(),
		PromptsNode:       make(map[string]*models.MCPPrompt, len(prompts)),
	}

	// Tools — fill map from slice order (last wins per name), then hash by sorted name.
	for _, tool := range tools {
		cmp.ToolsNode[tool.Name] = tool
	}
	for _, name := range slices.Sorted(maps.Keys(cmp.ToolsNode)) {
		cmp.ToolsHash.Write(cmp.ToolsNode[name].Hash().Sum(nil))
	}

	// Tool schemas — keep input and output schemas as independent capabilities.
	for _, schema := range inputSchemas {
		cmp.InputSchemasNode[schema.ToolName] = schema
	}
	for _, name := range slices.Sorted(maps.Keys(cmp.InputSchemasNode)) {
		cmp.InputSchemasHash.Write(cmp.InputSchemasNode[name].Hash().Sum(nil))
	}
	for _, schema := range outputSchemas {
		cmp.OutputSchemasNode[schema.ToolName] = schema
	}
	for _, name := range slices.Sorted(maps.Keys(cmp.OutputSchemasNode)) {
		cmp.OutputSchemasHash.Write(cmp.OutputSchemasNode[name].Hash().Sum(nil))
	}

	// Resources
	for _, resource := range resources {
		cmp.ResourcesNode[resource.Name] = resource
	}
	for _, name := range slices.Sorted(maps.Keys(cmp.ResourcesNode)) {
		cmp.ResourcesHash.Write(cmp.ResourcesNode[name].Hash().Sum(nil))
	}

	// Prompts
	for _, prompt := range prompts {
		cmp.PromptsNode[prompt.Name] = prompt
	}
	for _, name := range slices.Sorted(maps.Keys(cmp.PromptsNode)) {
		cmp.PromptsHash.Write(cmp.PromptsNode[name].Hash().Sum(nil))
	}

	// Root Hash
	cmp.RootHash.Write(cmp.ToolsHash.Sum(nil))
	cmp.RootHash.Write(cmp.InputSchemasHash.Sum(nil))
	cmp.RootHash.Write(cmp.OutputSchemasHash.Sum(nil))
	cmp.RootHash.Write(cmp.ResourcesHash.Sum(nil))
	cmp.RootHash.Write(cmp.PromptsHash.Sum(nil))

	return cmp
}

// ############################################################################
// Tool Comparisons
// ############################################################################

func CreateTools(store, server *IntegrationCompare) (toCreate []*models.MCPTool) {
	return creates(store.ToolsNode, server.ToolsNode)
}

func UpdateTools(store, server *IntegrationCompare) (toUpdate []*models.MCPTool) {
	updates := make([]*models.MCPTool, 0)
	for _, name := range union(store.ToolsNode, server.ToolsNode) {
		if !bytes.Equal(store.ToolsNode[name].HashDataBytes(), server.ToolsNode[name].HashDataBytes()) ||
			toolSchemasChanged(store, server, name) {
			updates = append(updates, server.ToolsNode[name])
		}
	}
	// Set the BaseModel of the server version to that of the store version so
	// it is updated properly
	for _, tool := range updates {
		tool.BaseModel = store.ToolsNode[tool.Name].BaseModel
	}
	return updates
}

func DeleteTools(store, server *IntegrationCompare) (toDelete []*models.MCPTool) {
	return deletes(store.ToolsNode, server.ToolsNode)
}

// Herlper to check if the input or output tool schemas have changed for a given tool name.
func toolSchemasChanged(store, server *IntegrationCompare, name string) bool {
	if schemaChanged(store.InputSchemasNode[name], server.InputSchemasNode[name]) {
		return true
	}
	return schemaChanged(store.OutputSchemasNode[name], server.OutputSchemasNode[name])
}

// Helper to check if the schema has changed between the store and server versions.
func schemaChanged(store, server *ToolSchemaData) bool {
	switch {
	case store == nil || server == nil:
		return store != server
	default:
		return !bytes.Equal(store.HashDataBytes(), server.HashDataBytes())
	}
}

// ############################################################################
// Tool Schema Comparisons
// ############################################################################

func CreateInputSchemas(store, server *IntegrationCompare) (toCreate []*ToolSchemaData) {
	return creates(store.InputSchemasNode, server.InputSchemasNode)
}

func UpdateInputSchemas(store, server *IntegrationCompare) (toUpdate []*ToolSchemaData) {
	return updateToolSchemas(store.InputSchemasNode, server.InputSchemasNode)
}

func DeleteInputSchemas(store, server *IntegrationCompare) (toDelete []*ToolSchemaData) {
	return deletes(store.InputSchemasNode, server.InputSchemasNode)
}

func CreateOutputSchemas(store, server *IntegrationCompare) (toCreate []*ToolSchemaData) {
	return creates(store.OutputSchemasNode, server.OutputSchemasNode)
}

func UpdateOutputSchemas(store, server *IntegrationCompare) (toUpdate []*ToolSchemaData) {
	return updateToolSchemas(store.OutputSchemasNode, server.OutputSchemasNode)
}

func DeleteOutputSchemas(store, server *IntegrationCompare) (toDelete []*ToolSchemaData) {
	return deletes(store.OutputSchemasNode, server.OutputSchemasNode)
}

// Helper for comparing tool schemas between the store and server versions.
func updateToolSchemas(store, server map[string]*ToolSchemaData) (updates []*ToolSchemaData) {
	for _, name := range union(store, server) {
		if !bytes.Equal(store[name].HashDataBytes(), server[name].HashDataBytes()) {
			server[name].Schema.BaseModel = store[name].Schema.BaseModel
			updates = append(updates, server[name])
		}
	}
	return updates
}

// ############################################################################
// Resource Comparisons
// ############################################################################

func CreateResources(store, server *IntegrationCompare) (toCreate []*models.MCPResource) {
	return creates(store.ResourcesNode, server.ResourcesNode)
}

func UpdateResources(store, server *IntegrationCompare) (toUpdate []*models.MCPResource) {
	updates := updates(store.ResourcesNode, server.ResourcesNode)
	// Set the BaseModel of the server version to that of the store version so
	// it is updated properly
	for _, resource := range updates {
		resource.BaseModel = store.ResourcesNode[resource.Name].BaseModel
	}
	return updates
}

func DeleteResources(store, server *IntegrationCompare) (toDelete []*models.MCPResource) {
	return deletes(store.ResourcesNode, server.ResourcesNode)
}

// ############################################################################
// Prompt Comparisons
// ############################################################################

func CreatePrompts(store, server *IntegrationCompare) (toCreate []*models.MCPPrompt) {
	return creates(store.PromptsNode, server.PromptsNode)
}

func UpdatePrompts(store, server *IntegrationCompare) (toUpdate []*models.MCPPrompt) {
	updates := updates(store.PromptsNode, server.PromptsNode)
	// Set the BaseModel of the server version to that of the store version so
	// it is updated properly
	for _, prompt := range updates {
		prompt.BaseModel = store.PromptsNode[prompt.Name].BaseModel
	}
	return updates
}

func DeletePrompts(store, server *IntegrationCompare) (toDelete []*models.MCPPrompt) {
	return deletes(store.PromptsNode, server.PromptsNode)
}

// ############################################################################
// Generic Capability Comparisons
// ############################################################################

type hashDataCap interface {
	HashDataBytes() []byte
}

// Returns the capabilities that are in the 'server' that are not in the
// 'store' by name.
func creates[C any](store map[string]C, server map[string]C) (creates []C) {
	for _, name := range diff(server, store) {
		// Return the server version to create it
		creates = append(creates, server[name])
	}
	return creates
}

// Returns the capabilities that are in both the 'store' and 'server' by
// name that have different hashes.
func updates[H hashDataCap](store map[string]H, server map[string]H) (updates []H) {
	for _, name := range union(store, server) {
		if !bytes.Equal(store[name].HashDataBytes(), server[name].HashDataBytes()) {
			// Return the server version that has the updates; the BaseModel of
			// the capability will need to be changed to that of the store
			// version of the capability before updating in the store.
			updates = append(updates, server[name])
		}
	}
	return updates
}

// Returns the capabilities that are in the 'store' that are not in the
// 'server' by name.
func deletes[C any](store map[string]C, server map[string]C) (deletes []C) {
	for _, name := range diff(store, server) {
		// Return the store version to delete it by ID
		deletes = append(deletes, store[name])
	}
	return deletes
}

// ############################################################################
// Set Operations
// ############################################################################

// Returns the keys from map A that are not in map B.
func diff[K comparable, V any](a map[K]V, b map[K]V) (diff []K) {
	for key := range a {
		if _, ok := b[key]; !ok {
			diff = append(diff, key)
		}
	}
	return diff
}

// Returns the keys that are shared between maps A and B.
func union[K comparable, V any](a map[K]V, b map[K]V) (union []K) {
	for key := range a {
		if _, ok := b[key]; ok {
			union = append(union, key)
		}
	}
	return union
}
