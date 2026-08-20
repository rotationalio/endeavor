package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"go.rtnl.ai/ulid"
)

//=============================================================================
// Catalog Plan
//=============================================================================

// Kind identifies one type of MCP capability.
type Kind string

const (
	KindTool     Kind = "tool"
	KindResource Kind = "resource"
	KindPrompt   Kind = "prompt"
)

// Plan describes the database changes needed to make a stored catalog match a
// newly discovered server catalog.
type Plan struct {
	Integration Integration
	Tools       CollectionPlan[Tool]
	Resources   CollectionPlan[Resource]
	Prompts     CollectionPlan[Prompt]
	Transitions []Transition // used post-commit for tracing/logging purposes only
}

// CollectionPlan describes the lifecycle changes for one capability type.
type CollectionPlan[T any] struct {
	Create    []T         // new capability found
	Update    []Update[T] // capability metadata changed
	Revive    []T         // set is_deprecated = false
	Deprecate []T         // set is_deprecated = true
	Delete    []T         // capability no longer present
}

// Update pairs a stored capability with its newly discovered replacement.
type Update[T any] struct {
	Previous T
	Current  T
}

// Transition records a capability state change to or from the deprecated state
// for logging after the catalog plan commits are completed.
type Transition struct {
	Kind    Kind
	ID      ulid.ULID
	Revived bool
}

//=============================================================================
// Reconciliation
//=============================================================================

// BuildPlan compares a stored catalog with a newly discovered catalog.
func BuildPlan(stored, discovered Snapshot) (Plan, error) {
	if err := validateSnapshot(discovered); err != nil {
		return Plan{}, err
	}

	tools, toolTransitions, err := reconcileTools(stored.Tools, discovered.Tools)
	if err != nil {
		return Plan{}, err
	}
	resources, resourceTransitions, err := reconcileResources(stored.Resources, discovered.Resources)
	if err != nil {
		return Plan{}, err
	}
	prompts, promptTransitions, err := reconcilePrompts(stored.Prompts, discovered.Prompts)
	if err != nil {
		return Plan{}, err
	}

	transitions := make([]Transition, 0, len(toolTransitions)+len(resourceTransitions)+len(promptTransitions))
	transitions = append(transitions, toolTransitions...)
	transitions = append(transitions, resourceTransitions...)
	transitions = append(transitions, promptTransitions...)

	return Plan{
		Integration: discovered.Integration,
		Tools:       tools,
		Resources:   resources,
		Prompts:     prompts,
		Transitions: transitions,
	}, nil
}

// validateSnapshot checks only fields that would otherwise fail during
// persistence after a transaction has already started.
func validateSnapshot(snapshot Snapshot) error {
	if err := validateJSONObject("integration metadata", snapshot.Integration.Metadata); err != nil {
		return err
	}
	if err := validateJSONObject("integration server info", snapshot.Integration.ServerInfo); err != nil {
		return err
	}

	for index, tool := range snapshot.Tools {
		if strings.TrimSpace(tool.Name) == "" {
			return fmt.Errorf("MCP catalog tool %d has an empty name", index)
		}
		if err := validateRawJSON("tool metadata", tool.Metadata); err != nil {
			return err
		}
		if err := validateRawJSON("tool input schema", tool.InputSchema); err != nil {
			return err
		}
		if err := validateRawJSON("tool output schema", tool.OutputSchema); err != nil {
			return err
		}
	}

	for index, resource := range snapshot.Resources {
		if strings.TrimSpace(resource.URI) == "" {
			return fmt.Errorf("MCP catalog resource %d has an empty URI", index)
		}
		if err := validateRawJSON("resource metadata", resource.Metadata); err != nil {
			return err
		}
	}

	for index, prompt := range snapshot.Prompts {
		if strings.TrimSpace(prompt.Name) == "" {
			return fmt.Errorf("MCP catalog prompt %d has an empty name", index)
		}
		if err := validateRawJSON("prompt metadata", prompt.Metadata); err != nil {
			return err
		}
	}

	return nil
}

// validateRawJSON performs allocation-free syntax validation for optional JSON.
func validateRawJSON(field string, value json.RawMessage) error {
	if len(value) == 0 || json.Valid(value) {
		return nil
	}
	return fmt.Errorf("MCP catalog %s must contain valid JSON", field)
}

