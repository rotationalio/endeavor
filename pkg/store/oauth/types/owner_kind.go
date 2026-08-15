package types

//go:generate enumify -names ownerKindNames

type OwnerKind uint8

const (
	OwnerKindUnknown OwnerKind = iota
	OwnerKindIntegration
	OwnerKindUser
)

var ownerKindNames = []string{
	"unknown",
	"integration",
	"user",
}
