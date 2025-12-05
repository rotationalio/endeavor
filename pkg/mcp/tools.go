package mcp

import (
	"go.rtnl.ai/endeavor/pkg/store/models"
	// mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func ListTools(integration *models.Integration) []*models.MCPTool {
	// TODO check the sesson cache for this integration
	// 		TODO  create a session for the integration (connect to the server)

	// TODO call the mcp sdk to list tools

	return nil // TODO return the tools as MCPTools
}

type ToolResponse struct {
	//TODO
}

func CallTool(tool *models.MCPTool, input *models.JSONB) *ToolResponse {
	// TODO

	return nil
}
