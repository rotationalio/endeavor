package compass

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClient_CompassPrepareJSONBody(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			"leading noise and fence",
			"Here is JSON:\n```json\n" + `{"z":3}` + "\n```",
			`{"z":3}`,
		},
		{
			"trailing noise and fence",
			"```json\n" + `{"z":3}` + "\n```\n trailing noise",
			`{"z":3}`,
		},
		{
			"nested objects",
			"```json\n" + `{"outer":{"inner":1}}` + "\n```",
			`{"outer":{"inner":1}}`,
		},
		{
			"no brace",
			"not json",
			"not json",
		},
		{
			"string literal",
			"```json\n" + `{"a":"brace } here"}` + "\n```",
			`{"a":"brace } here"}`,
		},
		{
			"string literal with nested object",
			"```json\n" + `{"a":"brace } here", "b":{"c":1}}` + "\n```",
			`{"a":"brace } here", "b":{"c":1}}`,
		},
		{
			"plain fence without json label",
			"```\n" + `{"a":1}` + "\n```",
			`{"a":1}`,
		},
		{
			"json fence same line as object",
			"```json" + `{"a":1}` + "```",
			`{"a":1}`,
		},
		{
			"two trailing fences",
			"```json\n" + `{"a":1}` + "\n```\n```",
			`{"a":1}`,
		},
		{
			"crlf inside fences",
			"```json\r\n" + `{"a":1}` + "\r\n```",
			`{"a":1}`,
		},
		{
			"empty object",
			"```json\n" + `{}` + "\n```",
			`{}`,
		},
		{
			"escaped quote inside string",
			"```json\n" + `{"a":"say \"hi\""}` + "\n```",
			`{"a":"say \"hi\""}`,
		},
		{
			"truncated object documents suffix to end of buffer",
			"```json\n" + `{"a":1` + "\n```",
			`{"a":1`,
		},
		{
			"root json array unchanged",
			`[1,2]`,
			`[1,2]`,
		},
		{
			"stray closing brace in preamble before json object",
			"Analysis } final: " + `{"z":3}`,
			`{"z":3}`,
		},
		{
			"balanced template token before json object",
			"The {domain} analysis: " + `{"z":3}`,
			`{"z":3}`,
		},
	}
	for i, tc := range tests {
		result := compassPrepareJSONBody([]byte(tc.input))
		require.Equal(t, tc.expected, string(result), "unexpected result for test case %d", i)
	}
}
