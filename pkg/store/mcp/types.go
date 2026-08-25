package mcp

import (
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// ScopeRef identifies the source of a capability selection. Exactly one of an
// experiment, release, or explicit capability selection should be populated.
type ScopeRef struct {
	ExperimentID ulid.NullULID
	ReleaseID    ulid.NullULID
	Capabilities *CapabilityIDs
}

// CapabilityIDs identifies capabilities explicitly loaded by a Horizon task.
// These IDs bypass experiment and release association tables while using the
// same persisted capability and integration records.
type CapabilityIDs struct {
	Tools     []ulid.ULID
	Resources []ulid.ULID
	Prompts   []ulid.ULID
}

// Selection contains the complete persisted capabilities associated with a scope.
type Selection struct {
	Tools        []*models.MCPTool
	Resources    []*models.MCPResource
	Prompts      []*models.MCPPrompt
	Integrations []*models.Integration
}
