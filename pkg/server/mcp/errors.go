package mcp

import "go.rtnl.ai/endeavor/pkg/errors"

const prefix = "mcp server: "

var (
	ErrAlreadyInitialized     = errors.New(prefix + "Init may only be called once")
	ErrInitRequired           = errors.New(prefix + "Init must be called before NewServer")
	ErrInvalidServerRoute     = errors.New(prefix + "server route must be a relative path below /mcp")
	ErrRouterAndAuthRequired  = errors.New(prefix + "router and auth dependencies are required")
	ErrRoutesAlreadyStarted   = errors.New(prefix + "routes already started on another router")
	ErrServerMetadataRequired = errors.New(prefix + "server name and version are required")
	ErrStoreRequired          = errors.New(prefix + "store is required")
)
