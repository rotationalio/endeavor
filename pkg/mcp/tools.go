package mcp

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"log/slog"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/mcp/compare"
	"go.rtnl.ai/endeavor/pkg/mcp/session"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// ListTools lists tools from the MCP server for the integration.
func ListTools(ctx context.Context, integration *models.Integration) (tools []*models.MCPTool, inputSchemas, outputSchemas []*compare.ToolSchemaData, err error) {
	var (
		client *Client
		res    *mcpsdk.ListToolsResult
	)

	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.server.list_tools",
		trace.WithAttributes(attrs.ULID(resource.Integration, integration.ID)))
	defer func() {
		span.SetAttributes(attrs.Int("mcp.tools.count", len(tools)))
		if errors.Is(err, ErrServerNotCapable) {
			rlog.DebugAttrs(ctx, "mcp list tools skipped: server has no tools capability",
				slog.String("integration_id", integration.ID.String()),
				slog.Any("err", err))
			teltrace.AddSpanEvent(ctx, "mcp.list_tools.capability_skipped")
			spanEnd("skipped: no tools capability", nil)
			return
		}
		spanEnd("listed MCP tools", err)
	}()

	// Ensure the gateway is not shutdown
	if _, ok := SnapshotGateway(); !ok {
		return nil, nil, nil, ErrMCPShutdown
	}

	// Ensure the server has this capability
	if integration.Capabilities == nil || integration.Capabilities.Tools == nil {
		return nil, nil, nil, errors.Join(ErrServerNotCapable, ErrServerHasNoTools)
	}

	// Get this integration's client and session
	if client, err = getOrCreateIntegrationClient(ctx, integration.ID); err != nil {
		return nil, nil, nil, err
	}

	// Paginate list_tools under the session read lock. Missing session returns [session.ErrNoLiveSession]
	// from the helper; map to [ErrNoClientSession] below for this RPC shape.
	tools, err = session.RunWithSessionRLock(&client.session, func(session *mcpsdk.ClientSession) ([]*models.MCPTool, error) {
		// Collect all tools, looping until there are no more tools to collect.
		params := &mcpsdk.ListToolsParams{}
		for {
			// If there is a next cursor from the previous results then set it on the request params.
			if res != nil && res.NextCursor != "" {
				params.Cursor = res.NextCursor
			}

			// List tools from the server.
			if res, err = session.ListTools(ctx, params); err != nil {
				return nil, err
			}

			// Convert all of the tools.
			for _, tool := range res.Tools {
				var mcptool *models.MCPTool
				if mcptool, err = convertTool(tool, integration); err != nil {
					rlog.WarnAttrs(ctx, "could not convert mcp sdk tool to mcptool model",
						slog.Any("err", err),
						slog.String("integration_id", integration.ID.String()),
						slog.String("tool_name", tool.Name),
					)
					teltrace.AddSpanEvent(ctx, "mcp.list_tools.convert_skipped",
						attrs.String("mcp.tool.name", tool.Name),
					)
					continue
				}

				// Convert and collect the tool schema data.
				var inputSchema, outputSchema *compare.ToolSchemaData
				if inputSchema, outputSchema, err = collectToolSchemaData(tool, integration.ID); err != nil {
					rlog.WarnAttrs(ctx, "could not normalize mcp sdk tool schema payload",
						slog.Any("err", err),
						slog.String("integration_id", integration.ID.String()),
						slog.String("tool_name", tool.Name),
					)
					teltrace.AddSpanEvent(ctx, "mcp.list_tools.schema_convert_skipped",
						attrs.String("mcp.tool.name", tool.Name),
					)
					continue
				}
				if inputSchema != nil {
					inputSchemas = append(inputSchemas, inputSchema)
				}
				if outputSchema != nil {
					outputSchemas = append(outputSchemas, outputSchema)
				}
				tools = append(tools, mcptool)
			}

			// If there is no next cursor, there are no more tools to retrieve.
			if res.NextCursor == "" {
				break
			}
		}

		return tools, nil
	})
	return tools, inputSchemas, outputSchemas, errNoClientSessionIfNoLive(err)
}

