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

// Return the previous ID in a slice of ULIDs, or nil if there is none.
func PreviousID(ulids []ulid.ULID, id ulid.ULID) *ulid.ULID {
	index := slices.IndexFunc(ulids, func(x ulid.ULID) bool {
		return id.Compare(x) == 0
	})
	if index > 0 && index < len(ulids) {
		return &ulids[index-1]
	}
	return nil
}

// Return the next ID in a slice of ULIDs, or nil if there is none.
func NextID(ulids []ulid.ULID, id ulid.ULID) *ulid.ULID {
	index := slices.IndexFunc(ulids, func(x ulid.ULID) bool {
		return id.Compare(x) == 0
	})
	if index >= 0 && index < len(ulids)-1 {
		return &ulids[index+1]
	}
	return nil
}

// Return a slice of unique ULIDs, removing zero IDs.
func UniqueULIDs(ulids []ulid.ULID) []ulid.ULID {
	seen := make(map[ulid.ULID]struct{}, len(ulids))
	out := make([]ulid.ULID, 0, len(ulids))
	for _, id := range ulids {
		if id.IsZero() {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
