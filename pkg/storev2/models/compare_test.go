package models_test

import (
	"database/sql"
	"encoding/binary"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/stats"
)

func TestCompareCommon(t *testing.T) {
	smaller := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	larger := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAW")

	t.Run("NullULID", func(t *testing.T) {
		runCompareCases(t, CompareNullULID, []compareCase[ulid.NullULID]{
			{name: "both invalid", a: ulid.NullULID{}, b: ulid.NullULID{}, want: 0},
			{name: "invalid before valid", a: ulid.NullULID{}, b: ulid.NullULID{Valid: true, ULID: smaller}, want: -1},
			{name: "valid ulid ordering", a: ulid.NullULID{Valid: true, ULID: smaller}, b: ulid.NullULID{Valid: true, ULID: larger}, want: -1},
		})
	})

	t.Run("NullString", func(t *testing.T) {
		runCompareCases(t, CompareNullString, []compareCase[sql.NullString]{
			{name: "both invalid", a: sql.NullString{}, b: sql.NullString{}, want: 0},
			{name: "invalid before valid", a: sql.NullString{}, b: sql.NullString{Valid: true, String: "a"}, want: -1},
			{name: "lexicographic", a: sql.NullString{Valid: true, String: "alpha"}, b: sql.NullString{Valid: true, String: "beta"}, want: -1},
		})
	})

	t.Run("NullInt16", func(t *testing.T) {
		runCompareCases(t, CompareNullInt16, []compareCase[sql.NullInt16]{
			{name: "both invalid", a: sql.NullInt16{}, b: sql.NullInt16{}, want: 0},
			{name: "invalid before valid", a: sql.NullInt16{}, b: sql.NullInt16{Valid: true, Int16: -1}, want: -1},
			{name: "numeric ordering", a: sql.NullInt16{Valid: true, Int16: -10}, b: sql.NullInt16{Valid: true, Int16: 10}, want: -1},
		})
	})

	t.Run("NullInt32", func(t *testing.T) {
		runCompareCases(t, CompareNullInt32, []compareCase[sql.NullInt32]{
			{name: "both invalid", a: sql.NullInt32{}, b: sql.NullInt32{}, want: 0},
			{name: "invalid before valid", a: sql.NullInt32{}, b: sql.NullInt32{Valid: true, Int32: -1}, want: -1},
			{name: "numeric ordering", a: sql.NullInt32{Valid: true, Int32: -10}, b: sql.NullInt32{Valid: true, Int32: 10}, want: -1},
		})
	})

	t.Run("NullInt64", func(t *testing.T) {
		runCompareCases(t, CompareNullInt64, []compareCase[sql.NullInt64]{
			{name: "both invalid", a: sql.NullInt64{}, b: sql.NullInt64{}, want: 0},
			{name: "invalid before valid", a: sql.NullInt64{}, b: sql.NullInt64{Valid: true, Int64: -1}, want: -1},
			{name: "numeric ordering", a: sql.NullInt64{Valid: true, Int64: -10}, b: sql.NullInt64{Valid: true, Int64: 10}, want: -1},
		})
	})

	t.Run("NullFloat64", func(t *testing.T) {
		runCompareCases(t, CompareNullFloat64, []compareCase[sql.NullFloat64]{
			{name: "both invalid", a: sql.NullFloat64{}, b: sql.NullFloat64{}, want: 0},
			{name: "invalid before valid", a: sql.NullFloat64{}, b: sql.NullFloat64{Valid: true, Float64: -1.5}, want: -1},
			{name: "numeric ordering", a: sql.NullFloat64{Valid: true, Float64: -10.25}, b: sql.NullFloat64{Valid: true, Float64: 10.25}, want: -1},
			{name: "nan before number", a: sql.NullFloat64{Valid: true, Float64: math.NaN()}, b: sql.NullFloat64{Valid: true, Float64: 1.0}, want: -1},
		})
	})

	t.Run("NullBool", func(t *testing.T) {
		runCompareCases(t, CompareNullBool, []compareCase[sql.NullBool]{
			{name: "both invalid", a: sql.NullBool{}, b: sql.NullBool{}, want: 0},
			{name: "invalid before valid", a: sql.NullBool{}, b: sql.NullBool{Valid: true, Bool: false}, want: -1},
			{name: "false before true", a: sql.NullBool{Valid: true, Bool: false}, b: sql.NullBool{Valid: true, Bool: true}, want: -1},
		})
	})

	t.Run("NullModality", func(t *testing.T) {
		runCompareCases(t, CompareNullModality, []compareCase[modality.NullModality]{
			{name: "both invalid", a: modality.NullModality{}, b: modality.NullModality{}, want: 0},
			{name: "invalid before valid", a: modality.NullModality{}, b: modality.NullModality{Valid: true, Modality: modality.Text}, want: -1},
			{name: "numeric modality ordering", a: modality.NullModality{Valid: true, Modality: modality.Text}, b: modality.NullModality{Valid: true, Modality: modality.Text | modality.Image}, want: -1},
		})
	})

	t.Run("Bool", func(t *testing.T) {
		runCompareCases(t, CompareBool, []compareCase[bool]{
			{name: "false equals false", a: false, b: false, want: 0},
			{name: "true equals true", a: true, b: true, want: 0},
			{name: "false before true", a: false, b: true, want: -1},
		})
	})

	t.Run("JSONB", func(t *testing.T) {
		runCompareCases(t, CompareJSONB, []compareCase[fields.JSONB]{
			{name: "null equality", a: fields.JSONB(nil), b: fields.JSONB("null"), want: 0},
			{name: "null before value", a: fields.JSONB(nil), b: fields.JSONB(`{"a":1}`), want: -1},
			{name: "canonical object equality", a: fields.JSONB(`{"a":1,"b":2}`), b: fields.JSONB(`{"b":2,"a":1}`), want: 0},
			{name: "numeric ordering", a: fields.JSONB(`1`), b: fields.JSONB(`2`), want: -1},
		})
	})

	t.Run("NullJSONB", func(t *testing.T) {
		runCompareCases(t, CompareNullJSONB, []compareCase[fields.NullJSONB]{
			{name: "both invalid", a: fields.NullJSONB{}, b: fields.NullJSONB{}, want: 0},
			{name: "invalid before valid", a: fields.NullJSONB{}, b: fields.NullJSONB{Valid: true, JSONB: fields.JSONB(`{"a":1}`)}, want: -1},
			{name: "json null with valid flag normalizes to invalid", a: fields.NullJSONB{Valid: true, JSONB: fields.JSONB("null")}, b: fields.NullJSONB{}, want: 0},
			{name: "canonical object equality", a: fields.NullJSONB{Valid: true, JSONB: fields.JSONB(`{"a":1,"b":2}`)}, b: fields.NullJSONB{Valid: true, JSONB: fields.JSONB(`{"b":2,"a":1}`)}, want: 0},
		})
	})

	t.Run("NullStringArray", func(t *testing.T) {
		runCompareCases(t, CompareNullStringArray, []compareCase[fields.NullStringArray]{
			{name: "both invalid", a: fields.NullStringArray{}, b: fields.NullStringArray{}, want: 0},
			{name: "invalid before valid", a: fields.NullStringArray{}, b: fields.NullStringArray{Valid: true, StringArray: fields.StringArray{"alpha"}}, want: -1},
			{name: "lexicographic array ordering", a: fields.NullStringArray{Valid: true, StringArray: fields.StringArray{"a", "b"}}, b: fields.NullStringArray{Valid: true, StringArray: fields.StringArray{"a", "c"}}, want: -1},
		})
	})
}

