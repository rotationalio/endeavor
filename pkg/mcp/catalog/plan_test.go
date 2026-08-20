package catalog

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Catalog Reconciliation
//=============================================================================

// A catalog refresh plan creates new capabilities, updates changed capabilities,
// restores advertised historical capabilities, and retains selected history.
func TestBuildPlanReconcilesCapabilityLifecycles(t *testing.T) {
	// Set up stored records covering each lifecycle state transition for tools.
	// The resources and prompts do not need full transition suites because tools
	// provides coverage for the generic internal reconcile function.
	updatedToolID := ulid.MakeSecure()
	revivedToolID := ulid.MakeSecure()
	deprecatedToolID := ulid.MakeSecure()
	deletedToolID := ulid.MakeSecure()
	updatedResourceID := ulid.MakeSecure()
	deletedPromptID := ulid.MakeSecure()

	stored := Snapshot{
		Tools: []Tool{
			testTool("update", State{ID: updatedToolID}),
			testTool("revive", State{ID: revivedToolID, Deprecated: true}),
			testTool("deprecate", State{ID: deprecatedToolID, Referenced: true}),
			testTool("delete", State{ID: deletedToolID}),
		},
		Resources: []Resource{
			testResource("resource://update", State{ID: updatedResourceID}),
		},
		Prompts: []Prompt{
			testPrompt("delete", State{ID: deletedPromptID}),
		},
	}

	discovered := Snapshot{
		Integration: Integration{ProtocolVersion: "2026-07-28"},
		Tools: []Tool{
			{Name: "create"},
			{Name: "revive"},
			{Name: "update", Description: "updated description"},
		},
		Resources: []Resource{
			{URI: "resource://create"},
			{URI: "resource://update", Description: "updated description"},
		},
		Prompts: []Prompt{
			{Name: "create"},
		},
	}

	// Reconcile the two snapshots.
	plan, err := BuildPlan(stored, discovered)
	require.NoError(t, err)

	// Assert that each capability type uses the same lifecycle rules.
	require.Equal(t, discovered.Integration, plan.Integration)
	require.Equal(t, []Tool{{Name: "create"}}, plan.Tools.Create)
	require.Len(t, plan.Tools.Update, 1)
	require.Equal(t, updatedToolID, plan.Tools.Update[0].Previous.State.ID)
	require.Equal(t, "updated description", plan.Tools.Update[0].Current.Description)
	require.Equal(t, []Tool{testTool("revive", State{ID: revivedToolID, Deprecated: true})}, plan.Tools.Revive)
	require.Equal(t, []Tool{testTool("deprecate", State{ID: deprecatedToolID, Referenced: true})}, plan.Tools.Deprecate)
	require.Equal(t, []Tool{testTool("delete", State{ID: deletedToolID})}, plan.Tools.Delete)

	require.Equal(t, []Resource{{URI: "resource://create"}}, plan.Resources.Create)
	require.Len(t, plan.Resources.Update, 1)
	require.Equal(t, updatedResourceID, plan.Resources.Update[0].Previous.State.ID)
	require.Empty(t, plan.Resources.Revive)
	require.Empty(t, plan.Resources.Deprecate)
	require.Empty(t, plan.Resources.Delete)

	require.Equal(t, []Prompt{{Name: "create"}}, plan.Prompts.Create)
	require.Equal(t, []Prompt{testPrompt("delete", State{ID: deletedPromptID})}, plan.Prompts.Delete)

	// Assert that only visible state changes produce post-commit events.
	require.Equal(t, []Transition{
		{Kind: KindTool, ID: deprecatedToolID},
		{Kind: KindTool, ID: revivedToolID, Revived: true},
	}, plan.Transitions)
}

// Revival and update happen together for a capability.
func TestBuildPlanRevivesChangedHistoricalCapability(t *testing.T) {
	// Set up a deprecated record whose server-owned description changed.
	id := ulid.MakeSecure()
	stored := Snapshot{Tools: []Tool{testTool("tool", State{ID: id, Deprecated: true})}}
	discovered := Snapshot{Tools: []Tool{{Name: "tool", Description: "new description"}}}

	// Reconcile the updated server result.
	plan, err := BuildPlan(stored, discovered)
	require.NoError(t, err)

	// Assert that the replacement is active and emits one revival event.
	require.Len(t, plan.Tools.Update, 1)
	require.Equal(t, id, plan.Tools.Update[0].Previous.State.ID)
	require.Equal(t, "new description", plan.Tools.Update[0].Current.Description)
	require.Equal(t, []Transition{{Kind: KindTool, ID: id, Revived: true}}, plan.Transitions)
}

