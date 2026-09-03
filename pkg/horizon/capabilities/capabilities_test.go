package capabilities_test

import (
	"encoding/json"
	"iter"
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/horizon/capabilities"
)

func TestCapabilities_Parse(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		testCases := []struct {
			input    any
			expected ModelCapability
		}{
			{input: "tools", expected: Tools},
			{input: "reasoning", expected: Reasoning},
			{input: "websearch", expected: WebSearch},
			{input: []string{"tools", "reasoning"}, expected: Tools | Reasoning},
			{input: []string{"tools", "reasoning", "websearch"}, expected: Tools | Reasoning | WebSearch},
			{input: []string{"tools", "reasoning", "websearch"}, expected: Tools | Reasoning | WebSearch},
			{input: uint8(1), expected: Tools},
			{input: uint16(1), expected: Tools},
			{input: uint32(1), expected: Tools},
			{input: uint64(1), expected: Tools},
			{input: int8(1), expected: Tools},
			{input: int16(1), expected: Tools},
			{input: int32(1), expected: Tools},
			{input: int64(1), expected: Tools},
			{input: int(1), expected: Tools},
			{input: uint(1), expected: Tools},
		}

		for _, tc := range testCases {
			c, err := Parse(tc.input)
			require.NoError(t, err, "expected no error for input %T", tc.input)
			require.Equal(t, tc.expected, c, "expected %q but got %q", tc.expected.String(), c.String())
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		testCases := []struct {
			input    any
			expected string
		}{
			{input: true, expected: "cannot parse bool into ModelCapability"},
			{input: "invalid", expected: "invalid capability \"invalid\""},
			{input: []string{"tools", "invalid"}, expected: "invalid capability \"invalid\""},
		}

		for _, tc := range testCases {
			c, err := Parse(tc.input)
			require.Error(t, err, "expected error but got none for input %T", tc.input)
			require.EqualError(t, err, tc.expected, "unexpected error for input %T", tc.input)
			require.Equal(t, ModelCapability(0), c, "expected 0 but got %T", c)
		}
	})

	t.Run("Serializers", func(t *testing.T) {
		t.Run("String", func(t *testing.T) {
			for mode := range Combinations() {
				s := mode.String()
				require.NotEmpty(t, s, "expected non-empty string for capability %q", mode.String())

				cmp, err := Parse(s)
				require.NoError(t, err, "could not parse capability %q", s)
				require.Equal(t, mode, cmp, "expected %q but got %q", mode.String(), cmp.String())
			}
		})

		t.Run("Binary", func(t *testing.T) {
			for mode := range Combinations() {
				buf, err := mode.MarshalBinary()
				require.NoError(t, err, "could not marshal capability %q", mode.String())
				require.NotNil(t, buf, "expected non-nil buffer for capability %q", mode.String())

				cmp, err := Parse(buf)
				require.NoError(t, err, "could not parse capability %q", buf)
				require.Equal(t, mode, cmp, "expected %q but got %q", mode.String(), cmp.String())
			}
		})

		t.Run("Text", func(t *testing.T) {
			for mode := range Combinations() {
				buf, err := mode.MarshalText()
				require.NoError(t, err, "could not marshal capability %q", mode.String())
				require.NotNil(t, buf, "expected non-nil buffer for capability %q", mode.String())

				cmp, err := Parse(string(buf))
				require.NoError(t, err, "could not parse capability %q", string(buf))
				require.Equal(t, mode, cmp, "expected %q but got %q", mode.String(), cmp.String())
			}
		})

		t.Run("JSON", func(t *testing.T) {
			for mode := range Combinations() {
				buf, err := mode.MarshalJSON()
				require.NoError(t, err, "could not marshal capability %q", mode.String())
				require.NotNil(t, buf, "expected non-nil buffer for capability %q", mode.String())

				var v any
				require.NoError(t, json.Unmarshal(buf, &v), "could not unmarshal capability %q", buf)

				cmp, err := Parse(v)
				require.NoError(t, err, "could not parse capability %q", v)
				require.Equal(t, mode, cmp, "expected %q but got %q", mode.String(), cmp.String())
			}
		})
	})
}

