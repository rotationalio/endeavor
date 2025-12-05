package mcp

import (
	"go.rtnl.ai/endeavor/pkg/store/models"
	// mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func ListPrompts(integration *models.Integration) []*models.MCPPrompt {
	// TODO check the sesson cache for this integration
	// 		TODO  create a session for the integration (connect to the server)

	// TODO call the mcp sdk to list tools

	return nil // TODO return the tools as MCPTools
}

type PromptResponse struct {
	//TODO
}

func GetPrompt(prompt *models.MCPPrompt) *PromptResponse {
	// TODO

	return nil
}
