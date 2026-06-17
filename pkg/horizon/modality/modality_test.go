package modality_test

import (
	"iter"
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/horizon/modality"
)

func TestIntConversion(t *testing.T) {
	// Modality depends on the standard library int types converting signed and unsigned
	// values correctly. I can't imagine this will ever change, so this test is mostly
	// just proof to future me that this code works.
	us := uint16(43271)
	si := int16(us)

	require.Equal(t, si, int16(us), "converting unsigned to signed should be lossless")
	require.Equal(t, us, uint16(si), "converting signed to unsigned should be lossless")
}

// No matter the ordering of
func TestModality_String_ordering(t *testing.T) {
}

var testCases = []struct {
	name string
	mode Modality
}{
	{name: "Text", mode: Text},
	{name: "Image", mode: Image},
	{name: "Text | Image", mode: Text | Image},
	{name: "Text | Image | Audio", mode: Text | Image | Audio},
	{name: "Audio", mode: Audio},
	{name: "Text | Audio", mode: Audio | Text},
	{name: "Text | Audio | Video", mode: Audio | Text | Video},
	{name: "Video", mode: Video},
	{name: "Document", mode: Document},
	{name: "Spatial", mode: Spatial},
	{name: "TimeSeries", mode: TimeSeries},
	{name: "Robotic", mode: Robotic},
	{name: "Genomic", mode: Genomic},
	{name: "All", mode: Text | Image | Audio | Video | Document | Spatial | TimeSeries | Robotic | Genomic},
	{name: "None", mode: 0},
}

func TestModality_String(t *testing.T) {

	t.Run("Known", func(t *testing.T) {
		for mode := range Combinations() {
			require.NotEmpty(t, mode.String(), "expected non-empty string for %016b", mode)
		}
	})

	t.Run("Unknown", func(t *testing.T) {
		// The current biggest non-unknown modality is Genomic, the 9th modality, so
		// the greatest value which contains all modalities is 2^9 - 1 = 511. which has
		// the bitmask 0000000111111111. Any values larger than this that have their
		// last 9 bits cleared and are not zero should be unknown.
		for i := uint16(512); i < math.MaxUint16; i++ {
			n := i &^ 511
			if n == 0 {
				continue
			}

			require.Empty(t, Modality(n).String(), "expected empty string but got %q", Modality(n).String())
		}
	})
}

func TestModality_Scan(t *testing.T) {
	t.Run("Nil", func(t *testing.T) {
		var m Modality
		require.NoError(t, m.Scan(nil), "could not scan nil into modality")
		require.Equal(t, 0, m, "expected 0 but got %q", m)
	})

	t.Run("Byte", func(t *testing.T) {
		for mode := range Combinations() {
			var mb Modality
			val := strconv.Itoa(int(mode))
			require.NoError(t, mb.Scan([]byte(val)), "could not scan []byte(%q) into modality", val)
			require.Equal(t, mode, mb, "expected %q but got %q", mode.String(), mb.String())
		}
	})
}

func TestModality_Value(t *testing.T) {
	for mode := range Combinations() {
		val, err := mode.Value()
		require.NoError(t, err, "could not get value from modality %q", mode.String())
		require.Equal(t, int16(mode), val, "expected int16(%d) but got %T", int16(mode), val)
	}
}

func TestNullModality_Scan(t *testing.T) {
	t.Run("Nil", func(t *testing.T) {
		var m NullModality
		require.NoError(t, m.Scan(nil), "could not scan nil into null modality")
		require.Equal(t, 0, m.Modality, "expected 0 but got %q", m.Modality)
	})
}

// Using the formula 2^n where n is the number of modalities, we can generate all
// possible combinations just by iterating over all the uint16 values up to that number.
// Right now Text -> Genomic is 9 modalities, so 2^9 = 512 combinations. As we add more
// modalities, we will need to update this number.
func Combinations() iter.Seq[Modality] {
	return func(yield func(Modality) bool) {
		for i := uint16(1); i < uint16(512); i++ {
			if !yield(Modality(i)) {
				return
			}
		}
	}
}