func TestCapabilities_String(t *testing.T) {

	t.Run("SpotChecks", func(t *testing.T) {
		var testCases = []struct {
			name string
			mode ModelCapability
		}{
			{name: "None", mode: 0},
			{name: "Tools", mode: Tools},
			{name: "Reasoning", mode: Reasoning},
			{name: "WebSearch", mode: WebSearch},
			{name: "Tools | Reasoning", mode: Tools | Reasoning},
			{name: "Tools | Reasoning | WebSearch", mode: Tools | Reasoning | WebSearch},
		}

		for i, tc := range testCases {
			s := tc.mode.String()
			require.Equal(t, tc.name, s, "expected %q but got %q for %016b at index %d", tc.name, s, tc.mode, i)
		}
	})

	t.Run("Known", func(t *testing.T) {
		for mode := range Combinations() {
			require.NotEmpty(t, mode.String(), "expected non-empty string for %016b", mode)
		}
	})

	t.Run("Unknown", func(t *testing.T) {
		// The current biggest non-unknown capability is WebSearch, the 3rd capability, so
		// the greatest value which contains all capabilities is 2^3 - 1 = 7. which has
		// the bitmask 00000111. Any values larger than this that have their
		// last 3 bits cleared and are not zero should be unknown.
		for i := uint16(8); i < math.MaxUint16; i++ {
			n := i &^ 7
			if n == 0 {
				continue
			}

			require.Equal(t, "Unknown", ModelCapability(n).String(), "expected empty string but got %q", ModelCapability(n).String())
		}
	})
}

func TestCapabilities_Is(t *testing.T) {
	t.Run("Tools", func(t *testing.T) {
		require.True(t, Tools.IsTools())
		require.False(t, Tools.IsReasoning())
		require.False(t, Tools.IsWebSearch())
	})

	t.Run("Reasoning", func(t *testing.T) {
		require.False(t, Reasoning.IsTools())
		require.True(t, Reasoning.IsReasoning())
		require.False(t, Reasoning.IsWebSearch())
	})

	t.Run("WebSearch", func(t *testing.T) {
		require.False(t, WebSearch.IsTools())
		require.False(t, WebSearch.IsReasoning())
		require.True(t, WebSearch.IsWebSearch())
	})

	t.Run("Unknown", func(t *testing.T) {
		// The current biggest non-unknown capability is WebSearch, the 3rd capability, so
		// the greatest value which contains all capabilities is 2^3 - 1 = 7. which has
		// the bitmask 00000111. Any values larger than this that have their
		// last 3 bits cleared and are not zero should be unknown.
		for i := uint16(8); i < math.MaxUint16; i++ {
			n := i &^ 7
			if n == 0 {
				continue
			}

			mode := ModelCapability(n)
			require.False(t, mode.IsTools())
			require.False(t, mode.IsReasoning())
			require.False(t, mode.IsWebSearch())
		}
	})
}

func TestCapabilities_Scan(t *testing.T) {
	t.Run("Nil", func(t *testing.T) {
		var c ModelCapability
		require.NoError(t, c.Scan(nil), "could not scan nil into capability")
		require.Equal(t, ModelCapability(0), c, "expected 0 but got %T", c)
	})

	t.Run("Byte", func(t *testing.T) {
		for mode := range Combinations() {
			var mb ModelCapability
			val := strconv.Itoa(int(mode))
			require.NoError(t, mb.Scan([]byte(val)), "could not scan []byte(%q) into capability", val)
			require.Equal(t, mode, mb, "expected %q but got %q", mode.String(), mb.String())
		}
	})

	t.Run("Int", func(t *testing.T) {
		for mode := range Combinations() {
			var mi ModelCapability
			require.NoError(t, mi.Scan(int(mode)), "could not scan int(%d) into capability", mode)
			require.Equal(t, mode, mi, "expected %q but got %q", mode.String(), mi.String())
		}
	})

	t.Run("Uint", func(t *testing.T) {
		for mode := range Combinations() {
			var mu ModelCapability
			require.NoError(t, mu.Scan(uint(mode)), "could not scan uint(%d) into capability", mode)
			require.Equal(t, mode, mu, "expected %q but got %q", mode.String(), mu.String())
		}
	})

	t.Run("Int16", func(t *testing.T) {
		for mode := range Combinations() {
			var mi16 ModelCapability
			require.NoError(t, mi16.Scan(int16(mode)), "could not scan int16(%d) into capability", mode)
			require.Equal(t, mode, mi16, "expected %q but got %q", mode.String(), mi16.String())
		}
	})

	t.Run("Int32", func(t *testing.T) {
		for mode := range Combinations() {
			var mi32 ModelCapability
			require.NoError(t, mi32.Scan(int32(mode)), "could not scan int32(%d) into capability", mode)
			require.Equal(t, mode, mi32, "expected %q but got %q", mode.String(), mi32.String())
		}
	})

	t.Run("Int64", func(t *testing.T) {
		for mode := range Combinations() {
			var mi64 ModelCapability
			require.NoError(t, mi64.Scan(int64(mode)), "could not scan int64(%d) into capability", mode)
			require.Equal(t, mode, mi64, "expected %q but got %q", mode.String(), mi64.String())
		}
	})

	t.Run("Uint16", func(t *testing.T) {
		for mode := range Combinations() {
			var mu16 ModelCapability
			require.NoError(t, mu16.Scan(uint16(mode)), "could not scan uint16(%d) into capability", mode)
			require.Equal(t, mode, mu16, "expected %q but got %q", mode.String(), mu16.String())
		}
	})

	t.Run("Uint32", func(t *testing.T) {
		for mode := range Combinations() {
			var mu32 ModelCapability
			require.NoError(t, mu32.Scan(uint32(mode)), "could not scan uint32(%d) into capability", mode)
			require.Equal(t, mode, mu32, "expected %q but got %q", mode.String(), mu32.String())
		}
	})

	t.Run("Uint64", func(t *testing.T) {
		for mode := range Combinations() {
			var mu64 ModelCapability
			require.NoError(t, mu64.Scan(uint64(mode)), "could not scan uint64(%d) into capability", mode)
			require.Equal(t, mode, mu64, "expected %q but got %q", mode.String(), mu64.String())
		}
	})

	t.Run("BadType", func(t *testing.T) {
		var c ModelCapability
		require.Error(t, c.Scan(true), "expected error but got none for bool(true)")
	})

	t.Run("BadParse", func(t *testing.T) {
		var c ModelCapability
		require.Error(t, c.Scan([]byte("invalid")), "expected error but got none for string(invalid)")
	})

}

