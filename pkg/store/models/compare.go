package models

// Cross-model comparison helpers for shared external types that appear in
// multiple model structs and lack Compare/Equal methods of their own.
// These are package-level functions rather than methods because the types
// are defined in external packages.

import (
	"bytes"
	"database/sql"
	"math"
	"slices"
	"strings"

	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/stats"
)

//=============================================================================
// Comparisons
//=============================================================================

// CompareNullULID returns -1, 0, or 1 for two NullULID values using total order:
// invalid (NULL) < valid, then ULID.Compare within valid values.
//
// TODO: remove when go.rtnl.ai/ulid adds NullULID.Compare.
func CompareNullULID(a, b ulid.NullULID) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return a.ULID.Compare(b.ULID)
}

// CompareNullTime returns -1, 0, or 1 for two NullTime values: invalid <
// valid, then chronological order within valid values.
func CompareNullTime(a, b sql.NullTime) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	if a.Time.Before(b.Time) {
		return -1
	}
	if a.Time.After(b.Time) {
		return 1
	}
	return 0
}

// CompareNullString returns -1, 0, or 1 for two NullString values: invalid <
// valid, then lexicographic within valid values.
func CompareNullString(a, b sql.NullString) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return strings.Compare(a.String, b.String)
}

// CompareNullInt16 returns -1, 0, or 1 for two NullInt16 values.
func CompareNullInt16(a, b sql.NullInt16) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return CompareInt64(int64(a.Int16), int64(b.Int16))
}

// CompareNullInt32 returns -1, 0, or 1 for two NullInt32 values.
func CompareNullInt32(a, b sql.NullInt32) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return CompareInt64(int64(a.Int32), int64(b.Int32))
}

// CompareNullInt64 returns -1, 0, or 1 for two NullInt64 values.
func CompareNullInt64(a, b sql.NullInt64) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return CompareInt64(a.Int64, b.Int64)
}

// CompareNullFloat64 returns -1, 0, or 1 for two NullFloat64 values.
func CompareNullFloat64(a, b sql.NullFloat64) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return CompareFloat64(a.Float64, b.Float64)
}

// CompareNullBool returns -1, 0, or 1 for two NullBool values.
func CompareNullBool(a, b sql.NullBool) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return CompareBool(a.Bool, b.Bool)
}

// CompareNullModality returns -1, 0, or 1 for two NullModality values.
func CompareNullModality(a, b modality.NullModality) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return CompareInt64(int64(a.Modality), int64(b.Modality))
}

// CompareNullCapability returns -1, 0, or 1 for two NullCapability values.
func CompareNullCapability(a, b capabilities.NullModelCapability) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return CompareInt64(int64(a.Capability), int64(b.Capability))
}

// CompareNullJSONB returns -1, 0, or 1 for nullable canonical JSONB values.
func CompareNullJSONB(a, b fields.NullJSONB) int {
	if a.JSONB.IsNull() {
		a.Valid = false
	}
	if b.JSONB.IsNull() {
		b.Valid = false
	}
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return CompareJSONB(a.JSONB, b.JSONB)
}

// CompareNullStringArray returns -1, 0, or 1 for nullable string arrays.
func CompareNullStringArray(a, b fields.NullStringArray) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid {
		return 0
	}
	return slices.Compare(a.StringArray, b.StringArray)
}

// CompareBool returns -1, 0, or 1 for two bool values where false < true.
func CompareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	default:
		return -1
	}
}

// CompareJSONB returns -1, 0, or 1 for canonical JSONB values. SQL NULL and
// JSON null sort together before non-null JSON values.
func CompareJSONB(a, b fields.JSONB) int {
	aNull := a.IsNull()
	bNull := b.IsNull()
	if aNull != bNull {
		if aNull {
			return -1
		}
		return 1
	}
	if aNull {
		return 0
	}
	return bytes.Compare(a.Normalize(), b.Normalize())
}

// CompareStats returns -1, 0, or 1 for two Statistics values by comparing each
// exported aggregate in order: N, Total, Maximum, Minimum, Mean, Variance, StdDev.
//
// TODO: remove when go.rtnl.ai/x/stats adds Statistics.Compare.
func CompareStats[T stats.Number](a, b stats.Statistics[T]) int {
	if c := CompareInt64(a.N(), b.N()); c != 0 {
		return c
	}
	if c := CompareFloat64(float64(a.Total()), float64(b.Total())); c != 0 {
		return c
	}
	if c := CompareFloat64(float64(a.Maximum()), float64(b.Maximum())); c != 0 {
		return c
	}
	if c := CompareFloat64(float64(a.Minimum()), float64(b.Minimum())); c != 0 {
		return c
	}
	if c := CompareFloat64(a.Mean(), b.Mean()); c != 0 {
		return c
	}
	if c := CompareFloat64(a.Variance(), b.Variance()); c != 0 {
		return c
	}
	return CompareFloat64(a.StdDev(), b.StdDev())
}

func CompareInt64(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func CompareUint64(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func CompareFloat64(a, b float64) int {
	aNaN := math.IsNaN(a)
	bNaN := math.IsNaN(b)
	if aNaN != bNaN {
		if aNaN {
			return -1
		}
		return 1
	}
	if aNaN {
		return 0
	}

	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// Compares a list of Media attachements by first determining if the lengths of the
// lists are different, then comparing the IDs of all of the attachments.
//
// NOTE: this method assumes the lists are already sorted by ID e.g. queried from the
// database with the ORDER BY m.id clause.
func CompareAttachments(a, b []*Media) int {
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}

	for i, am := range a {
		bm := b[i]
		if cmp := am.ID.Compare(bm.ID); cmp != 0 {
			return cmp
		}
	}

	// The two slices are the same length and the IDs are the same, so the attachments are the same.
	return 0
}

//=============================================================================
// Predicates
//=============================================================================

// EqualStats returns true when two Statistics values are observably equal by
// comparing each exported aggregate with a small floating-point tolerance.
func EqualStats[T stats.Number](a, b stats.Statistics[T]) bool {
	return a.N() == b.N() &&
		AlmostEqual(float64(a.Total()), float64(b.Total())) &&
		AlmostEqual(float64(a.Maximum()), float64(b.Maximum())) &&
		AlmostEqual(float64(a.Minimum()), float64(b.Minimum())) &&
		AlmostEqual(a.Mean(), b.Mean()) &&
		AlmostEqual(a.Variance(), b.Variance()) &&
		AlmostEqual(a.StdDev(), b.StdDev())
}

func AlmostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-12
}

//=============================================================================
// Sorting Helpers
//=============================================================================

// Sorts a slice in place using the [suite.Comparer] interface.
func Sort[T suite.Comparer[T]](items []T) {
	slices.SortFunc(items, func(a, b T) int {
		return a.Compare(b)
	})
}

// Sorts a copy of a slice of items using the [suite.Comparer] interface and
// returns the new slice.
func SortNew[T suite.Comparer[T]](items []T) []T {
	out := make([]T, len(items))
	copy(out, items)
	Sort(out)
	return out
}
