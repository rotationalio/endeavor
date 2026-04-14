package enum

//go:generate enumify -names mcpServerTypeNames
type MCPServerType uint8

const (
	MCPServerTypeUnknown MCPServerType = iota
	MCPServerTypeStdio
	MCPServerTypeRemote
)

var mcpServerTypeNames = []string{
	"unknown",
	"stdio",
	"remote",
}
