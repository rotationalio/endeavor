package mcp

import (
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// ScopeRef identifies the experiment or release whose capability selection is
// being resolved. Exactly one scope should be populated by callers.
type ScopeRef struct {
	ExperimentID ulid.NullULID
	ReleaseID    ulid.NullULID
}

// Selection contains the complete persisted capabilities associated with a scope.
type Selection struct {
	Tools        []*models.MCPTool
	Resources    []*models.MCPResource
	Prompts      []*models.MCPPrompt
	Integrations []*models.Integration
}
