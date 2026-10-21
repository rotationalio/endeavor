package gyro

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/horizon/capabilities"
)

// capabilityBinding pairs a Horizon [capabilities.Definition] with its
// execution handler.
type capabilityBinding struct {
	definition capabilities.Definition
	execute    func(context.Context, capabilities.Request) (capabilities.Response, *capabilities.Error)
}

// capabilitySet is one runner's name-to-executor capabilities registry.
type capabilitySet struct {
	names    []capabilities.Name
	bindings map[capabilities.Name]capabilityBinding
}

// lookup returns the binding for a capability name.
func (s *capabilitySet) lookup(name capabilities.Name) (capabilityBinding, error) {
	// TODO(MCP): perform exact execution-local lookup in Stage 2.
	return capabilityBinding{}, errors.ErrNotImplemented
}

// add inserts one binding, rejecting duplicates.
func (s *capabilitySet) add(binding capabilityBinding) error {
	// TODO(MCP): reject collisions while building bindings in Stage 2.
	return errors.ErrNotImplemented
}

// LookupCapabilities returns definitions from this runner's available
// capabilities.
func (r *Runner) LookupCapabilities(ctx context.Context, names []capabilities.Name) ([]capabilities.Definition, error) {
	// TODO(MCP): delegate to execution-local bindings in Stage 2.
	return nil, errors.ErrNotImplemented
}

// ExecuteCapability dispatches requests for this runner's available
// capabilities.
func (r *Runner) ExecuteCapability(ctx context.Context, request capabilities.Request) (capabilities.Response, *capabilities.Error) {
	// TODO(MCP): translate and execute the request in Stage 2.
	return capabilities.Response{}, &capabilities.Error{
		Message: "MCP execution is not implemented yet.",
		Cause:   errors.ErrNotImplemented,
	}
}

// newMCPBindings creates this runner's private capability bindings from an MCP
// tool set.
func newMCPBindings(set mcp.ToolSet) (*capabilitySet, error) {
	// TODO(MCP): create validated aliases and captured routes in Stage 2.
	return nil, errors.ErrNotImplemented
}

// capabilityName converts remote tool labels to a Horizon capabilities name.
func capabilityName(serverName, toolName string) (capabilities.Name, error) {
	// TODO(MCP): normalize and validate the descriptive alias in Stage 2.
	return "", errors.ErrNotImplemented
}

// capabilityDefinition converts an MCP tool into a Horizon definition.
func capabilityDefinition(tool mcp.Tool) (capabilities.Definition, error) {
	// TODO(MCP): clone the schema and convert the definition in Stage 2.
	return capabilities.Definition{}, errors.ErrNotImplemented
}

// capabilityResponse converts an MCP result into a Horizon response.
func capabilityResponse(result mcp.ToolResult) (capabilities.Response, error) {
	// TODO(MCP): encode supported result forms in Stage 2.
	return capabilities.Response{}, errors.ErrNotImplemented
}

// capabilityError maps diagnostic failures to model-safe Horizon errors.
func capabilityError(err error) *capabilities.Error {
	if err == nil {
		return nil
	}
	// TODO(MCP): convert MCP errors to Horizon errors in Stage 2.
	return &capabilities.Error{
		Message: "MCP execution is not implemented yet.",
		Cause:   err,
	}
}
