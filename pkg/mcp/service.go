package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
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
		return nil, err
	}
	if len(selected) == 0 {
		return &toolSet{definitions: []Tool{}, routes: map[ToolID]toolRoute{}, usage: []ToolUsage{}}, nil
	}

	records, err := s.store.LoadTools(ctx, selected)
	if err != nil {
		rlog.ErrorAttrs(ctx, "MCP selected tool load failed", slog.Any("error", err))
		teltrace.AddSpanEvent(ctx, "mcp.tools.load.failed")
		return nil, fmt.Errorf("load selected MCP tools: %w", err)
	}

	byID := make(map[ToolID]ToolRecord, len(records))
	for _, record := range records {
		if _, requested := containsToolID(selected, record.Tool.ID); !requested {
			return nil, fmt.Errorf("MCP store returned unselected tool %s", record.Tool.ID)
		}
		if _, duplicate := byID[record.Tool.ID]; duplicate {
			return nil, fmt.Errorf("MCP store returned tool %s more than once", record.Tool.ID)
		}
		byID[record.Tool.ID] = record
	}

	set = &toolSet{
		definitions: make([]Tool, 0, len(selected)),
		routes:      make(map[ToolID]toolRoute, len(selected)),
		usage:       make([]ToolUsage, 0),
	}
	toolSet := set.(*toolSet)
	clients := make(map[ServerID]ToolClient)
	usageIndex := make(map[ServerID]int)

	for _, id := range selected {
		record, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("selected MCP tool %s was not returned by storage", id)
		}
		if record.Tool.ID.IsZero() || record.ServerID.IsZero() {
			return nil, fmt.Errorf("selected MCP tool %s has an invalid route", id)
		}

		schema, schemaErr := normalizeInputSchema(record.Tool.InputSchema)
		if schemaErr != nil {
			return nil, fmt.Errorf("MCP tool %s input schema: %w", id, schemaErr)
		}
		record.Tool.InputSchema = schema

		client, ok := clients[record.ServerID]
		if !ok {
			client, err = s.clients.NewToolClient(ctx, record.ServerID)
			if err != nil {
				rlog.ErrorAttrs(ctx, "MCP server client creation failed",
					slog.String("server_id", record.ServerID.String()),
					slog.Any("error", err),
				)
				teltrace.AddSpanEvent(ctx, "mcp.tools.client.failed", attribute.String("mcp.server_id", record.ServerID.String()))
				return nil, fmt.Errorf("create MCP client for server %s: %w", record.ServerID, err)
			}
			if client == nil {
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
		if _, ok := usageIndex[record.ServerID]; !ok {
			usageIndex[record.ServerID] = len(toolSet.usage)
			toolSet.usage = append(toolSet.usage, ToolUsage{ServerID: record.ServerID})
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

// containsToolID reports whether id appears in ids.
func containsToolID(ids []ToolID, id ToolID) (int, bool) {
	for i, candidate := range ids {
		if candidate == id {
			return i, true
		}
	}
	return 0, false
}
