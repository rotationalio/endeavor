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

// Check if two maps are equal by first checking their lengths and then comparing their
// contents.
func MapsEqual(a, b map[string]any) bool {
	if len(a) != len(b) {
		return false
	}

	for k, v := range a {
		if bv, ok := b[k]; !ok || v != bv {
			return false
		}
	}

	return true
}
