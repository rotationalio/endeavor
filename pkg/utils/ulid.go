package utils

import (
	"slices"

	"go.rtnl.ai/ulid"
)

// Remove a ULID from a slice of ULIDs.
func RemoveULID(ulids []ulid.ULID, id ulid.ULID) []ulid.ULID {
	return slices.DeleteFunc(ulids, func(x ulid.ULID) bool {
		return id.Compare(x) == 0
	})
}
