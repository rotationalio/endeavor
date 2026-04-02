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

// Returns the resources from the MCP server associated with the integration.
func ListResources(ctx context.Context, integration *models.Integration) (resources []*models.MCPResource, err error) {
	var (
		client Client
		res    *mcpsdk.ListResourcesResult
	)

	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.server.list_resources",
		trace.WithAttributes(teltrace.EndeavorString("integration.id", integration.ID.String())))
	defer func() {
		if err == nil {
			span.SetAttributes(teltrace.EndeavorInt("mcp.resources.count", len(resources)))
		}
		spanEnd("listed MCP resources", err)
	}()

	// Ensure the gateway is not shutdown
	if gw == nil {
		return nil, errors.ErrMCPShutdown
	}

	// Ensure the server has this capability
	if integration.Capabilities == nil || integration.Capabilities.Resources == nil {
		return nil, errors.Join(errors.ErrServerNotCapable, errors.New("server has no resources"))
	}

	// Get this integration's client
	if client, err = gw.cache.GetOrCreate(integration.ID, NewClient); err != nil {
		return nil, err
	}
	session := client.ClientSession

	// Collect all resources, looping until there are no more resources to collect
	params := &mcpsdk.ListResourcesParams{}
	for {
		// If there is a next cursor from the previous results then set it on
		// the request params
		if res != nil && res.NextCursor != "" {
			params.Cursor = res.NextCursor
		}

		// List resources from the server
		if res, err = session.ListResources(ctx, params); err != nil {
			return nil, err
		}

		// Convert all of the resources
		for _, resource := range res.Resources {
			var mcpresource *models.MCPResource
			if mcpresource, err = convertResource(resource, integration); err != nil {
				rlog.WarnAttrs(ctx, "could not convert mcp sdk resource to mcpresource model",
					slog.Any("err", err),
					slog.String("integration_id", integration.ID.String()),
					slog.String("resource_name", resource.Name),
				)
				teltrace.AddSpanEvent(ctx, "mcp.list_resources.convert_skipped",
					teltrace.EndeavorString("mcp.resource.name", resource.Name),
					teltrace.EndeavorString("convert.error", err.Error()),
				)
				continue
			}
			resources = append(resources, mcpresource)
		}

		// If there is no next cursor, there are no more resources to retrieve
		if res.NextCursor == "" {
			break
		}
	}

	return resources, nil
}

// Reads and returns the requested MCP resource.
func ReadResource(ctx context.Context, resource *models.MCPResource) (result string, err error) {
	var (
		client Client
		res    *mcpsdk.ReadResourceResult
	)

	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.server.read_resource",
		trace.WithAttributes(
			teltrace.EndeavorString("integration.id", resource.IntegrationID.String()),
			teltrace.EndeavorString("mcp.resource.name", resource.Name),
		))
	defer func() { spanEnd("read MCP resource", err) }()

	// Ensure the gateway is not shutdown
	if gw == nil {
		return "", errors.ErrMCPShutdown
	}

	// Get this integration's client
	if client, err = gw.cache.GetOrCreate(resource.IntegrationID, NewClient); err != nil {
		return "", err
	}
	session := client.ClientSession

	// Read resource
	params := &mcpsdk.ReadResourceParams{
		URI: resource.URI,
	}
	if res, err = session.ReadResource(ctx, params); err != nil {
		return "", errors.Join(errors.ErrReadResourceFailed, err)
	}

	// Process the result of the read resource by concatenating all of the
	// textual contents together
	for _, contents := range res.Contents {
		result = result + contents.Text + "\n\n"
	}
	result = result[0 : len(result)-3] // remove final 2 newlines

	return result, nil
}

// Converts an [mcpsdk.Resource] to an [models.MCPResource].
func convertResource(resource *mcpsdk.Resource, integration *models.Integration) (mcpresource *models.MCPResource, err error) {
	mcpresource = &models.MCPResource{
		IntegrationID: integration.ID,
		Description:   resource.Description,
		MimeType:      resource.MIMEType,
		Name:          resource.Name,
		Size:          resource.Size,
		Title:         resource.Title,
		URI:           resource.URI,
	}

	if resource.Meta != nil {
		if mcpresource.Meta, err = json.Marshal(resource.Meta); err != nil {
			return nil, err
		}
	}

	if resource.Annotations != nil {
		mcpresource.Annotations = &models.Annotations{
			LastModified: resource.Annotations.LastModified,
			Priority:     resource.Annotations.Priority,
		}

		if resource.Annotations.Audience != nil {
			for _, r := range resource.Annotations.Audience {
				mcpresource.Annotations.Audience = append(mcpresource.Annotations.Audience, models.Role(r))
			}
		}
	}

	return mcpresource, nil
}