// CallTool invokes an MCP tool. Retries once after reconnect when the transport likely failed.
func CallTool(ctx context.Context, tool *models.MCPTool, input any) (result string, err error) {
	var (
		client *Client
		res    *mcpsdk.CallToolResult
	)

	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.server.call_tool",
		trace.WithAttributes(
			attrs.ULID(resource.Integration, tool.IntegrationID),
			attrs.String("mcp.tool.name", tool.Name),
		))
	defer func() { spanEnd("MCP tool call completed", err) }()

	// Ensure the gateway is not shutdown
	if _, ok := SnapshotGateway(); !ok {
		return "", ErrMCPShutdown
	}

	// Get this integration's client
	if client, err = getOrCreateIntegrationClient(ctx, tool.IntegrationID); err != nil {
		return "", err
	}

	params := &mcpsdk.CallToolParams{
		Name:      tool.Name,
		Arguments: input,
	}

	// Up to two attempts: retry once after transport-level repair.
	for attempt := range 2 {
		// Run with snapshot to avoid holding the session lock while calling CallTool.
		err = session.RunWithSessionSnapshot(&client.session, func(sess *mcpsdk.ClientSession) error {
			var cerr error
			res, cerr = sess.CallTool(ctx, params)
			return cerr
		})
		if err == nil {
			break
		}
		err = errNoClientSessionIfNoLive(err)

		if attempt == 0 && transportLikelyEndedSession(err) {
			if rerr := client.repairSession(ctx); rerr != nil {
				return "", errors.Join(ErrToolCallFailed, rerr)
			}

			if gw, ok := SnapshotGateway(); ok {
				gw.cache.Put(tool.IntegrationID, client)
			}

			continue
		}

		return "", errors.Join(ErrToolCallFailed, err)
	}

	// Process the result of the tool call by concatenating all of the textual
	// content together; if there is an error it will also be in this content
	for _, content := range res.Content {
		if text, ok := content.(*mcpsdk.TextContent); ok {
			result = result + text.Text + "\n\n"
		}
	}

	// If the tool call was an error, return an error
	if res.IsError {
		return "", errors.Join(ErrToolCallFailed, errors.New(result))
	}

	return result, nil
}

// Converts an [mcpsdk.Tool] into a new [models.MCPTool].
func convertTool(tool *mcpsdk.Tool, integration *models.Integration) (mcptool *models.MCPTool, err error) {
	mcptool = &models.MCPTool{
		IntegrationID: integration.ID,
		Integration:   integration,
		Description:   sql.NullString{String: tool.Description, Valid: tool.Description != ""},
		Name:          tool.Name,
		Title:         tool.Title,
	}

	if tool.Meta != nil {
		mcptool.Meta = fields.NullJSONB{}
		if err = mcptool.Meta.MarshalFrom(tool.Meta); err != nil {
			return nil, err
		}
	}
	if tool.Annotations != nil {
		annotation := &models.ToolAnnotation{
			IdempotentHint: tool.Annotations.IdempotentHint,
			ReadOnlyHint:   tool.Annotations.ReadOnlyHint,
			Title:          tool.Annotations.Title,
		}

		if tool.Annotations.DestructiveHint != nil {
			annotation.DestructiveHint = *tool.Annotations.DestructiveHint
		}
		if tool.Annotations.OpenWorldHint != nil {
			annotation.OpenWorldHint = *tool.Annotations.OpenWorldHint
		}
		annotations := models.ToolAnnotations{annotation}
		mcptool.Annotations = &annotations
	}

	return mcptool, nil
}

// Collects the input and output schema data for an MCP tool.
func collectToolSchemaData(tool *mcpsdk.Tool, integrationID ulid.ULID) (input, output *compare.ToolSchemaData, err error) {
	if tool.InputSchema != nil {
		if input, err = newToolSchemaData(tool.Name, "input", tool.InputSchema, integrationID); err != nil {
			return nil, nil, err
		}
	}
	if tool.OutputSchema != nil {
		if output, err = newToolSchemaData(tool.Name, "output", tool.OutputSchema, integrationID); err != nil {
			return nil, nil, err
		}
	}
	return input, output, nil
}

// Creates a new [compare.ToolSchemaData] for an MCP tool's input or output schema.
func newToolSchemaData(toolName, kind string, payload any, integrationID ulid.ULID) (*compare.ToolSchemaData, error) {
	toolSlug := slugify.Slugify(toolName)
	if len(toolSlug) > 64 {
		toolSlug = toolSlug[:64]
	}

	schema := &models.Schema{
		Name: fmt.Sprintf("%s %s schema", toolName, kind),
		// "mcp-input-tool-name-1ZV3Q20J2J7C6Q6W5K76K961K" or "mcp-output-tool-name-1ZV3Q20J2J7C6Q6W5K76K961K"
		Slug:     fmt.Sprintf("mcp-%s-%s-%s", kind, toolSlug, integrationID.String()),
		MimeType: string(media.ApplicationSchemaJSON),
		Version:  "0", // always version 0 for now
	}
	if err := schema.SetJSONData(payload); err != nil {
		return nil, err
	}

	return &compare.ToolSchemaData{
		ToolName: toolName,
		Schema:   schema,
	}, nil
}
