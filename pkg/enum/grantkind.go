package enum

//go:generate enumify -names grantKindNames

// GrantKind discriminates how resource_id is interpreted for a [models.Grant] row.
type GrantKind uint8

const (
	// GrantKindUnknown is the zero value and must not be persisted.
	GrantKindUnknown GrantKind = iota
	// GrantKindMediaServe means resource_id is the primary key of a media row.
	GrantKindMediaServe
)

var grantKindNames = []string{
	"unknown",
	"mediaserve",
}
