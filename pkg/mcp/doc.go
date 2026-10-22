// Package mcp provides neutral contracts and runtime adapters for selected
// Model Context Protocol tools. Catalog discovery, OAuth refresh, and transport
// remain separate from execution-local tool loading and invocation.
//
// # MCP initialization
//
// Compose MCP with its narrow storage port and the OAuth manager (See pkg/oauth
// docs for details on OAuth configuration):
//
//	err := mcp.Initialize(mcpStorage, oauthManager)
//	if err != nil {
//	    return err
//	}
//	mcp.Start()
//	defer mcp.Shutdown()
//
// The refresh service updates integration capabilities and retains stable
// capability records when an experiment or release still references one.
// The mcp/refresh package exposes RefreshControllerTask and
// IntegrationRefreshTask for applications that use the Endeavor task queue.
//
// # Errors
//
// Treat [ErrOAuthRequired] and [ErrRegistrationRequired] as actionable
// integration states. Tool routing errors such as [ErrToolNotSelected] and
// [ErrIntegrationNotFound] indicate that a call was not sent to the remote
// server.
package mcp
