// Package mcp provides Endeavor's inbound MCP servers on the main Gin router.
//
// # Adding tools
//
//   - Add the canonical string name in `tools/name.go` and add to
//     [tools.registeredNames] so that [tools.ParseName] recognizes it.
//   - Define the [tools.Tool] in its related group file, for example
//     `tools/platform_tools.go`. Ensure the [tools.Tool.Writes] flag is set
//     to `true` for write operations and `false` for read-only operations.
//   - Add the tool to the [tools.Registry] for the server that exposes it. A
//     registry must contain only the tools intended for that server.
//   - Embed [tools.ToolOutput] in a tool-specific output type to include shared
//     result fields alongside fields specific to that operation. Return errors
//     using [tools.NewToolError].
//   - Test the tool factory directly with a mock store by calling
//     [tools.Tool.Handler]. These tests do not need [Init], [Start], Gin, or an
//     MCP client.
//   - Reuse shared API, service, or store logic for validation and persistence,
//     such as using the API types to validate inputs. Do not call a Gin handler
//     from a tool or duplicate business rules there.
//
// Example definition and direct test:
//
//	// Identifies the list operation in the registry.
//	const ListAgents Name = "list_agents"
//
//	// Builds the read-only tool definition.
//	func ListAgentsTool(st *store.Store) Tool {
//	    return Tool{
//	        Name: ListAgents, Description: "List agents.",
//	        InputSchema: json.RawMessage(`{"type":"object"}`),
//	        Writable: false,
//	        Handler: listAgents(st),
//	    }
//	}
//
//	tool := ListAgentsTool(mockStore)
//	result, err := tool.Handler(ctx, json.RawMessage(`{}`))
//
// # Registering and mounting servers
//
//   - Create one registry for each MCP server. Each registry contains only its
//     tools, and each server uses a route relative to the shared `/mcp` Gin
//     group.
//   - During [Init], construct each server with [NewServer] inside a helper,
//     passing [Metadata] with its endpoint and the server's [tools.Registry].
//     Construction converts neutral [tools.Tool] definitions to SDK definitions
//     and installs the shared HTTP and per-tool policy wrappers. Add each helper
//     to the [initializers] list to register its server.
//   - Initialization reads the application config with [config.Get], copies its
//     server settings into local runtime state, and runs each of the registered
//     [initializers].
//   - After Gin middleware and normal authentication are configured, call
//     [Start] to mount all registered server routes and the authenticated
//     config route once.
//   - The HTTP wrapper checks the server-enabled setting on every request
//     and returns 404 without calling the SDK handler when disabled. The tool
//     wrapper checks server enablement, include/exclude selection, and the
//     writable-tools setting before calling the tool handler. Runtime
//     tool-list changes are synchronized to the SDK server without changing
//     Gin's route table.
//
// Server construction inside [Init] follows this pattern (put this inside a
// helper to keep [Init] uncluttered):
//
//	registry := tools.Registry{tools.CreateAgentTool(st)}
//	server, err := NewServer(
//	    Metadata{Name: "endeavor", Version: version, Endpoint: ""},
//	    registry,
//	)
//
// Application server initialization calls only [Init] and [Start]:
//
//	if err := mcpserver.Init(st); err != nil {
//	    return err
//	}
//
//	// After authentication middleware has been installed:
//	if err := mcpserver.Start(router, authHandler); err != nil {
//	    return err
//	}
//
// # Configuration
//
// The inbound-server settings are held in [config.MCPServerConfig]. [Init]
// copies those settings into concurrency-safe [RuntimeOptions]; config
// requests do not mutate the application config. Startup defaults disable
// MCP and disallow writes. Runtime changes are in-memory.
//
// An authenticated PATCH to `/mcp/config` accepts any non-empty subset of
// these fields. Omitted fields remain unchanged:
//
//		PATCH /mcp/config
//		Authorization: Bearer <access-token>
//		Content-Type: application/json
//
//		{
//		  "enabled": true,
//		  "allow_writes": false,
//		  "include": ["create_agent"],
//		  "exclude": []
//		}
//
//	  - `enabled`: allows MCP transport requests when true. Disabled requests
//	    return 404. Default: false.
//	  - `allow_writes`: permits tools whose [tools.Tool] definition has
//	    `Writable` set to run. Read-only tools do not require this setting.
//	    Default: false.
//	  - `include`: replaces the full inclusion list. An empty list includes every
//	    registered tool before exclusions.
//	  - `exclude`: replaces the full exclusion list. Exclusion takes
//	    precedence over inclusion. An empty list adds no exclusions.
//
// Include and exclude accept canonical tool names and replace their entire
// lists; use [] to clear a list. Null, unknown names, and unknown fields are
// rejected without applying any part of the patch. The authenticated config
// endpoint stays available while MCP is disabled.
//
// # Connecting and authentication
//
// Configure the MCP client with the endpoint URL supplied for the deployment
// and add this header to MCP requests:
//
//	Authorization: Bearer <access-token>
//
// Endeavor uses its normal authentication middleware for MCP transport and
// config requests. Quarterdeck API credentials are a client ID and secret;
// exchange them through Quarterdeck's existing authentication endpoint and
// use the returned access token. Endeavor does not accept the raw client
// ID/secret as a bearer token and the MCP server does not perform credential
// exchange or token refresh.
package mcp
