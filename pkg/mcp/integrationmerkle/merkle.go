// Merkle Tree comparison for [models.Integration].
package integrationmerkle

import (
	"bytes"
	"crypto/sha256"
	"hash"

	"go.rtnl.ai/endeavor/pkg/store/models"
)

// ############################################################################
// Merkle Tree
// ############################################################################

// A merkle tree for a [models.Integration].
type IntegrationMerkle struct {
	RootHash hash.Hash

	IntegrationHash hash.Hash

	ToolsHash hash.Hash
	ToolsNode map[string]*models.MCPTool

	ResourcesHash hash.Hash
	ResourcesNode map[string]*models.MCPResource

	PromptsHash hash.Hash
	PromptsNode map[string]*models.MCPPrompt
}

func New(integration *models.Integration) (merkle *IntegrationMerkle) {
	merkle = &IntegrationMerkle{
		RootHash:        sha256.New(),
		IntegrationHash: integration.Hash(),
		ToolsHash:       sha256.New(),
		ToolsNode:       make(map[string]*models.MCPTool, len(integration.Tools())),
		ResourcesHash:   sha256.New(),
		ResourcesNode:   make(map[string]*models.MCPResource, len(integration.Resources())),
		PromptsHash:     sha256.New(),
		PromptsNode:     make(map[string]*models.MCPPrompt, len(integration.Prompts())),
	}

	// Tools
	if integration.Tools() != nil {
		for _, tool := range integration.Tools() {
			merkle.ToolsNode[tool.Name] = tool
			merkle.ToolsHash.Write(tool.Hash().Sum(nil))
		}
	}

	// Resources
	if integration.Resources() != nil {
		for _, resource := range integration.Resources() {
			merkle.ResourcesNode[resource.Name] = resource
			merkle.ResourcesHash.Write(resource.Hash().Sum(nil))
		}
	}

	// Prompts
	if integration.Prompts() != nil {
		for _, prompt := range integration.Prompts() {
			merkle.PromptsNode[prompt.Name] = prompt
			merkle.PromptsHash.Write(prompt.Hash().Sum(nil))
		}
	}

	// Root Hash
	merkle.RootHash.Write(merkle.IntegrationHash.Sum(nil))
	merkle.RootHash.Write(merkle.ToolsHash.Sum(nil))
	merkle.RootHash.Write(merkle.ResourcesHash.Sum(nil))
	merkle.RootHash.Write(merkle.PromptsHash.Sum(nil))

	return merkle
}

// ############################################################################
// Tool Comparisons
// ############################################################################

func CreateTools(store, server *IntegrationMerkle) (toCreate []*models.MCPTool) {
	return creates(store.ToolsNode, server.ToolsNode)
}

func UpdateTools(store, server *IntegrationMerkle) (toUpdate []*models.MCPTool) {
	updates := updates(store.ToolsNode, server.ToolsNode)
	// Set the BaseModel of the server version to that of the store version so
	// it is updated properly
	for _, tool := range updates {
		tool.BaseModel = store.ToolsNode[tool.Name].BaseModel
	}
	return updates
}

func DeleteTools(store, server *IntegrationMerkle) (toDelete []*models.MCPTool) {
	return deletes(store.ToolsNode, server.ToolsNode)
}

// ############################################################################
// Resource Comparisons
// ############################################################################

func CreateResources(store, server *IntegrationMerkle) (toCreate []*models.MCPResource) {
	return creates(store.ResourcesNode, server.ResourcesNode)
}

func UpdateResources(store, server *IntegrationMerkle) (toUpdate []*models.MCPResource) {
	updates := updates(store.ResourcesNode, server.ResourcesNode)
	// Set the BaseModel of the server version to that of the store version so
	// it is updated properly
	for _, resource := range updates {
		resource.BaseModel = store.ResourcesNode[resource.Name].BaseModel
	}
	return updates
}

func DeleteResources(store, server *IntegrationMerkle) (toDelete []*models.MCPResource) {
	return deletes(store.ResourcesNode, server.ResourcesNode)
}

// ############################################################################
// Prompt Comparisons
// ############################################################################

func CreatePrompts(store, server *IntegrationMerkle) (toCreate []*models.MCPPrompt) {
	return creates(store.PromptsNode, server.PromptsNode)
}

func UpdatePrompts(store, server *IntegrationMerkle) (toUpdate []*models.MCPPrompt) {
	updates := updates(store.PromptsNode, server.PromptsNode)
	// Set the BaseModel of the server version to that of the store version so
	// it is updated properly
	for _, prompt := range updates {
		prompt.BaseModel = store.PromptsNode[prompt.Name].BaseModel
	}
	return updates
}

func DeletePrompts(store, server *IntegrationMerkle) (toDelete []*models.MCPPrompt) {
	return deletes(store.PromptsNode, server.PromptsNode)
}

// ############################################################################
// Generic Capability Comparisons
// ############################################################################

type Hashable interface {
	Hash() hash.Hash
}

// Returns the capabilities that are in the 'server' merkle that are not in the
// 'store' merkle by name.
func creates[C any](store map[string]C, server map[string]C) (creates []C) {
	for _, name := range diff(server, store) {
		// Return the server version to create it
		creates = append(creates, server[name])
	}
	return creates
}

// Returns the capabilities that are in both the 'store' and 'server' merkles by
// name that have different hashes.
func updates[H Hashable](store map[string]H, server map[string]H) (updates []H) {
	for _, name := range union(store, server) {
		if !bytes.Equal(store[name].Hash().Sum(nil), server[name].Hash().Sum(nil)) {
			// Return the server version that has the updates; the BaseModel of
			// the capability will need to be changed to that of the store
			// version of the capability before updating in the store.
			updates = append(updates, server[name])
		}
	}
	return updates
}

// Returns the capabilities that are in the 'store' merkle that are not in the
// 'server' merkle by name.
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
