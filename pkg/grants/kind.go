package grants

// String, JSON, SQL, and binary helpers for [Kind] live in kind_gen.go (run
// `go generate ./pkg/grants` after editing constants or kindNames).
//
//go:generate enumify -names kindNames

// Kind discriminates how resource_id is interpreted for a grant row.
type Kind uint8

const (
	// KindUnknown is the zero value and must not be persisted.
	KindUnknown Kind = iota
	// KindMediaServe means resource_id is the primary key of a media row.
	KindMediaServe
)

// kindNames maps each Kind to its stable string form for logs and APIs.
var kindNames = [][]string{
	{
		"unknown",
		"mediaserve",
	},
}
