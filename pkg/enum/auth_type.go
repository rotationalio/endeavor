package enum

//go:generate enumify -names authTypeNames

// AuthType represents the type of authentication used for an integration.
type AuthType uint8

const (
	AuthTypeUnknown AuthType = iota
)

var authTypeNames = []string{
	"unknown",
}
