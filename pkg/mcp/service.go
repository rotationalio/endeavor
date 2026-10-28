package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

// Client is a stateless MCP SDK adapter for one integration.
type Client struct {
	integrationID ulid.ULID
	endpoint      string
	sdk           *sdk.Client
	transport     *sdk.StreamableClientTransport
}

// ConnectionConfig contains the endpoint identity required to construct a
// stateless MCP client.
type ConnectionConfig struct {
	IntegrationID ulid.ULID
	Endpoint      string
}

// ToolService loads definitions and prepares execution-local server clients.
type ToolService struct {
	store   ToolStore
	clients ToolClientFactory
}

// NewToolService constructs the tool service.
func NewToolService(store ToolStore, clients ToolClientFactory) (*ToolService, error) {
	if store == nil {
		return nil, errors.New("MCP tool store is required")
	}
	if clients == nil {
		return nil, errors.New("MCP tool client factory is required")
	}
	return &ToolService{store: store, clients: clients}, nil
}

// LoadTools prepares the selected tools as a set.
func (s *ToolService) LoadTools(ctx context.Context, ids []ToolID) (set ToolSet, err error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.tools.load",
		trace.WithAttributes(attribute.Int("mcp.tool_count", len(ids))),
	)
	defer func() { spanEnd("MCP tools loaded", err) }()

	selected, err := uniqueToolIDs(ids)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.tools.selection.invalid")
		return nil, err
	}
	if len(selected) == 0 {
		return &toolSet{
			definitions: []Tool{},
			routes:      map[ToolID]toolRoute{},
			usage:       map[ServerID]ToolUsage{},
		}, nil
	}

	records, err := s.store.LoadTools(ctx, selected)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.tools.load.failed")
		return nil, fmt.Errorf("load selected MCP tools: %w", err)
	}

	byID := make(map[ToolID]ToolRecord, len(records))
	for _, record := range records {
		byID[record.Tool.ID] = record
	}

	toolSet := &toolSet{
		definitions: make([]Tool, 0, len(selected)),
		routes:      make(map[ToolID]toolRoute, len(selected)),
		usage:       make(map[ServerID]ToolUsage),
		usageOrder:  make([]ServerID, 0),
	}
	set = toolSet
	clients := make(map[ServerID]ToolClient)

	for _, id := range selected {
		record := byID[id]
		schema, schemaErr := normalizeInputSchema(record.Tool.InputSchema)
		if schemaErr != nil {
			teltrace.AddSpanEvent(ctx, "mcp.tools.schema.invalid", attribute.String("mcp.tool_id", id.String()))
			return nil, fmt.Errorf("MCP tool %s input schema: %w", id, schemaErr)
		}
		record.Tool.InputSchema = schema

		client, ok := clients[record.ServerID]
		if !ok {
			client, err = s.clients.NewToolClient(ctx, record.ServerID)
			if err != nil {
				teltrace.AddSpanEvent(ctx, "mcp.tools.client.failed", attribute.String("mcp.server_id", record.ServerID.String()))
				return nil, fmt.Errorf("create MCP client for server %s: %w", record.ServerID, err)
			}
			if client == nil {
				teltrace.AddSpanEvent(ctx, "mcp.tools.client.missing", attribute.String("mcp.server_id", record.ServerID.String()))
				return nil, fmt.Errorf("MCP client factory returned no client for server %s", record.ServerID)
			}
			clients[record.ServerID] = client
		}

		toolSet.definitions = append(toolSet.definitions, record.Tool)
		toolSet.routes[id] = toolRoute{
			serverID:   record.ServerID,
			remoteName: record.Tool.Name,
			client:     client,
		}
		if _, ok := toolSet.usage[record.ServerID]; !ok {
			toolSet.usage[record.ServerID] = ToolUsage{ServerID: record.ServerID}
			toolSet.usageOrder = append(toolSet.usageOrder, record.ServerID)
		}
	}

	return set, nil
}

// normalizeInputSchema returns an valid object schema or the default object
// schema when the stored schema is absent.
func normalizeInputSchema(schema json.RawMessage) (json.RawMessage, error) {
	if len(schema) == 0 {
		return json.RawMessage(`{"type":"object","properties":{}}`), nil
	}

	var value map[string]any
	if err := json.Unmarshal(schema, &value); err != nil {
		return nil, fmt.Errorf("decode JSON object schema: %w", err)
	}
	if value == nil {
		return nil, errors.New("input schema must be a JSON object")
	}

	return append(json.RawMessage(nil), schema...), nil
}

// uniqueToolIDs returns tool IDs once, in input order.
func uniqueToolIDs(ids []ToolID) ([]ToolID, error) {
	seen := make(map[ToolID]struct{}, len(ids))
	unique := make([]ToolID, 0, len(ids))
	for _, id := range ids {
		if id.IsZero() {
			return nil, errors.New("MCP tool ID is required")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique, nil
}
