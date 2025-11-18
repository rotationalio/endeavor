package api

import (
	"time"

	"go.rtnl.ai/ulid"
)

type MCPServer struct {
	ToolID          ulid.ULID   `json:"tool_id"`
	ServerType      string      `json:"server_type"`
	StdioParams     StdioParams `json:"stdio_params"`
	RemoteEndpoint  string      `json:"remote_endpoint"`
	ProtocolVersion string      `json:"protocol_version"`
	Capabilities    []string    `json:"capabilities"`
	ServerInfo      []string    `json:"server_info"`
	Instructions    string      `json:"instructions"`
	Created         time.Time   `json:"created"`
	Modified        time.Time   `json:"modified"`
}

type StdioParams struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

type MCPServerList struct {
	Page       *Page        `json:"page"`
	MCPServers []*MCPServer `json:"mcp_servers"`
}

type MCPServerListQuery struct {
	PageQuery
}
