package mcp

import (
	"context"
	"database/sql"
	"errors"

	"log/slog"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/mcp/session"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/x/rlog"
)

// ListPrompts lists prompts from the MCP server for the integration.
func ListPrompts(ctx context.Context, integration *models.Integration) (prompts []*models.MCPPrompt, err error) {
	var (
		client *Client
		res    *mcpsdk.ListPromptsResult
	)

	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.server.list_prompts",
		trace.WithAttributes(attrs.ULID(resource.Integration, integration.ID)))
	defer func() {
		span.SetAttributes(attrs.Int("mcp.prompts.count", len(prompts)))
		if errors.Is(err, ErrServerNotCapable) {
			rlog.DebugAttrs(ctx, "mcp list prompts skipped: server has no prompts capability",
				slog.String("integration_id", integration.ID.String()),
				slog.Any("err", err))
			teltrace.AddSpanEvent(ctx, "mcp.list_prompts.capability_skipped")
			spanEnd("skipped: no prompts capability", nil)
			return
		}
		spanEnd("listed MCP prompts", err)
	}()

	// Ensure the gateway is not shutdown
	if _, ok := SnapshotGateway(); !ok {
		return nil, ErrMCPShutdown
	}

	// Ensure the server has this capability
	if integration.Capabilities == nil || integration.Capabilities.Prompts == nil {
		return nil, errors.Join(ErrServerNotCapable, ErrServerHasNoPrompts)
	}

	// Get this integration's client and session
	if client, err = getOrCreateIntegrationClient(ctx, integration.ID); err != nil {
		return nil, err
	}

	// Paginate list_prompts under the session read lock; missing session is mapped to [ErrNoClientSession] below.
	prompts, err = session.RunWithSessionRLock(&client.session, func(session *mcpsdk.ClientSession) ([]*models.MCPPrompt, error) {
		// Collect all prompts, looping until there are no more prompts to collect.
		params := &mcpsdk.ListPromptsParams{}
		for {
			// If there is a next cursor from the previous results then set it on the request params.
			if res != nil && res.NextCursor != "" {
				params.Cursor = res.NextCursor
			}

			// List prompts from the server.
			if res, err = session.ListPrompts(ctx, params); err != nil {
				return nil, err
			}

			// Convert all of the prompts.
			for _, prompt := range res.Prompts {
				var mcpprompt *models.MCPPrompt
				if mcpprompt, err = convertPrompt(prompt, integration); err != nil {
					rlog.WarnAttrs(ctx, "could not convert mcp sdk prompt to mcpprompt model",
						slog.Any("err", err),
						slog.String("integration_id", integration.ID.String()),
						slog.String("prompt_name", prompt.Name),
					)
					teltrace.AddSpanEvent(ctx, "mcp.list_prompts.convert_skipped",
						attrs.String("mcp.prompt.name", prompt.Name),
					)
					continue
				}
				prompts = append(prompts, mcpprompt)
			}

			// If there is no next cursor, there are no more prompts to retrieve.
			if res.NextCursor == "" {
				break
			}
		}

		return prompts, nil
	})
	return prompts, errNoClientSessionIfNoLive(err)
}

// GetPrompt fetches an MCP prompt with optional arguments.
func GetPrompt(ctx context.Context, prompt *models.MCPPrompt, arguments map[string]string) (result horizon.Prompts, err error) {
	var (
		client *Client
		res    *mcpsdk.GetPromptResult
	)

	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.server.get_prompt",
		trace.WithAttributes(
			attrs.ULID(resource.Integration, prompt.IntegrationID),
			attrs.String("mcp.prompt.name", prompt.Name),
		))
	defer func() { spanEnd("fetched MCP prompt", err) }()

	// Ensure the gateway is not shutdown
	if _, ok := SnapshotGateway(); !ok {
		return nil, ErrMCPShutdown
	}

	// Get this integration's client and session
	if client, err = getOrCreateIntegrationClient(ctx, prompt.IntegrationID); err != nil {
		return nil, err
	}

	// Fetches the prompt from the MCP server for the integration using a read lock.
	result, err = session.RunWithSessionRLock(&client.session, func(session *mcpsdk.ClientSession) (horizon.Prompts, error) {
		// Fetch prompt from the server.
		params := &mcpsdk.GetPromptParams{
			Name:      prompt.Name,
			Arguments: arguments,
		}
		if res, err = session.GetPrompt(ctx, params); err != nil {
			return nil, errors.Join(ErrGetPromptFailed, err)
		}

		// Turn MCP prompt messages into our chat messages (text content only).
		result = make(horizon.Prompts, 0, len(res.Messages))
		for i, msg := range res.Messages {
			if text, ok := msg.Content.(*mcpsdk.TextContent); ok {
				roletype, _ := horizon.ParseRole(msg.Role)
				result = append(result, horizon.Prompt{
					Index:    uint(i),
					Role:     roletype,
					Template: text.Text,
				})
			}
		}

		return result, nil
	})
	return result, errNoClientSessionIfNoLive(err)
}

// Converts an [mcpsdk.Prompt] to an [models.MCPPrompt].
func convertPrompt(prompt *mcpsdk.Prompt, integration *models.Integration) (mcpprompt *models.MCPPrompt, err error) {
	mcpprompt = &models.MCPPrompt{
		IntegrationID: integration.ID,
		Name:          prompt.Name,
		Title:         prompt.Title,
		Description:   sql.NullString{String: prompt.Description, Valid: prompt.Description != ""},
	}

	if prompt.Meta != nil {
		mcpprompt.Meta = fields.NullJSONB{}
		if err = mcpprompt.Meta.MarshalFrom(prompt.Meta); err != nil {
			return nil, err
		}
	}

	if prompt.Arguments != nil {
		args := make(models.Arguments, 0, len(prompt.Arguments))
		for _, arg := range prompt.Arguments {
			args = append(args, &models.Argument{
				Description: arg.Description,
				Name:        arg.Name,
				Required:    arg.Required,
				Title:       arg.Title,
			})
		}
		mcpprompt.Arguments = &args
	}

	return mcpprompt, nil
}