// Every selected capability type follows the same preservation rule when a
// server stops advertising it.
func TestBuildPlanDeprecatesReferencedCapabilitiesOfEveryKind(t *testing.T) {
	// Set up one selected stored capability of each supported type.
	toolID := ulid.MakeSecure()
	resourceID := ulid.MakeSecure()
	promptID := ulid.MakeSecure()
	stored := Snapshot{
		Tools: []Tool{
			testTool("tool", State{ID: toolID, Referenced: true}),
		},
		Resources: []Resource{
			testResource("resource://readme", State{ID: resourceID, Referenced: true}),
		},
		Prompts: []Prompt{
			testPrompt("prompt", State{ID: promptID, Referenced: true}),
		},
	}

	// Reconcile an empty server catalog.
	plan, err := BuildPlan(stored, Snapshot{})
	require.NoError(t, err)

	// Assert that every selected historical capability is deprecated, not deleted.
	require.Equal(t, []Tool{testTool("tool", State{ID: toolID, Referenced: true})}, plan.Tools.Deprecate)
	require.Equal(t, []Resource{testResource("resource://readme", State{ID: resourceID, Referenced: true})}, plan.Resources.Deprecate)
	require.Equal(t, []Prompt{testPrompt("prompt", State{ID: promptID, Referenced: true})}, plan.Prompts.Deprecate)
	require.Empty(t, plan.Tools.Delete)
	require.Empty(t, plan.Resources.Delete)
	require.Empty(t, plan.Prompts.Delete)
	require.Equal(t, []Transition{
		{Kind: KindTool, ID: toolID},
		{Kind: KindResource, ID: resourceID},
		{Kind: KindPrompt, ID: promptID},
	}, plan.Transitions)
}

// A catalog refresh rejects duplicate stable identities instead of choosing a
// capability record arbitrarily.
func TestBuildPlanRejectsDuplicateCapabilityIdentity(t *testing.T) {
	// Set up a server response with two tools using the same MCP name.
	discovered := Snapshot{Tools: []Tool{{Name: "duplicate"}, {Name: "duplicate"}}}

	// Reconcile the invalid response.
	_, err := BuildPlan(Snapshot{}, discovered)

	// Assert that the error identifies the conflicting capability type.
	require.ErrorContains(t, err, "duplicate discovered tool")
}

// A discovered catalog with invalid persistence inputs is rejected before a
// reconciliation plan is returned.
func TestBuildPlanRejectsProblematicDiscoveredFields(t *testing.T) {
	tests := []struct {
		name       string
		discovered Snapshot
		message    string
	}{
		{
			name: "invalid integration metadata",
			discovered: Snapshot{
				Integration: Integration{Metadata: json.RawMessage(`{`)},
			},
			message: "integration metadata",
		},
		{
			name: "non-object server info",
			discovered: Snapshot{
				Integration: Integration{ServerInfo: json.RawMessage(`[]`)},
			},
			message: "server info must be a JSON object or null",
		},
		{
			name: "invalid tool schema",
			discovered: Snapshot{
				Tools: []Tool{{Name: "calculate", InputSchema: json.RawMessage(`{`)}},
			},
			message: "tool input schema",
		},
		{
			name: "invalid capability metadata",
			discovered: Snapshot{
				Resources: []Resource{{
					URI:      "resource://readme",
					Metadata: json.RawMessage(`{`),
				}},
			},
			message: "resource metadata",
		},
		{
			name:       "empty tool name",
			discovered: Snapshot{Tools: []Tool{{Name: "  "}}},
			message:    "empty name",
		},
		{
			name:       "empty resource URI",
			discovered: Snapshot{Resources: []Resource{{URI: " "}}},
			message:    "empty URI",
		},
		{
			name:       "empty prompt name",
			discovered: Snapshot{Prompts: []Prompt{{Name: ""}}},
			message:    "empty name",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := BuildPlan(Snapshot{}, test.discovered)
			require.ErrorContains(t, err, test.message)
		})
	}
}

//=============================================================================
// Test Records
//=============================================================================

// testTool builds a minimal tool record for catalog reconciliation tests.
func testTool(name string, state State) Tool {
	return Tool{State: state, Name: name}
}

// testResource builds a minimal resource record for catalog reconciliation tests.
func testResource(uri string, state State) Resource {
	return Resource{State: state, URI: uri}
}

// testPrompt builds a minimal prompt record for catalog reconciliation tests.
func testPrompt(name string, state State) Prompt {
	return Prompt{State: state, Name: name}
}
