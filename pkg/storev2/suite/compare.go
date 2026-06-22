package suite

import (
	"math"
	"time"

	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/stats"
)

// EqualTime compares two time.Time values truncated to the second.
func EqualTime(a, b time.Time) bool {
	return a.UTC().Truncate(time.Second).Equal(b.UTC().Truncate(time.Second))
}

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