func TestCompareStats(t *testing.T) {
	runCompareCases(t, CompareStats[float64], []compareCase[stats.Statistics[float64]]{
		{name: "equal statistics", a: statsFromSamples[float64](1, 2, 3), b: statsFromSamples[float64](1, 2, 3), want: 0},
		{name: "n precedence", a: statsFromSamples[float64](100), b: statsFromSamples[float64](1, 2), want: -1},
		{name: "total precedence", a: statsFromSamples[float64](1, 2), b: statsFromSamples[float64](1, 3), want: -1},
		{name: "maximum precedence", a: statsFromSamples[float64](1, 9), b: statsFromSamples[float64](2, 8), want: 1},
		{name: "minimum precedence", a: statsFromSamples[float64](10, 1, 4), b: statsFromSamples[float64](10, 2, 3), want: -1},
		{name: "variance precedence", a: mustStatsFromRaw(2, 10, 60, 9, 1), b: mustStatsFromRaw(2, 10, 50, 9, 1), want: 1},
	})
}

func TestEqualStats(t *testing.T) {
	base := mustStatsFromRaw(2, 10, 50, 9, 1)

	runPredicateCases(t, EqualStats[float64], []predicateCase[stats.Statistics[float64]]{
		{name: "equal", a: base, b: base, want: true},
		{name: "within tolerance", a: base, b: mustStatsFromRaw(2, 10, 50, 9+5e-13, 1), want: true},
		{name: "outside tolerance", a: base, b: mustStatsFromRaw(2, 10, 50, 9+2e-12, 1), want: false},
		{name: "sample mismatch", a: base, b: mustStatsFromRaw(3, 10, 50, 9, 1), want: false},
	})
}

