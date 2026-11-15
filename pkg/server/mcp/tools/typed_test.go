package tools

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

// Checks decoder failures and valid input through one table.
func TestDecodeInputErrors(t *testing.T) {
	decode := func(raw json.RawMessage) (string, error) {
		got, err := decodeInput[decoderTestInput](raw)
		return got.Name, err
	}

	cases := []struct {
		name, raw, wantName, wantMessage, wantCategory, wantField string
		wantError                                                 bool
		decode                                                    func(json.RawMessage) (string, error)
	}{
		{
			name:         "non-object",
			raw:          `[]`,
			decode:       decode,
			wantMessage:  "arguments must be a JSON object",
			wantCategory: CategoryInvalidValue,
		},
		{
			name:         "unknown field",
			raw:          `{"name":"ok","extra":true}`,
			decode:       decode,
			wantMessage:  `invalid tool arguments: unknown field "extra"`,
			wantCategory: CategoryUnknownField,
			wantField:    "extra",
		},
		{
			name:         "wrong type with field",
			raw:          `{"name":12}`,
			decode:       decode,
			wantMessage:  "invalid tool arguments: field name must be a string",
			wantCategory: CategoryWrongType,
			wantField:    "name",
		},
		{
			name: "wrong type without field",
			raw:  `{}`,
			decode: func(raw json.RawMessage) (string, error) {
				_, err := decodeInput[decoderTopLevelTypeError](raw)
				return "", err
			},
			wantMessage:  "invalid tool arguments",
			wantCategory: CategoryWrongType,
		},
		{
			name:         "invalid value with field",
			raw:          `{"value":"bad"}`,
			decode:       decode,
			wantMessage:  "invalid tool arguments: field value has an invalid value",
			wantCategory: CategoryInvalidValue,
			wantField:    "value",
		},
		{
			name:         "invalid value without field",
			raw:          `{"name":`,
			decode:       decode,
			wantMessage:  "invalid tool arguments",
			wantCategory: CategoryInvalidValue,
		},
		{
			name:         "trailing JSON",
			raw:          `{"name":"ok"} {}`,
			decode:       decode,
			wantMessage:  "arguments must contain one JSON object",
			wantCategory: CategoryInvalidValue,
		},
		{
			name:     "valid input",
			raw:      `{"name":"ok"}`,
			decode:   decode,
			wantName: "ok",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			name, err := tt.decode(json.RawMessage(tt.raw))
			if tt.wantName != "" {
				require.NoError(t, err)
				require.Equal(t, tt.wantName, name)
				return
			}
			require.Error(t, err)

			toolErr, ok := errors.AsType[*ToolError](err)
			require.True(t, ok)
			require.Equal(t, tt.wantMessage, toolErr.Message())
			require.Equal(t, OutcomeInvalidArgs, toolErr.Outcome())
			require.Equal(t, tt.wantCategory, toolErr.Category())
			require.Equal(t, tt.wantField, toolErr.Field())
		})
	}
}

// Checks unknown field parsing handles valid, unrelated, and malformed decoder errors.
func TestUnknownField(t *testing.T) {
	cases := []struct {
		name, message, wantField string
		wantOK                   bool
	}{
		{
			name:      "found",
			message:   `json: unknown field "extra"`,
			wantField: "extra",
			wantOK:    true,
		},
		{
			name:      "unrelated",
			message:   "invalid input",
			wantField: "",
			wantOK:    false,
		},
		{
			name:      "malformed name",
			message:   `json: unknown field "`,
			wantField: "",
			wantOK:    false,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			field, ok := unknownField(errors.New(tt.message))
			require.Equal(t, tt.wantField, field)
			require.Equal(t, tt.wantOK, ok)
		})
	}
}

// Checks expected JSON type labels across Go field types.
func TestJSONTypeName(t *testing.T) {
	cases := []struct {
		name     string
		typeOf   reflect.Type
		wantName string
	}{
		{
			name:     "pointer number",
			typeOf:   reflect.TypeFor[*int](),
			wantName: "a number",
		},
		{
			name:     "string",
			typeOf:   reflect.TypeFor[string](),
			wantName: "a string",
		},
		{
			name:     "text unmarshaler",
			typeOf:   reflect.TypeFor[ulid.ULID](),
			wantName: "a string",
		},
		{
			name:     "boolean",
			typeOf:   reflect.TypeFor[bool](),
			wantName: "a boolean",
		},
		{
			name:     "number",
			typeOf:   reflect.TypeFor[float64](),
			wantName: "a number",
		},
		{
			name:     "object",
			typeOf:   reflect.TypeFor[struct{}](),
			wantName: "an object",
		},
		{
			name:     "map",
			typeOf:   reflect.TypeFor[map[string]string](),
			wantName: "an object",
		},
		{
			name:     "slice",
			typeOf:   reflect.TypeFor[[]string](),
			wantName: "an array",
		},
		{
			name:     "array",
			typeOf:   reflect.TypeFor[[1]string](),
			wantName: "an array",
		},
		{
			name:     "other",
			typeOf:   reflect.TypeFor[chan int](),
			wantName: "a valid value",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.wantName, jsonTypeName(tt.typeOf))
		})
	}
}

type decoderTestInput struct {
	Name  string              `json:"name"`
	Value decoderInvalidValue `json:"value"`
}

// Simulates a custom JSON value parser failure.
type decoderInvalidValue string

func (*decoderInvalidValue) UnmarshalJSON([]byte) error { return errors.New("invalid value") }

// Simulates a type failure without a discoverable field path.
type decoderTopLevelTypeError struct{}

func (*decoderTopLevelTypeError) UnmarshalJSON([]byte) error {
	return &json.UnmarshalTypeError{Value: "object", Type: reflect.TypeFor[string]()}
}
