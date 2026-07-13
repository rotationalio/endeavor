package mcp

import (
	"context"
	"database/sql"
	"errors"

	"log/slog"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/mcp/session"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	resourcepkg "go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/x/rlog"
)

// ListResources lists resources from the MCP server for the integration.
func ListResources(ctx context.Context, integration *models.Integration) (resources []*models.MCPResource, err error) {
	var (
		client *Client
		res    *mcpsdk.ListResourcesResult
	)

	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.server.list_resources",
		trace.WithAttributes(attrs.ULID(resourcepkg.Integration, integration.ID)))
	defer func() {
		span.SetAttributes(attrs.Int("mcp.resources.count", len(resources)))
		if errors.Is(err, ErrServerNotCapable) {
			rlog.DebugAttrs(ctx, "mcp list resources skipped: server has no resources capability",
				slog.String("integration_id", integration.ID.String()),
				slog.Any("err", err))
			teltrace.AddSpanEvent(ctx, "mcp.list_resources.capability_skipped")
			spanEnd("skipped: no resources capability", nil)
			return
		}
		spanEnd("listed MCP resources", err)
	}()

	// Ensure the gateway is not shutdown
	if _, ok := SnapshotGateway(); !ok {
		return nil, ErrMCPShutdown
	}

	// Ensure the server has this capability
	if integration.Capabilities == nil || integration.Capabilities.Resources == nil {
		return nil, errors.Join(ErrServerNotCapable, ErrServerHasNoResources)
	}

	// Get this integration's client and session
	if client, err = getOrCreateIntegrationClient(ctx, integration.ID); err != nil {
		return nil, err
	}

	// Paginate list_resources under the session read lock; missing session is mapped to [ErrNoClientSession] below.
	resources, err = session.RunWithSessionRLock(&client.session, func(session *mcpsdk.ClientSession) ([]*models.MCPResource, error) {
		// Collect all resources, looping until there are no more resources to collect.
		params := &mcpsdk.ListResourcesParams{}
		for {
			// If there is a next cursor from the previous results then set it on the request params.
			if res != nil && res.NextCursor != "" {
				params.Cursor = res.NextCursor
			}

			// List resources from the server.
			if res, err = session.ListResources(ctx, params); err != nil {
				return nil, err
			}

			// Convert all of the resources.
			for _, resource := range res.Resources {
				var mcpresource *models.MCPResource
				if mcpresource, err = convertResource(resource, integration); err != nil {
					rlog.WarnAttrs(ctx, "could not convert mcp sdk resource to mcpresource model",
						slog.Any("err", err),
						slog.String("integration_id", integration.ID.String()),
						slog.String("resource_name", resource.Name),
					)
					teltrace.AddSpanEvent(ctx, "mcp.list_resources.convert_skipped",
						attrs.String("mcp.resource.name", resource.Name),
					)
					continue
				}
				resources = append(resources, mcpresource)
			}

			// If there is no next cursor, there are no more resources to retrieve.
			if res.NextCursor == "" {
				break
			}
		}

		return resources, nil
	})
	return resources, errNoClientSessionIfNoLive(err)
}

// ReadResource reads an MCP resource by name.
func ReadResource(ctx context.Context, resource *models.MCPResource) (result string, err error) {
	var (
		client *Client
		res    *mcpsdk.ReadResourceResult
	)

	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.server.read_resource",
		trace.WithAttributes(
			attrs.ULID(resourcepkg.Integration, resource.IntegrationID),
			attrs.String("mcp.resource.name", resource.Name),
		))
	defer func() { spanEnd("read MCP resource", err) }()

	// Ensure the gateway is not shutdown
	if _, ok := SnapshotGateway(); !ok {
		return "", ErrMCPShutdown
	}

	// Get this integration's client and session
	if client, err = getOrCreateIntegrationClient(ctx, resource.IntegrationID); err != nil {
		return "", err
	}

	// Read resource from the server under the session read lock; missing session is mapped to [ErrNoClientSession] below.
	result, err = session.RunWithSessionRLock(&client.session, func(session *mcpsdk.ClientSession) (string, error) {
		// Read resource from the server.
		params := &mcpsdk.ReadResourceParams{
			URI: resource.URI,
		}
		if res, err = session.ReadResource(ctx, params); err != nil {
			return "", errors.Join(ErrReadResourceFailed, err)
		}

		// Concatenate all textual contents from the read result.
		for _, contents := range res.Contents {
			result = result + contents.Text + "\n\n"
		}
		result = result[0 : len(result)-3] // remove final 2 newlines

		return result, nil
	})
	return result, errNoClientSessionIfNoLive(err)
}

// Converts an [mcpsdk.Resource] to an [models.MCPResource].
func convertResource(resource *mcpsdk.Resource, integration *models.Integration) (mcpresource *models.MCPResource, err error) {
	mcpresource = &models.MCPResource{
		IntegrationID: integration.ID,
		Description:   sql.NullString{String: resource.Description, Valid: resource.Description != ""},
		MimeType:      resource.MIMEType,
		Name:          resource.Name,
		Size:          resource.Size,
		Title:         resource.Title,
		URI:           resource.URI,
	}

	if resource.Meta != nil {
		mcpresource.Meta = fields.NullJSONB{}
		if err = mcpresource.Meta.MarshalFrom(resource.Meta); err != nil {
			return nil, err
		}
	}

	if resource.Annotations != nil {
		annotation := &models.ResourceAnnotation{
			LastModified: resource.Annotations.LastModified,
			Priority:     resource.Annotations.Priority,
		}

		if resource.Annotations.Audience != nil {
			for _, r := range resource.Annotations.Audience {
				annotation.Audience = append(annotation.Audience, models.Role(r))
			}
		}
		annotations := models.ResourceAnnotations{annotation}
		mcpresource.Annotations = &annotations
	}

	return mcpresource, nil
}
