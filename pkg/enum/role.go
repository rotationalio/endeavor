package enum

//go:generate enumify -names roleTypeNames

// Supported message roles in a conversation.
type RoleType uint8

const (
	RoleTypeUnknown RoleType = iota
	RoleTypeSystem
	RoleTypeUser
	RoleTypeAssistant
	RoleTypeTool
	RoleTypeDeveloper
)

var roleTypeNames = []string{
	"unknown",
	"system",
	"user",
	"assistant",
	"tool",
	"developer",
}