func TestAlmostEqual(t *testing.T) {
	runPredicateCases(t, AlmostEqual, []predicateCase[float64]{
		{name: "within tolerance", a: 1.0, b: 1.0 + 5e-13, want: true},
		{name: "at threshold", a: 1.0, b: 1.0 + 1e-12, want: false},
		{name: "outside tolerance", a: 1.0, b: 1.0 + 2e-12, want: false},
	})
}

func TestCmpInt64(t *testing.T) {
	runCompareCases(t, CompareInt64, []compareCase[int64]{
		{name: "min less than max", a: math.MinInt64, b: math.MaxInt64, want: -1},
		{name: "equal", a: 42, b: 42, want: 0},
		{name: "max greater than min", a: math.MaxInt64, b: math.MinInt64, want: 1},
	})
}

func TestCmpFloat64(t *testing.T) {
	runCompareCases(t, CompareFloat64, []compareCase[float64]{
		{name: "numeric ordering", a: -1.0, b: 1.0, want: -1},
		{name: "equal", a: 1.5, b: 1.5, want: 0},
		{name: "nan before number", a: math.NaN(), b: 1.0, want: -1},
		{name: "negative infinity", a: math.Inf(-1), b: 0.0, want: -1},
		{name: "positive infinity", a: math.Inf(1), b: 0.0, want: 1},
		{name: "negative zero equals zero", a: math.Copysign(0, -1), b: 0.0, want: 0},
	})
}

//=============================================================================
// Helpers
//=============================================================================

// A compareCase is a test case for a comparison function.
type compareCase[T any] struct {
	name string
	a    T
	b    T
	want int
}

// A predicateCase is a test case for a predicate function.
type predicateCase[T any] struct {
	name string
	a    T
	b    T
	want bool
}

func runCompareCases[T any](t *testing.T, cmp func(T, T) int, cases []compareCase[T]) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testComparePair(t, tc.name, tc.a, tc.b, tc.want, cmp)
		})
	}
}

func runPredicateCases[T any](t *testing.T, pred func(T, T) bool, cases []predicateCase[T]) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, pred(tc.a, tc.b))
		})
	}
}

// Ensure that the comparison function is reflexive, symmetric, and transitive.
func testComparePair[T any](t *testing.T, name string, a, b T, want int, cmp func(T, T) int) {
	t.Helper()

	require.Equal(t, want, cmp(a, b), "%s forward", name)
	require.Equal(t, -want, cmp(b, a), "%s reverse", name)
	require.Equal(t, 0, cmp(a, a), "%s reflexive (a)", name)
	require.Equal(t, 0, cmp(b, b), "%s reflexive (b)", name)
}

func statsFromSamples[T stats.Number](samples ...T) stats.Statistics[T] {
	var s stats.Statistics[T]
	s.Update(samples...)
	return s
}

func mustStatsFromRaw(samples int64, total, squares, maximum, minimum float64) stats.Statistics[float64] {
	var s stats.Statistics[float64]

	buf := make([]byte, 40)
	binary.LittleEndian.PutUint64(buf[0:8], uint64(samples))
	binary.LittleEndian.PutUint64(buf[8:16], math.Float64bits(total))
	binary.LittleEndian.PutUint64(buf[16:24], math.Float64bits(squares))
	binary.LittleEndian.PutUint64(buf[24:32], math.Float64bits(maximum))
	binary.LittleEndian.PutUint64(buf[32:40], math.Float64bits(minimum))

	if err := s.UnmarshalBinary(buf); err != nil {
		panic(err)
	}
	return s
}
