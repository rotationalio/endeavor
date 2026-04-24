package mcp

import "errors"

var (
	ErrGetPromptFailed       = errors.New("mcp get prompt failed")
	ErrHandlerNotImplemented = errors.New("mcp handler not implemented")
	ErrIntegrationNotFound   = errors.New("integration not found")
	ErrMCPShutdown           = errors.New("mcp gateway is already shutdown")
	ErrNoClientSession       = errors.New("mcp client has no active session")
	ErrOAuthConnectBusy      = errors.New("an oauth sign-in flow is already in progress for this integration")
	ErrReadResourceFailed    = errors.New("mcp read resource failed")
	ErrServerHasNoPrompts    = errors.New("server has no prompts")
	ErrServerHasNoResources  = errors.New("server has no resources")
	ErrServerHasNoTools      = errors.New("server has no tools")
	ErrServerNotCapable      = errors.New("mcp server does not have this capability")
	ErrToolCallFailed        = errors.New("mcp tool call failed")
)
