package mcp

import (
	"context"
	"encoding/json"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

// Returns the tools from the MCP server associated with the integration.
func ListTools(integration *models.Integration) (tools []*models.MCPTool, err error) {
	var (
		session *mcpsdk.ClientSession
		res     *mcpsdk.ListToolsResult
	)

	// Ensure the gateway is not shutdown
	if gw == nil {
		return nil, errors.ErrMCPShutdown
	}

	// Get this integration's client session
	if session, err = gw.sessions.GetOrCreate(integration.ID); err != nil {
		return nil, err
	}

	// Collect all tools, looping until there are no more tools to collect
	ctx := context.Background()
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
				log.Warn().
					Err(err).
					Str("integration_id", integration.ID.String()).
					Str("tool_name", tool.Name).
					Msg("could not convert mcp sdk tool to mcptool model")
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
func CallTool(tool *models.MCPTool, input any) (result string, err error) {
	var (
		session *mcpsdk.ClientSession
		res     *mcpsdk.CallToolResult
	)

	// Ensure the gateway is not shutdown
	if gw == nil {
		return "", errors.ErrMCPShutdown
	}

	// Get this integration's client session
	if session, err = gw.sessions.GetOrCreate(tool.IntegrationID); err != nil {
		return "", err
	}

	// Call tool
	params := &mcpsdk.CallToolParams{
		Name:      tool.Name,
		Arguments: input,
	}
	if res, err = session.CallTool(context.Background(), params); err != nil {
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
	// Marshal JSON
	var meta, output, input models.JSONB
	if meta, err = json.Marshal(tool.Meta); err != nil {
		return nil, err
	}
	if output, err = json.Marshal(tool.InputSchema); err != nil {
		return nil, err
	}
	if input, err = json.Marshal(tool.OutputSchema); err != nil {
		return nil, err
	}

	// Wrangle boolean pointers
	var destructive, openworld bool
	if tool.Annotations.DestructiveHint != nil {
		destructive = *tool.Annotations.DestructiveHint
	}
	if tool.Annotations.OpenWorldHint != nil {
		openworld = *tool.Annotations.OpenWorldHint
	}

	// New tool
	mcptool = &models.MCPTool{
		IntegrationID: integration.ID,
		Meta:          meta,
		Description:   tool.Description,
		Name:          tool.Name,
		Title:         tool.Title,
		InputSchema:   input,
		OutputSchema:  output,
		Annotations: &models.ToolAnnotations{
			DestructiveHint: destructive,
			IdempotentHint:  tool.Annotations.IdempotentHint,
			OpenWorldHint:   openworld,
			ReadOnlyHint:    tool.Annotations.ReadOnlyHint,
			Title:           tool.Annotations.Title,
		},
	}

	return mcptool, nil
}
