package mcp

import (
	"slices"
	"sync"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
)

// Returns the active shared runtime settings, if initialization has completed.
func currentRuntimeOptions() *RuntimeOptions {
	packageState.RLock()
	defer packageState.RUnlock()
	return packageState.options
}

// Reports whether a tool is currently allowed by the shared runtime settings.
func runtimeAllows(name tools.Name, writable bool) bool {
	options := currentRuntimeOptions()
	return options != nil && options.allows(name, writable)
}

// Reports whether MCP transport requests are currently enabled.
func runtimeEnabled() bool {
	options := currentRuntimeOptions()
	return options != nil && options.enabled()
}

// Holds the in-memory server settings independently from the confire-loaded application config.
type RuntimeOptions struct {
	mu          sync.RWMutex
	Enabled     bool         `json:"enabled"`
	AllowWrites bool         `json:"allow_writes"`
	Include     []tools.Name `json:"include"`
	Exclude     []tools.Name `json:"exclude"`
}

// Returns a concurrency-safe independent copy of the settings and tool lists.
func (o *RuntimeOptions) Clone() *RuntimeOptions {
	if o == nil {
		return nil
	}

	o.mu.RLock()
	defer o.mu.RUnlock()

	return &RuntimeOptions{
		Enabled:     o.Enabled,
		AllowWrites: o.AllowWrites,
		Include:     slices.Clone(o.Include),
		Exclude:     slices.Clone(o.Exclude),
	}
}

// Reports whether the selected tool may run under these settings.
func (o *RuntimeOptions) allows(name tools.Name, writable bool) bool {
	o.mu.RLock()
	defer o.mu.RUnlock()

	if !o.Enabled || (writable && !o.AllowWrites) {
		return false
	}

	if slices.Contains(o.Exclude, name) {
		return false
	}

	if len(o.Include) == 0 {
		return true
	}
	return slices.Contains(o.Include, name)
}

// Validates startup values and copies them into independent runtime state.
func NewRuntimeOptions(initial config.MCPServerConfig) (options *RuntimeOptions, err error) {
	options = &RuntimeOptions{
		Enabled:     initial.Enabled,
		AllowWrites: initial.AllowWrites,
	}

	if options.Include, err = tools.ParseNames(initial.Include); err != nil {
		return nil, errors.Fmt("mcp include: %w", err)
	}

	if options.Exclude, err = tools.ParseNames(initial.Exclude); err != nil {
		return nil, errors.Fmt("mcp exclude: %w", err)
	}

	return options, nil
}

// Applies the supplied fields while preserving settings omitted from the update.
func (o *RuntimeOptions) patch(patch runtimePatch) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if patch.Enabled != nil {
		o.Enabled = *patch.Enabled
	}
	if patch.AllowWrites != nil {
		o.AllowWrites = *patch.AllowWrites
	}
	if patch.Include != nil {
		o.Include = slices.Clone(*patch.Include)
	}
	if patch.Exclude != nil {
		o.Exclude = slices.Clone(*patch.Exclude)
	}
}

// Reports whether the transport is currently enabled.
func (o *RuntimeOptions) enabled() bool {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.Enabled
}

// Holds the optional fields accepted by a partial runtime configuration update.
type runtimePatch struct {
	Enabled     *bool         `json:"enabled,omitzero"`
	AllowWrites *bool         `json:"allow_writes,omitzero"`
	Include     *[]tools.Name `json:"include,omitzero"`
	Exclude     *[]tools.Name `json:"exclude,omitzero"`
}

// Validates the update and canonicalizes its tool names.
func (p *runtimePatch) validate() error {
	if p.Enabled == nil && p.AllowWrites == nil && p.Include == nil && p.Exclude == nil {
		return ErrEmptyConfigPatch
	}

	for _, list := range []struct {
		name  string
		names *[]tools.Name
	}{
		{"include", p.Include},
		{"exclude", p.Exclude},
	} {
		if list.names == nil {
			continue
		}

		values := make([]string, len(*list.names))
		for i, name := range *list.names {
			values[i] = string(name)
		}
		names, err := tools.ParseNames(values)
		if err != nil {
			return errors.Fmt("%s: %w", list.name, err)
		}
		*list.names = names
	}
	return nil
}
