package mcp

import (
	"context"
	"encoding/json"

	"log/slog"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

// Returns the tools from the MCP server associated with the integration.
func ListTools(ctx context.Context, integration *models.Integration) (tools []*models.MCPTool, err error) {
	var (
		client Client
		res    *mcpsdk.ListToolsResult
	)

	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.server.list_tools",
		trace.WithAttributes(teltrace.EndeavorString("integration.id", integration.ID.String())))
	defer func() {
		if err == nil {
			span.SetAttributes(teltrace.EndeavorInt("mcp.tools.count", len(tools)))
		}
		spanEnd("listed MCP tools", err)
	}()

	// Ensure the gateway is not shutdown
	if gw == nil {
		return nil, errors.ErrMCPShutdown
	}

	// Ensure the server has this capability
	if integration.Capabilities == nil || integration.Capabilities.Tools == nil {
		return nil, errors.Join(errors.ErrServerNotCapable, errors.New("server has no tools"))
	}

	// Get this integration's client
	if client, err = gw.cache.GetOrCreate(integration.ID, NewClient); err != nil {
		return nil, err
	}
	session := client.ClientSession

	// Collect all tools, looping until there are no more tools to collect
	params := &mcpsdk.ListToolsParams{}
	for {
		// If there is a next cursor from the previous results then set it on
		// the request params
		if res != nil && res.NextCursor != "" {
			params.Cursor = res.NextCursor
		}

		// List tools from the server
		if res, err = session.ListTools(ctx, params); err != nil {
			return nil, err
		}

		// Convert all of the tools
		for _, tool := range res.Tools {
			var mcptool *models.MCPTool
			if mcptool, err = convertTool(tool, integration); err != nil {
				rlog.WarnAttrs(ctx, "could not convert mcp sdk tool to mcptool model",
					slog.Any("err", err),
					slog.String("integration_id", integration.ID.String()),
					slog.String("tool_name", tool.Name),
				)
				teltrace.AddSpanEvent(ctx, "mcp.list_tools.convert_skipped",
					teltrace.EndeavorString("mcp.tool.name", tool.Name),
					teltrace.EndeavorString("convert.error", err.Error()),
				)
				continue
			}
			tools = append(tools, mcptool)
		}

		// If there is no next cursor, there are no more tools to retrieve
		if res.NextCursor == "" {
			break
		}
	}

	return tools, nil
}

// Calls the MCP tool with the given input. The input must be able to be
// marshalled to JSON and the structure must match the tools input schema.
func CallTool(ctx context.Context, tool *models.MCPTool, input any) (result string, err error) {
	var (
		client Client
		res    *mcpsdk.CallToolResult
	)

	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.server.call_tool",
		trace.WithAttributes(
			teltrace.EndeavorString("integration.id", tool.IntegrationID.String()),
			teltrace.EndeavorString("mcp.tool.name", tool.Name),
		))
	defer func() { spanEnd("MCP tool call completed", err) }()

	// Ensure the gateway is not shutdown
	if gw == nil {
		return "", errors.ErrMCPShutdown
	}

	// Get this integration's client
	if client, err = gw.cache.GetOrCreate(tool.IntegrationID, NewClient); err != nil {
		return "", err
	}
	session := client.ClientSession

	// Call tool
	params := &mcpsdk.CallToolParams{
		Name:      tool.Name,
		Arguments: input,
	}
	if res, err = session.CallTool(ctx, params); err != nil {
		return "", errors.Join(errors.ErrToolCallFailed, err)
	}

	// Process the result of the tool call by concatenating all of the textual
	// content together; if there is an error it will also be in this content
	for _, content := range res.Content {
		if text, ok := content.(*mcpsdk.TextContent); ok {
			result = result + text.Text + "\n\n"
		}
	}
	result = result[0 : len(result)-3] // remove final 2 newlines

	// If the tool call was an error, return an error
	if res.IsError {
		return "", errors.Join(errors.ErrToolCallFailed, errors.New(result))
	}

	return result, nil
}

// Converts an [mcpsdk.Tool] into a new [models.MCPTool].
func convertTool(tool *mcpsdk.Tool, integration *models.Integration) (mcptool *models.MCPTool, err error) {
	mcptool = &models.MCPTool{
		IntegrationID: integration.ID,
		Description:   tool.Description,
		Name:          tool.Name,
		Title:         tool.Title,
	}

	if tool.Meta != nil {
		if mcptool.Meta, err = json.Marshal(tool.Meta); err != nil {
			return nil, err
		}
	}
	if tool.InputSchema != nil {
		if mcptool.InputSchema, err = json.Marshal(tool.InputSchema); err != nil {
			return nil, err
		}
	}
	if tool.OutputSchema != nil {
		if mcptool.OutputSchema, err = json.Marshal(tool.OutputSchema); err != nil {
			return nil, err
		}
	}

	if tool.Annotations != nil {
		mcptool.Annotations = &models.ToolAnnotations{
			IdempotentHint: tool.Annotations.IdempotentHint,
			ReadOnlyHint:   tool.Annotations.ReadOnlyHint,
			Title:          tool.Annotations.Title,
		}

		if tool.Annotations.DestructiveHint != nil {
			mcptool.Annotations.DestructiveHint = *tool.Annotations.DestructiveHint
		}
		if tool.Annotations.OpenWorldHint != nil {
			mcptool.Annotations.OpenWorldHint = *tool.Annotations.OpenWorldHint
		}
	}

	return mcptool, nil
}
