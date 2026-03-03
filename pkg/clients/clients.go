package clients

import (
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/ulid"
)

// MCPSessionConfig identifies an MCP integration by ID. Use with GetOrCreate
// to obtain an MCP client session for that integration.
type MCPSessionConfig struct { //FIXME: move this to the mcp package and make sure it has the actual client details
	IntegrationID ulid.ULID
}

// GetOrCreate returns a client of type T for the given config, creating it if
// necessary. The type of conf determines which client is created:
//
//   - MCPSessionConfig or *MCPSessionConfig → *mcpsdk.ClientSession (via mcp.GetOrCreateSession)
//   - config.InferenceConfig → inference.Client (via inference.New)
//
// Call with the desired concrete type as the type parameter, e.g.:
//
//	session, err := clients.GetOrCreate[*mcpsdk.ClientSession](clients.MCPSessionConfig{IntegrationID: id})
//	inf, err := clients.GetOrCreate[inference.Client](myInferenceConfig)
//
// If conf is not a supported type, or if T does not match the client produced
// by that config, GetOrCreate returns the zero value and an error.
func GetOrCreate[T any](conf any) (client T, err error) { // FIXME: review this function and make sure it is correct and complete it for all possible client types
	var result any
	switch c := conf.(type) {
	case MCPSessionConfig:
		result, err = mcp.GetOrCreateSession(c.IntegrationID)
	case *MCPSessionConfig:
		if c == nil {
			err = errors.New("MCPSessionConfig is nil")
			break
		}
		result, err = mcp.GetOrCreateSession(c.IntegrationID)
	case config.InferenceConfig:
		result, err = inference.New(c)
	default:
		var zero T
		return zero, errors.Fmt("unsupported config type: %T", conf)
	}

	if err != nil {
		var zero T
		return zero, err
	}

	client, ok := result.(T)
	if !ok {
		var zero T
		return zero, errors.Fmt("requested client type %T does not match produced type %T", zero, result)
	}
	return client, nil
}
