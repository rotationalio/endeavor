package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

//=============================================================================
// Catalog Discovery
//=============================================================================

// DiscoverCatalog connects to the MCP server, collects its metadata and
// advertised tools, resources, and prompts, and returns them as a snapshot.
func (c *Client) DiscoverCatalog(ctx context.Context) (snapshot *catalog.Snapshot, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.client.discover_catalog", trace.WithAttributes(
		attribute.String("mcp.integration_id", c.integrationID.String()),
	))
	defer func() {
		if err != nil {
			// We want to log an error normally, but if it's an expected registration
			// required or auth required error, then log it as a warning instead.
			logFn := rlog.ErrorAttrs
			message := "MCP catalog discovery failed"
			mapped := mapOAuthError(err)
			if errors.Is(mapped, ErrOAuthRequired) || errors.Is(mapped, ErrRegistrationRequired) {
				logFn = rlog.WarnAttrs
				message = "MCP catalog discovery paused pending OAuth configuration"
			}
			logFn(ctx, message, slog.String("error", err.Error()), slog.String("integration_id", c.integrationID.String()))
		}
		end("MCP catalog discovered", err)
	}()

	session, err := c.newSession(ctx)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.catalog_discovery.new_session_failed")
		return nil, mapOAuthError(err)
	}
	defer session.Close()

	result := session.InitializeResult()
	if result == nil {
		teltrace.AddSpanEvent(ctx, "mcp.catalog_discovery.initialize_result_nil")
		return nil, fmt.Errorf("mcp: server returned no discovery result")
	}

	integration, err := catalogIntegration(result)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.catalog_discovery.catalog_integration_failed")
		return nil, err
	}

	var tools []*sdk.Tool
	var resources []*sdk.Resource
	var prompts []*sdk.Prompt
	if integration.Capabilities != nil && integration.Capabilities.Tools != nil {
		tools, err = listTools(ctx, session)
		if err != nil {
			teltrace.AddSpanEvent(ctx, "mcp.catalog_discovery.list_tools_failed")
			return nil, mapOAuthError(err)
		}
	}
	if integration.Capabilities != nil && integration.Capabilities.Resources != nil {
		resources, err = listResources(ctx, session)
		if err != nil {
			teltrace.AddSpanEvent(ctx, "mcp.catalog_discovery.list_resources_failed")
			return nil, mapOAuthError(err)
		}
	}
	if integration.Capabilities != nil && integration.Capabilities.Prompts != nil {
		prompts, err = listPrompts(ctx, session)
		if err != nil {
			teltrace.AddSpanEvent(ctx, "mcp.catalog_discovery.list_prompts_failed")
			return nil, mapOAuthError(err)
		}
	}

	catalogTools, err := catalogTools(tools)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.catalog_discovery.catalog_tools_failed")
		return nil, err
	}
	catalogResources, err := catalogResources(resources)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.catalog_discovery.catalog_resources_failed")
		return nil, err
	}
	catalogPrompts, err := catalogPrompts(prompts)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.catalog_discovery.catalog_prompts_failed")
		return nil, err
	}

	snapshot = &catalog.Snapshot{
		Integration: integration,
		Tools:       catalogTools,
		Resources:   catalogResources,
		Prompts:     catalogPrompts,
	}

	teltrace.AddSpanEvent(ctx, "mcp.client.catalog.discovered",
		attribute.Int("mcp.tool_count", len(snapshot.Tools)),
		attribute.Int("mcp.resource_count", len(snapshot.Resources)),
		attribute.Int("mcp.prompt_count", len(snapshot.Prompts)),
	)
	return snapshot, nil
}

//=============================================================================
// SDK Conversion
//=============================================================================

// catalogIntegration converts SDK discovery metadata into a catalog record.
func catalogIntegration(result *sdk.InitializeResult) (catalog.Integration, error) {
	integration := catalog.Integration{
		ProtocolVersion: result.ProtocolVersion,
		Instructions:    result.Instructions,
	}
	var err error
	integration.Metadata, err = encodeCatalogJSON(result.GetMeta())
	if err != nil {
		return catalog.Integration{}, fmt.Errorf("encode MCP metadata: %w", err)
	}
	if result.ServerInfo != nil {
		integration.ServerInfo, err = encodeCatalogJSON(map[string]string{
			"name":    result.ServerInfo.Name,
			"title":   result.ServerInfo.Title,
			"version": result.ServerInfo.Version,
		})
		if err != nil {
			return catalog.Integration{}, fmt.Errorf("encode MCP server information: %w", err)
		}
	}
	integration.Capabilities = catalogServerCapabilities(result.Capabilities)
	return integration, nil
}

// catalogServerCapabilities converts SDK feature flags into catalog values.
func catalogServerCapabilities(source *sdk.ServerCapabilities) *catalog.ServerCapabilities {
	if source == nil {
		return nil
	}
	out := &catalog.ServerCapabilities{
		Completions:  source.Completions != nil,
		Experimental: source.Experimental != nil,
	}
	if source.Prompts != nil {
		out.Prompts = &catalog.PromptCapabilities{ListChanged: source.Prompts.ListChanged}
	}
	if source.Resources != nil {
		out.Resources = &catalog.ResourceCapabilities{
			ListChanged: source.Resources.ListChanged,
			Subscribe:   source.Resources.Subscribe,
		}
	}
	if source.Tools != nil {
		out.Tools = &catalog.ToolCapabilities{ListChanged: source.Tools.ListChanged}
	}
	return out
}

