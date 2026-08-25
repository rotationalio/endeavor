package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"sort"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

// NewToolProvider constructs a provider from the integration clients and the
// persisted capabilities selected for one experiment or release.
func NewToolProvider(clients map[ulid.ULID]*Client, selected []SelectedTool) *ToolProvider {
	definitions, routes := buildToolSnapshot(selected)
	provider := &ToolProvider{
		clients:     make(map[ulid.ULID]*Client, len(clients)),
		definitions: definitions,
		routes:      routes,
	}
	maps.Copy(provider.clients, clients)
	return provider
}

// buildToolSnapshot builds a snapshot of the selected capabilities for use in
// the provider's routes and tool definitions.
func buildToolSnapshot(selected []SelectedTool) ([]capabilities.ToolDefinition, map[string]toolRoute) {
	// Sort the selected capabilities by integration ID and MCP name.
	selectedCapabilities := append([]SelectedTool(nil), selected...)
	sort.Slice(selectedCapabilities, func(i, j int) bool {
		if selectedCapabilities[i].IntegrationID != selectedCapabilities[j].IntegrationID {
			return selectedCapabilities[i].IntegrationID.Compare(selectedCapabilities[j].IntegrationID) < 0
		}
		return selectedCapabilities[i].MCPName < selectedCapabilities[j].MCPName
	})

	// Count the number of capabilities with each MCP name for later namespacing
	// if required.
	nameCounts := make(map[string]int)
	for _, capability := range selectedCapabilities {
		nameCounts[capability.MCPName]++
	}

	definitions := make([]capabilities.ToolDefinition, 0, len(selectedCapabilities))
	routes := make(map[string]toolRoute, len(selectedCapabilities))
	for _, capability := range selectedCapabilities {
		// Duplicate names get the integration ID so each route is unambiguous.
		name := capability.MCPName
		if nameCounts[name] > 1 {
			name = namespacedName(capability.IntegrationID, name)
		}

		routes[name] = toolRoute{
			CapabilityID:  capability.ID,
			IntegrationID: capability.IntegrationID,
			Name:          name,
			MCPName:       capability.MCPName,
		}

		definitions = append(definitions, capabilities.ToolDefinition{
			ToolID:        capability.ID,
			IntegrationID: capability.IntegrationID,
			Name:          name,
			Description:   capability.Description,
			InputSchema:   append(json.RawMessage(nil), capability.InputSchema...),
			OutputSchema:  append(json.RawMessage(nil), capability.OutputSchema...),
		})
	}

	return definitions, routes
}

// ListTools returns the tool definitions for this provider that have been cached
// during initialization.
func (p *ToolProvider) ListTools(ctx context.Context) (definitions []capabilities.ToolDefinition, err error) {
	return append([]capabilities.ToolDefinition(nil), p.definitions...), nil
}

// InvokeTool routes a model-facing name to the integration and original MCP name.
func (p *ToolProvider) InvokeTool(ctx context.Context, call capabilities.ToolCall) (result capabilities.ToolResult, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.provider.invoke", trace.WithAttributes(
		attribute.String("mcp.tool_name", call.Name),
		attribute.String("mcp.call_id", call.CallID),
		attribute.String("mcp.integration_id", call.IntegrationID.String()),
	))
	defer func() { end("MCP provider tool invoked", err) }()

	route, ok := p.routes[call.Name]
	if !ok {
		return capabilities.ToolResult{CallID: call.CallID}, ErrToolNotSelected
	}

	// Ensure the integration matches the route
	if !call.IntegrationID.IsZero() && call.IntegrationID != route.IntegrationID {
		return capabilities.ToolResult{CallID: call.CallID}, ErrToolNotSelected
	}

	// Ensure the call targets the persisted capability route we found.
	if !call.ToolID.IsZero() && call.ToolID != route.CapabilityID {
		return capabilities.ToolResult{CallID: call.CallID}, ErrToolNotSelected
	}

	client := p.clients[route.IntegrationID]
	if client == nil {
		return capabilities.ToolResult{CallID: call.CallID}, ErrIntegrationNotFound
	}

	remoteResult, err := client.CallTool(ctx, route.MCPName, call.Arguments)
	if err != nil {
		return capabilities.ToolResult{CallID: call.CallID}, err
	}

	mapped, err := mapToolResult(call.CallID, remoteResult)
	if err == nil {
		teltrace.AddSpanEvent(ctx, "mcp.provider.invoke.complete",
			attribute.Bool("mcp.tool_error", mapped.IsError),
		)
	}
	return mapped, err
}

// Maps MCP SDK tool results to [capabilities.ToolResult].
//
// TODO: refactor this once we know how horizon needs to take image/audio/etc.
func mapToolResult(callID string, result *mcpsdk.CallToolResult) (capabilities.ToolResult, error) {
	if result == nil {
		return capabilities.ToolResult{CallID: callID}, fmt.Errorf("%w: empty result", ErrToolCallFailed)
	}

	out := capabilities.ToolResult{
		CallID:   callID,
		IsError:  result.IsError,
		Metadata: make(map[string]any),
	}
	maps.Copy(out.Metadata, result.GetMeta())

	for _, content := range result.Content {
		mapped, err := mapContent(content)
		if err != nil {
			return capabilities.ToolResult{CallID: callID}, fmt.Errorf("%w: %v", ErrToolCallFailed, err)
		}
		out.Content = append(out.Content, mapped)
	}

	if result.StructuredContent != nil {
		out.Metadata["structuredContent"] = result.StructuredContent
	}

	return out, nil
}

// Maps MCP SDK tool call content to [capabilities.Content].
//
// TODO: refactor this once we know how horizon needs to take image/audio/etc.
func mapContent(content mcpsdk.Content) (capabilities.Content, error) {
	if content == nil {
		return capabilities.Content{}, fmt.Errorf("nil MCP content")
	}
	raw, err := content.MarshalJSON()
	if err != nil {
		return capabilities.Content{}, err
	}
	var wire struct {
		Type string          `json:"type"`
		Text string          `json:"text,omitempty"`
		Data json.RawMessage `json:"data,omitempty"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return capabilities.Content{}, err
	}
	return capabilities.Content{Type: wire.Type, Text: wire.Text, Data: append(json.RawMessage(nil), raw...)}, nil
}

// Returns a namespaced name for a tool, used for routing.
func namespacedName(integrationID ulid.ULID, name string) string {
	return name + "@" + integrationID.String()
}
