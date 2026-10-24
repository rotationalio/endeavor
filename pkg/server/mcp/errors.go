package mcp

import (
	"go.rtnl.ai/endeavor/pkg/errors"
)

const prefix = "mcp server: "

var (
	ErrEmptyConfigPatch       = errors.New(prefix + "config patch must include at least one field")
	ErrInitRequired           = errors.New(prefix + "Init must be called before NewServer")
	ErrInvalidServerRoute     = errors.New(prefix + "server route must be a relative path below /mcp")
	ErrRouterAndAuthRequired  = errors.New(prefix + "router and auth handler are required")
	ErrRoutesAlreadyStarted   = errors.New(prefix + "routes already started on another router")
	ErrServerMetadataRequired = errors.New(prefix + "server name and version are required")
	ErrServerNotInitialized   = errors.New(prefix + "not initialized")
	ErrStoreRequired          = errors.New(prefix + "store is required")
)
