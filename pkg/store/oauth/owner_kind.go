package oauth

//=============================================================================
// Owner Kind
//=============================================================================

//go:generate enumify -names ownerKindNames

// OwnerKind identifies the Endeavor entity that owns an OAuth grant.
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