// validateJSONObject validates JSON object fields without decoding them.
func validateJSONObject(field string, value json.RawMessage) error {
	if len(value) == 0 {
		return nil
	}

	value = bytes.TrimSpace(value)
	if !json.Valid(value) {
		return fmt.Errorf("MCP catalog %s must contain valid JSON", field)
	}
	if bytes.Equal(value, []byte("null")) || value[0] == '{' {
		return nil
	}
	return fmt.Errorf("MCP catalog %s must be a JSON object or null", field)
}

// reconcileTools compares tool records using their names as stable identities.
func reconcileTools(stored, discovered []Tool) (CollectionPlan[Tool], []Transition, error) {
	return reconcile(
		KindTool,
		stored,
		discovered,
		func(tool Tool) string { return tool.Key() },
		func(first, second Tool) bool { return first.Equal(second) },
	)
}

// reconcileResources compares resource records using their URIs as stable identities.
func reconcileResources(stored, discovered []Resource) (CollectionPlan[Resource], []Transition, error) {
	return reconcile(
		KindResource,
		stored,
		discovered,
		func(resource Resource) string { return resource.Key() },
		func(first, second Resource) bool { return first.Equal(second) },
	)
}

// reconcilePrompts compares prompt records using their names as stable identities.
func reconcilePrompts(stored, discovered []Prompt) (CollectionPlan[Prompt], []Transition, error) {
	return reconcile(
		KindPrompt,
		stored,
		discovered,
		func(prompt Prompt) string { return prompt.Key() },
		func(first, second Prompt) bool { return first.Equal(second) },
	)
}

// reconcile builds one deterministic lifecycle plan from two capability lists.
func reconcile[T interface{ StateOf() State }](
	kind Kind,
	stored, discovered []T,
	key func(T) string,
	equal func(T, T) bool,
) (CollectionPlan[T], []Transition, error) {
	storedByKey, err := index(stored, key, "stored", kind)
	if err != nil {
		return CollectionPlan[T]{}, nil, err
	}
	discoveredByKey, err := index(discovered, key, "discovered", kind)
	if err != nil {
		return CollectionPlan[T]{}, nil, err
	}

	keys := keysFor(storedByKey, discoveredByKey)
	plan := CollectionPlan[T]{}
	transitions := make([]Transition, 0)
	for _, capabilityKey := range keys {
		previous, hadPrevious := storedByKey[capabilityKey]
		current, hasCurrent := discoveredByKey[capabilityKey]
		switch {
		case !hadPrevious:
			// new capability found: Create
			plan.Create = append(plan.Create, current)
		case !hasCurrent:
			// capability no longer present: Deprecate or Delete
			state := previous.StateOf()
			switch {
			case state.Referenced && !state.Deprecated:
				plan.Deprecate = append(plan.Deprecate, previous)
				transitions = append(transitions, Transition{Kind: kind, ID: state.ID})
			case !state.Referenced:
				plan.Delete = append(plan.Delete, previous)
			}
		case !equal(previous, current):
			// capability metadata changed: Update
			plan.Update = append(plan.Update, Update[T]{Previous: previous, Current: current})
			if previous.StateOf().Deprecated {
				transitions = append(transitions, Transition{Kind: kind, ID: previous.StateOf().ID, Revived: true})
			}
		case previous.StateOf().Deprecated:
			// capability revived: Revive
			plan.Revive = append(plan.Revive, previous)
			transitions = append(transitions, Transition{Kind: kind, ID: previous.StateOf().ID, Revived: true})
		}
	}
	return plan, transitions, nil
}

// index returns a capability map and rejects duplicate server identities.
func index[T any](values []T, key func(T) string, source string, kind Kind) (map[string]T, error) {
	out := make(map[string]T, len(values))
	for _, value := range values {
		capabilityKey := key(value)
		if _, exists := out[capabilityKey]; exists {
			return nil, fmt.Errorf("MCP catalog contains duplicate %s %s key %q", source, kind, capabilityKey)
		}
		out[capabilityKey] = value
	}
	return out, nil
}

// keysFor returns the sorted union of two capability identity maps.
func keysFor[T any](first, second map[string]T) []string {
	seen := make(map[string]struct{}, len(first)+len(second))
	for key := range first {
		seen[key] = struct{}{}
	}
	for key := range second {
		seen[key] = struct{}{}
	}
	keys := make([]string, 0, len(seen))
	for key := range seen {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
