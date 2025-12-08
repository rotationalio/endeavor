// Merkle Tree comparison for [models.Integration].
package integrationmerkle

import (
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
		RootHash:      sha256.New(),
		ToolsHash:     sha256.New(),
		ToolsNode:     make(map[string]*models.MCPTool, len(integration.Tools())),
		ResourcesHash: sha256.New(),
		ResourcesNode: make(map[string]*models.MCPResource, len(integration.Resources())),
		PromptsHash:   sha256.New(),
		PromptsNode:   make(map[string]*models.MCPPrompt, len(integration.Prompts())),
	}

	// Tools
	for _, tool := range integration.Tools() {
		merkle.ToolsNode[tool.Name] = tool
		merkle.ToolsHash.Write(tool.Hash().Sum(nil))
	}

	// Resources
	for _, resource := range integration.Resources() {
		merkle.ResourcesNode[resource.Name] = resource
		merkle.ResourcesHash.Write(resource.Hash().Sum(nil))
	}

	// Prompts
	for _, prompt := range integration.Prompts() {
		merkle.PromptsNode[prompt.Name] = prompt
		merkle.PromptsHash.Write(prompt.Hash().Sum(nil))
	}

	// Root Hash
	merkle.RootHash.Write(integration.Hash().Sum(nil))
	merkle.RootHash.Write(merkle.ToolsHash.Sum(nil))
	merkle.RootHash.Write(merkle.ResourcesHash.Sum(nil))
	merkle.RootHash.Write(merkle.PromptsHash.Sum(nil))

	return merkle
}

// ############################################################################
// Tool Comparisons
// ############################################################################

func CreateTools(store, server *IntegrationMerkle) []*models.MCPTool {
	return Creates(store.ToolsNode, server.ToolsNode)
}

func UpdateTools(store, server *IntegrationMerkle) []*models.MCPTool {
	return Updates(store.ToolsNode, server.ToolsNode)
}

func DeleteTools(store, server *IntegrationMerkle) []*models.MCPTool {
	return Deletes(store.ToolsNode, server.ToolsNode)
}

// ############################################################################
// Resource Comparisons
// ############################################################################

func CreateResources(store, server *IntegrationMerkle) []*models.MCPResource {
	return Creates(store.ResourcesNode, server.ResourcesNode)
}

func UpdateResources(store, server *IntegrationMerkle) []*models.MCPResource {
	return Updates(store.ResourcesNode, server.ResourcesNode)
}

func DeleteResources(store, server *IntegrationMerkle) []*models.MCPResource {
	return Deletes(store.ResourcesNode, server.ResourcesNode)
}

// ############################################################################
// Prompt Comparisons
// ############################################################################

func CreatePrompts(store, server *IntegrationMerkle) []*models.MCPPrompt {
	return Creates(store.PromptsNode, server.PromptsNode)
}

func UpdatePrompts(store, server *IntegrationMerkle) []*models.MCPPrompt {
	return Updates(store.PromptsNode, server.PromptsNode)
}

func DeletePrompts(store, server *IntegrationMerkle) []*models.MCPPrompt {
	return Deletes(store.PromptsNode, server.PromptsNode)
}

// ############################################################################
// Generic Capability Comparisons
// ############################################################################

type Hashable interface {
	Hash() hash.Hash
}

// Returns the capabilities that are in the 'server' merkle that are not in the
// 'store' merkle by name.
func Creates[C any](store map[string]C, server map[string]C) (creates []C) {
	for _, name := range Diff(server, store) {
		creates = append(creates, server[name])
	}
	return creates
}

// Returns the capabilities that are in both the 'store' and 'server' merkles by
// name that have different hashes.
func Updates[H Hashable](store map[string]H, server map[string]H) (updates []H) {
	for _, name := range Union(store, server) {
		if store[name].Hash() != server[name].Hash() {
			updates = append(updates, server[name])
		}
	}
	return updates
}

// Returns the capabilities that are in the 'store' merkle that are not in the
// 'server' merkle by name.
func Deletes[C any](store map[string]C, server map[string]C) (deletes []C) {
	for _, name := range Diff(store, server) {
		deletes = append(deletes, server[name])
	}
	return deletes
}

// ############################################################################
// Set Operations
// ############################################################################

// Returns the keys from map A that are not in map B.
func Diff[K comparable, V any](a map[K]V, b map[K]V) (diff []K) {
	for key := range a {
		if _, ok := b[key]; !ok {
			diff = append(diff, key)
		}
	}
	return diff
}

// Returns the keys that are shared between maps A and B.
func Union[K comparable, V any](a map[K]V, b map[K]V) (union []K) {
	for key := range a {
		if _, ok := b[key]; ok {
			union = append(union, key)
		}
	}
	return union
}
