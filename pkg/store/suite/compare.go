package suite

import (
	"database/sql"
	"encoding/json"
	"math"

	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/stats"
)

// EqualStats compares two stats.Statistics values for equality.
func EqualStats[T stats.Number](a, b stats.Statistics[T]) bool {
	return a.N() == b.N() &&
		a.Total() == b.Total() &&
		a.Maximum() == b.Maximum() &&
		a.Minimum() == b.Minimum() &&
		AlmostEqual(a.Mean(), b.Mean()) &&
		AlmostEqual(a.Variance(), b.Variance()) &&
		AlmostEqual(a.StdDev(), b.StdDev())
}

// AlmostEqual compares two float64 values with a small epsilon tolerance.
func AlmostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-12
}

// EqualNullULID compares two nullable ULID values.
func EqualNullULID(a, b ulid.NullULID) bool {
	return a.Valid == b.Valid && a.ULID == b.ULID
}

// EqualNullString compares two nullable string values.
func EqualNullString(a, b sql.NullString) bool {
	return a.Valid == b.Valid && a.String == b.String
}

// EqualNullFloat64 compares two nullable float64 values.
func EqualNullFloat64(a, b sql.NullFloat64) bool {
	if a.Valid != b.Valid {
		return false
	}
	if !a.Valid {
		return true
	}
	return AlmostEqual(a.Float64, b.Float64)
}

// EqualJSONValue compares two JSON-marshalable values for semantic equality.
func EqualJSONValue(a, b any) bool {
	if a == nil || b == nil {
		return a == b
	}

	aBytes, err := json.Marshal(a)
	if err != nil {
		return false
	}

	bBytes, err := json.Marshal(b)
	if err != nil {
		return false
	}

	return equalJSONBytes(aBytes, bBytes)
}

func equalJSONBytes(a, b []byte) bool {
	var av, bv any
	if err := json.Unmarshal(a, &av); err != nil {
		return false
	}
	if err := json.Unmarshal(b, &bv); err != nil {
		return false
	}

	aNorm, err := json.Marshal(av)
	if err != nil {
		return false
	}

	bNorm, err := json.Marshal(bv)
	if err != nil {
		return false
	}

	return string(aNorm) == string(bNorm)
}
