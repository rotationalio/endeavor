// Package mcp mounts MCP servers on Endeavor's HTTP router.
//
// # Lifecycle
//
// Call [Init] once after application configuration and the store are ready. It
// builds the registered servers and captures startup settings.  [Init] receives
// [Dependencies] for the store, blob store, and release-route refresh callback.
// Add new tool dependencies to [Dependencies] and wire them through
// initialization and tool registration when needed.
//
// After the Gin router and authentication middleware are ready, call [Start] to
// mount the MCP routes. Requests pass through authentication, the claims-context
// bridge, startup policy, and the SDK handler. Settings are read-only while
// serving; call [Shutdown] before initializing a new server lifecycle with
// changed settings.
//
// # Adding a server endpoint
//
// Add an [Initializer] that builds a [tools.Registry] and a [Server]. Set
// [Metadata.Endpoint] to the route segment; [Start] mounts the server under
// `/mcp/{endpoint}`. Define the [Initializer] type and initializer list in
// `initializers.go`, then add the new server initializer to the list. Keep each
// [tools.Registry] limited to tools intended for that endpoint.
//
// For example, the platform server exposes named tools at `/mcp`, while the
// generic API server can expose a filtered registry at `/mcp/api`.
//
// This package owns MCP transport, claims-context bridging, SDK result
// adaptation, and tool policy. A tool must receive authenticated caller scope;
// application operations must still authorize access to their resources.
package mcp
