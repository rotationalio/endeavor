package types

//go:generate enumify -names ownerKindNames

type OwnerKind uint8

const (
	OwnerKindUnknown OwnerKind = iota
	OwnerKindIntegration
)

var ownerKindNames = []string{
	"unknown",
	"integration",
}
