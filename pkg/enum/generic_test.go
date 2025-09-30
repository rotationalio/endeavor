package enum_test

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/require"
)

var (
	defaultInvalid = []any{"foo", "123", "INVALID", 257, -1, 3.14, struct{}{}, true, false}
)

const (
	dbVarcharLimit = 16
)

type TestCase struct {
	Name     string     // name of the enum
	Values   []TestEnum // the ordered enum values
	Strings  []string   // the expected string representations (same order as Values)
	Invalid  []any      // invalid data that should error when parsed (overrides defaultInvalid list)
	Unknowns string     // the expected string representation of the unknown or zero value
	ICase    bool       // whether the enum is case insensitive (adds multi-case test cases to parse)
	ISpace   bool       // whether the enum is space insensitive (adds space reprs to parwse)

	Parse func(any) (TestEnum, error) // function to parse a value into the enum
	New   func(uint8) Serializable    // function to create a new instance of the enum for marshaling

}

type TestEnum interface {
	fmt.Stringer
	Uint8() uint8
}

type Serializable interface {
	TestEnum
	json.Marshaler
	json.Unmarshaler
}

func (tc *TestCase) TestString(t *testing.T) {
	for i, enum := range tc.Values {
		require.Equal(t, tc.Strings[i], enum.String(), "expected %s to have string representation %q, got %q", tc.Name, tc.Strings[i], enum.String())
	}

	// Test Zero Values
	zero := tc.New(0)
	require.Equal(t, tc.Unknowns, zero.String(), "expected %s to have string representation %q for zero value", tc.Name, tc.Unknowns)

	empty, err := tc.Parse("")
	require.NoError(t, err, "failed to parse empty string for %s", tc.Name)
	require.Equal(t, tc.Unknowns, empty.String(), "expected %s to have string representation %q for empty string", tc.Name, tc.Unknowns)
}

func (tc *TestCase) TestStringBounds(t *testing.T) {
	max := uint8(0)
	min := uint8(255)

	for i := range tc.Values {
		if uint8(i) > max {
			max = uint8(i)
		}
		if uint8(i) < min {
			min = uint8(i)
		}
	}

	above := tc.New(max + 1)
	require.Equal(t, tc.Unknowns, above.String(), "expected %s to have string representation %q for unknown value", tc.Name, tc.Unknowns)

	// Test zero value
	if min > 0 {
		zero := tc.New(0)
		require.Equal(t, tc.Unknowns, zero.String(), "expected %s to have string representation %q for zero value", tc.Name, tc.Unknowns)
	}
}

func (tc *TestCase) TestParse(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		makeTestCases := func(i int, enum TestEnum) []any {
			tests := make([]any, 0, 8)
			tests = append(tests, tc.Strings[i])
			tests = append(tests, enum.Uint8())
			tests = append(tests, float64(enum.Uint8()))
			tests = append(tests, enum)

			if tc.ICase {
				tests = append(tests, strings.ToUpper(tc.Strings[i]), strings.ToLower(tc.Strings[i]))
				tests = append(tests, mixedCase(tc.Strings[i]))
			}

			if tc.ISpace {
				tests = append(tests, addSpaces(tc.Strings[i]))
			}

			return tests
		}

		for i, enum := range tc.Values {
			tests := makeTestCases(i, enum)
			for _, input := range tests {
				actual, err := tc.Parse(input)
				require.NoError(t, err, "failed to parse valid %s value %#v", tc.Name, input)
				require.Equal(t, enum, actual, "expected parsing valid %s value %#v", tc.Name, input)
			}
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		var testCases []any
		if len(tc.Invalid) > 0 {
			testCases = tc.Invalid
		} else {
			testCases = defaultInvalid
		}

		for _, str := range testCases {
			actual, err := tc.Parse(str)
			require.Error(t, err, "expected parsing invalid %s value %q to error", tc.Name, str)
			require.Equal(t, uint8(0), actual.Uint8(), "expected parsing invalid %s value %q to return zero value, got %d", tc.Name, str, actual.Uint8())
		}
	})
}

func (tc *TestCase) TestJSON(t *testing.T) {
	t.Run("Serialization", func(t *testing.T) {
		for _, enum := range tc.Values {
			orig := tc.New(enum.Uint8())
			data, err := json.Marshal(orig)
			require.NoError(t, err, "failed to marshal %s value %q", tc.Name, orig.String())

			cmp := tc.New(0)
			err = json.Unmarshal(data, cmp)
			require.NoError(t, err, "failed to unmarshal %s value %q", tc.Name, orig.String())
			require.Equal(t, orig, cmp, "unmarshaled %s does not match original", tc.Name)
		}
	})

	t.Run("Errors", func(t *testing.T) {
		var invalid []any
		if len(tc.Invalid) > 0 {
			invalid = tc.Invalid
		} else {
			invalid = defaultInvalid
		}

		inputs := make([][]byte, 0, len(invalid)+2)
		inputs = append(inputs, []byte(`"unquoted`), []byte(`{"missing":}`)) // add bad JSON inputs

		// Add parse errors
		for _, v := range invalid {
			if data, err := json.Marshal(v); err == nil {
				inputs = append(inputs, data)
			}
		}

		for _, data := range inputs {
			cmp := tc.New(0)
			err := json.Unmarshal(data, cmp)
			require.Error(t, err, "expected unmarshaling invalid %s JSON value %q to error", tc.Name, string(data))
			require.Equal(t, uint8(0), cmp.Uint8(), "expected unmarshaling invalid %s JSON value %q to return zero value, got %d", tc.Name, string(data), cmp.Uint8())
		}
	})
}

func (tc *TestCase) TestDatabase(t *testing.T) {
	// TODO: implement scan and value tests
	t.Run("VARCHAR", func(t *testing.T) {
		// Ensure that all string representations are less than or equal to the db VARCHAR limit
		for _, enum := range tc.Values {
			require.LessOrEqual(t, len(enum.String()), dbVarcharLimit, "expected %s value %q to be less than or equal to %d characters", tc.Name, enum.String(), dbVarcharLimit)
		}
	})
}

func mixedCase(s string) string {
	b := make([]rune, len(s))
	for i, r := range s {
		// Flip a coin and make the character upper or lower case
		if rand.Intn(2) == 0 {
			r = unicode.ToLower(r)
		} else {
			r = unicode.ToUpper(r)
		}
		b[i] = r
	}
	return string(b)
}

func addSpaces(s string) string {
	fn := strings.Repeat(" ", rand.Intn(8))
	bn := strings.Repeat(" ", rand.Intn(4))
	return fn + s + bn
}
