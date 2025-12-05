package mcp

import (
	"go.rtnl.ai/endeavor/pkg/store/models"
	// mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func ListResources(integration *models.Integration) []*models.MCPResource {
	// TODO check the sesson cache for this integration
	// 		TODO  create a session for the integration (connect to the server)

	// TODO call the mcp sdk to list tools

	return nil // TODO return the tools as MCPTools
}

type ResourceResponse struct {
	//TODO
}

func ReadResource(resource *models.MCPResource) *ResourceResponse {
	// TODO

	return nil
}
