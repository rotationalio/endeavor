package store_test

import "go.rtnl.ai/ulid"

var (
	fxProviderID = mustFixtureULID("00000000-0000-4000-8000-000000000011")
)

// mustFixtureULID parses a deterministic fixture ULID or panics.
func mustFixtureULID(s string) ulid.ULID {
	id, err := ulid.UUID(s)
	if err != nil {
		panic(err)
	}
	return id
}