func TestCapability_Value(t *testing.T) {
	for capability := range Combinations() {
		val, err := capability.Value()
		require.NoError(t, err, "could not get value from capability %q", capability.String())
		require.Equal(t, int64(capability), val, "expected int64(%d) but got %T", int64(capability), val)
	}
}

func TestCapability_NullCapability(t *testing.T) {
	t.Run("Zero", func(t *testing.T) {
		n := ModelCapability(0).NullCapability()
		require.False(t, n.Valid)
		require.Equal(t, ModelCapability(0), n.Capability)
	})

	t.Run("NonZero", func(t *testing.T) {
		for mode := range Combinations() {
			n := mode.NullCapability()
			require.True(t, n.Valid)
			require.Equal(t, mode, n.Capability)
		}
	})
}

func TestNullCapability_ToCapability(t *testing.T) {
	t.Run("Invalid", func(t *testing.T) {
		c, ok := NullModelCapability{}.ToCapability()
		require.False(t, ok)
		require.Equal(t, ModelCapability(0), c)
	})

	t.Run("Valid", func(t *testing.T) {
		for mode := range Combinations() {
			c, ok := mode.NullCapability().ToCapability()
			require.True(t, ok)
			require.Equal(t, mode, c)
		}
	})
}

func TestNullCapability_Scan(t *testing.T) {
	t.Run("Nil", func(t *testing.T) {
		var c NullModelCapability
		require.NoError(t, c.Scan(nil), "could not scan nil into null capability")
		require.Equal(t, ModelCapability(0), c.Capability, "expected 0 but got %T", c.Capability)
	})

	t.Run("Valid", func(t *testing.T) {
		for mode := range Combinations() {
			var c NullModelCapability
			require.NoError(t, c.Scan(int64(mode)), "could not scan %T into null capability", mode)
			require.Equal(t, mode, c.Capability, "expected %q but got %q", mode.String(), c.Capability.String())
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		var c NullModelCapability
		require.Error(t, c.Scan(true), "expected error but got none for bool(true)")
	})

	t.Run("BadParse", func(t *testing.T) {
		var c NullModelCapability
		require.Error(t, c.Scan([]byte("invalid")), "expected error but got none for string(invalid)")
	})

	t.Run("Empty", func(t *testing.T) {
		var c NullModelCapability
		require.NoError(t, c.Scan(0), "expected error but got none for int(0)")
		require.Equal(t, ModelCapability(0), c.Capability, "expected 0 but got %T", c.Capability)
		require.False(t, c.Valid, "expected valid to be false")
	})
}

func TestNullCapability_Value(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		for mode := range Combinations() {
			c := mode.NullCapability()
			val, err := c.Value()
			require.NoError(t, err, "could not get value from null capability %q", mode.String())
			require.Equal(t, int64(mode), val, "expected int64(%d) but got %T", int64(mode), val)
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		c := NullModelCapability{Valid: false, Capability: Tools | Reasoning | WebSearch}
		val, err := c.Value()
		require.NoError(t, err, "expected error but got none for null capability")
		require.Nil(t, val, "expected nil but got %T", val)
	})

}

