package compare

import (
	"bytes"
	"crypto/sha256"
	"hash"
	"maps"
	"slices"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
)

// A comparison structure for a [models.Integration].
type IntegrationCompare struct {
	RootHash hash.Hash

	ToolsHash hash.Hash
	ToolsNode map[string]*models.MCPTool

	ResourcesHash hash.Hash
	ResourcesNode map[string]*models.MCPResource

	PromptsHash hash.Hash
	PromptsNode map[string]*models.MCPPrompt
}

// New builds comparison hashes from integration capabilities. Per-capability
// aggregate hashes (ToolsHash, etc.) use each name map with names in sorted
// order so list order matches create/update/delete logic (last slice entry wins
// when the same name appears twice).
func New(integration *models.Integration) (cmp *IntegrationCompare) {
	cmp = &IntegrationCompare{
		RootHash:      sha256.New(),
		ToolsHash:     sha256.New(),
		ToolsNode:     make(map[string]*models.MCPTool, len(integration.Tools())),
		ResourcesHash: sha256.New(),
		ResourcesNode: make(map[string]*models.MCPResource, len(integration.Resources())),
		PromptsHash:   sha256.New(),
		PromptsNode:   make(map[string]*models.MCPPrompt, len(integration.Prompts())),
	}

	// Tools — fill map from slice order (last wins per name), then hash by sorted name.
	if integration.Tools() != nil {
		for _, tool := range integration.Tools() {
			cmp.ToolsNode[tool.Name] = tool
		}
		for _, name := range slices.Sorted(maps.Keys(cmp.ToolsNode)) {
			cmp.ToolsHash.Write(cmp.ToolsNode[name].Hash().Sum(nil))
		}
	}

	// Resources
	if integration.Resources() != nil {
		for _, resource := range integration.Resources() {
			cmp.ResourcesNode[resource.Name] = resource
		}
		for _, name := range slices.Sorted(maps.Keys(cmp.ResourcesNode)) {
			cmp.ResourcesHash.Write(cmp.ResourcesNode[name].Hash().Sum(nil))
		}
	}

	// Prompts
	if integration.Prompts() != nil {
		for _, prompt := range integration.Prompts() {
			cmp.PromptsNode[prompt.Name] = prompt
		}
		for _, name := range slices.Sorted(maps.Keys(cmp.PromptsNode)) {
			cmp.PromptsHash.Write(cmp.PromptsNode[name].Hash().Sum(nil))
		}
	}

	// Root Hash
	cmp.RootHash.Write(cmp.ToolsHash.Sum(nil))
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
	updates := updates(store.ToolsNode, server.ToolsNode)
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