// catalogTools converts SDK tools into catalog records.
func catalogTools(source []*sdk.Tool) ([]catalog.Tool, error) {
	out := make([]catalog.Tool, 0, len(source))
	for _, tool := range source {
		if tool == nil {
			continue
		}
		metadata, err := encodeCatalogJSON(tool.Meta)
		if err != nil {
			return nil, fmt.Errorf("encode MCP tool %q metadata: %w", tool.Name, err)
		}
		inputSchema, err := encodeCatalogJSON(tool.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("encode MCP tool %q input schema: %w", tool.Name, err)
		}
		outputSchema, err := encodeCatalogJSON(tool.OutputSchema)
		if err != nil {
			return nil, fmt.Errorf("encode MCP tool %q output schema: %w", tool.Name, err)
		}
		out = append(out, catalog.Tool{
			Metadata:     metadata,
			Name:         tool.Name,
			Title:        tool.Title,
			Description:  tool.Description,
			Annotations:  catalogToolAnnotations(tool.Annotations),
			InputSchema:  inputSchema,
			OutputSchema: outputSchema,
		})
	}
	return out, nil
}

// catalogResources converts SDK resources into catalog records.
func catalogResources(source []*sdk.Resource) ([]catalog.Resource, error) {
	out := make([]catalog.Resource, 0, len(source))
	for _, resource := range source {
		if resource == nil {
			continue
		}
		metadata, err := encodeCatalogJSON(resource.Meta)
		if err != nil {
			return nil, fmt.Errorf("encode MCP resource %q metadata: %w", resource.URI, err)
		}
		out = append(out, catalog.Resource{
			Metadata:    metadata,
			URI:         resource.URI,
			Name:        resource.Name,
			Title:       resource.Title,
			Description: resource.Description,
			MimeType:    resource.MIMEType,
			Size:        resource.Size,
			Annotations: catalogResourceAnnotations(resource.Annotations),
		})
	}
	return out, nil
}

// catalogPrompts converts SDK prompts into catalog records.
func catalogPrompts(source []*sdk.Prompt) ([]catalog.Prompt, error) {
	out := make([]catalog.Prompt, 0, len(source))
	for _, prompt := range source {
		if prompt == nil {
			continue
		}
		metadata, err := encodeCatalogJSON(prompt.Meta)
		if err != nil {
			return nil, fmt.Errorf("encode MCP prompt %q metadata: %w", prompt.Name, err)
		}
		out = append(out, catalog.Prompt{
			Metadata:    metadata,
			Name:        prompt.Name,
			Title:       prompt.Title,
			Description: prompt.Description,
			Arguments:   catalogPromptArguments(prompt.Arguments),
		})
	}
	return out, nil
}

// catalogToolAnnotations converts SDK tool hints into explicit catalog values.
func catalogToolAnnotations(source *sdk.ToolAnnotations) []catalog.ToolAnnotation {
	if source == nil {
		return nil
	}
	destructive := true
	if source.DestructiveHint != nil {
		destructive = *source.DestructiveHint
	}
	openWorld := true
	if source.OpenWorldHint != nil {
		openWorld = *source.OpenWorldHint
	}
	return []catalog.ToolAnnotation{{
		DestructiveHint: destructive,
		IdempotentHint:  source.IdempotentHint,
		OpenWorldHint:   openWorld,
		ReadOnlyHint:    source.ReadOnlyHint,
		Title:           source.Title,
	}}
}

// catalogResourceAnnotations converts SDK resource hints into catalog values.
func catalogResourceAnnotations(source *sdk.Annotations) []catalog.ResourceAnnotation {
	if source == nil {
		return nil
	}
	audience := make([]string, len(source.Audience))
	for index, role := range source.Audience {
		audience[index] = string(role)
	}
	return []catalog.ResourceAnnotation{{
		Audience:     audience,
		LastModified: source.LastModified,
		Priority:     source.Priority,
	}}
}

// catalogPromptArguments converts SDK prompt arguments into catalog values.
func catalogPromptArguments(source []*sdk.PromptArgument) []catalog.PromptArgument {
	if len(source) == 0 {
		return nil
	}
	out := make([]catalog.PromptArgument, 0, len(source))
	for _, argument := range source {
		if argument == nil {
			continue
		}
		out = append(out, catalog.PromptArgument{
			Name:        argument.Name,
			Title:       argument.Title,
			Description: argument.Description,
			Required:    argument.Required,
		})
	}
	return out
}

// encodeCatalogJSON returns canonical JSON for one optional SDK value.
func encodeCatalogJSON(value any) (json.RawMessage, error) {
	if value == nil {
		return nil, nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	if string(data) == "null" {
		return nil, nil
	}
	return json.RawMessage(data), nil
}