func TestCapability_SerializeJSON(t *testing.T) {
	for capability := range Combinations() {
		buf, err := capability.MarshalJSON()
		require.NoError(t, err, "could not marshal capability %q", capability.String())
		require.NotNil(t, buf, "expected non-nil buffer for capability %q", capability.String())

		var cmp ModelCapability
		require.NoError(t, cmp.UnmarshalJSON(buf), "could not unmarshal capability %q", capability.String())
		require.Equal(t, capability, cmp, "expected %q but got %q", capability.String(), cmp.String())
	}
}

func TestCapability_MarshalJSON(t *testing.T) {
	testCases := []struct {
		capability ModelCapability
		expected   string
	}{
		{capability: 0, expected: "[]"},
		{capability: Tools, expected: `["Tools"]`},
		{capability: Reasoning | WebSearch, expected: `["Reasoning","WebSearch"]`},
	}

	for _, tc := range testCases {
		data, err := json.Marshal(tc.capability)
		require.NoError(t, err, "could not marshal capability %q", tc.capability.String())
		require.Equal(t, []byte(tc.expected), data, "expected data serialization")
	}
}

func TestCapability_UnmarshalJSON(t *testing.T) {
	testCases := []struct {
		data     []byte
		expected ModelCapability
	}{
		{data: []byte("[]"), expected: ModelCapability(0)},
		{data: []byte(`""`), expected: ModelCapability(0)},
		{data: []byte(`["tools"]`), expected: Tools},
		{data: []byte(`["reasoning", "websearch"]`), expected: Reasoning | WebSearch},
	}

	for _, tc := range testCases {
		var c ModelCapability
		require.NoError(t, json.Unmarshal(tc.data, &c), "could not unmarshal capability %q", tc.data)
		require.Equal(t, tc.expected, c, "expected %q but got %q", tc.expected.String(), c.String())
	}
}

func TestCapability_SerializeBinary(t *testing.T) {
	for capability := range Combinations() {
		buf, err := capability.MarshalBinary()
		require.NoError(t, err, "could not marshal capability %q", capability.String())
		require.NotNil(t, buf, "expected non-nil buffer for capability %q", capability.String())

		var cmp ModelCapability
		require.NoError(t, cmp.UnmarshalBinary(buf), "could not unmarshal capability %q", capability.String())
		require.Equal(t, capability, cmp, "expected %q but got %q", capability.String(), cmp.String())
	}
}

func TestCapability_SerializeText(t *testing.T) {
	for mode := range Combinations() {
		buf, err := mode.MarshalText()
		require.NoError(t, err, "could not marshal capability %q", mode.String())
		require.NotNil(t, buf, "expected non-nil buffer for capability %q", mode.String())

		var cmp ModelCapability
		require.NoError(t, cmp.UnmarshalText(buf), "could not unmarshal capability %q", mode.String())
		require.Equal(t, mode, cmp, "expected %q but got %q", mode.String(), cmp.String())
	}
}

func TestCapability_UnmarshalParam(t *testing.T) {
	var c ModelCapability
	require.NoError(t, c.UnmarshalParam("tools"))
	require.Equal(t, Tools, c)

	require.NoError(t, c.UnmarshalParam("tools|reasoning"))
	require.Equal(t, Tools|Reasoning, c)

	require.NoError(t, c.UnmarshalParam(""))
	require.True(t, c.IsZero())

	require.Error(t, c.UnmarshalParam("not-a-capability"))
}

// Using the formula 2^n where n is the number of capabilities, we can generate all
// possible combinations just by iterating over all the uint16 values up to that number.
// Right now Tools -> WebSearch is 3 capabilities, so 2^3 = 8 combinations. As we add more
// capabilities, we will need to update this number.
func Combinations() iter.Seq[ModelCapability] {
	return func(yield func(ModelCapability) bool) {
		for i := uint16(1); i < uint16(8); i++ {
			if !yield(ModelCapability(i)) {
				return
			}
		}
	}
}
