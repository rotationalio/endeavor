package tasks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/horizon/prompts"
)

// Verifies complete task, message, and snapshot outputs against golden fixtures
// (in the testdata directory) at every stage, with source versions ordered from
// oldest to newest.
func TestSnapshotVersionRoundTrip(t *testing.T) {
	tests := []string{
		// Ensures V1 empty capability objects and prompt templates both convert correctly.
		"v1_empty_capability_object",
		// Ensures V1 capability sets retain enabled names in deterministic order.
		"v1_boolean_capability_set",
		// Ensures V1 capability slices do not bypass prompt conversion.
		"v1_capability_slice",
		// Ensures missing capabilities do not bypass V1 prompt conversion.
		"v1_missing_capabilities",
		// Ensures null capabilities do not bypass V1 prompt conversion.
		"v1_null_capabilities",
		// Ensures empty capability slices do not bypass V1 prompt conversion.
		"v1_empty_capability_slice",
		// Ensures unwrapped snapshots are recognized as V1 and recover their prompt text.
		"v1_unwrapped_prompts",
		// Ensures unwrapped V1 snapshots also support absent prompts.
		"v1_unwrapped_without_prompts",
		// Ensures V1 upgrades preserve explicit content, even when empty.
		"v1_preserves_explicit_content",
		// Ensures V2 snapshots preserve content without reapplying V1 conversions.
		"v2_explicit_content",
	}

	for _, name := range tests {
		t.Run(name, func(t *testing.T) {
			// Load independently specified input and golden outputs. Future schema
			// changes must update the fixtures rather than weakening assertions.
			data, err := os.ReadFile(filepath.Join("testdata", name+".json"))
			require.NoError(t, err)
			var fixture struct {
				Input    json.RawMessage `json:"input"`
				Context  prompts.Context `json:"context"`
				Task     json.RawMessage `json:"task"`
				Messages json.RawMessage `json:"messages"`
				Encoded  json.RawMessage `json:"encoded"`
			}
			require.NoError(t, json.Unmarshal(data, &fixture))

			// Decode through the public upgrade path and compare the entire task.
			decoded, err := DecodeSnapshot(fixture.Input)
			require.NoError(t, err)
			assertJSONGolden(t, fixture.Task, decoded, "decoded task")

			// Rendering must produce the complete expected model messages.
			rendered, err := decoded.Prompts.Render(fixture.Context)
			require.NoError(t, err)
			assertJSONGolden(t, fixture.Messages, rendered, "rendered messages")

			// Compare the full encoded envelope, including its output version.
			encoded, err := MarshalSnapshot(decoded)
			require.NoError(t, err)
			require.JSONEq(t, string(fixture.Encoded), string(encoded), "encoded snapshot")

			// Re-decoding the output must reproduce the same canonical task.
			roundTripped, err := DecodeSnapshot(encoded)
			require.NoError(t, err)
			assertJSONGolden(t, fixture.Task, roundTripped, "round-tripped task")
		})
	}
}

// assertJSONGolden compares complete JSON values without depending on key order.
func assertJSONGolden(t *testing.T, want json.RawMessage, got any, stage string) {
	t.Helper()
	data, err := json.Marshal(got)
	require.NoError(t, err, stage)
	require.JSONEq(t, string(want), string(data), stage)
}

// Snapshot decoding upgrades JSON shapes but preserves legacy tool IDs as strings.
func TestDecodeHorizonTaskFormats(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		capabilities []capabilities.Name
		prompt       string
	}{
		{
			name: "legacy grouped named capabilities and template prompt",
			input: `{"version":"1","snapshot":{"prompts":[{"index":0,"role":"system","template":"Legacy prompt","renderer":"go"}],` +
				`"capabilities":{"tools":["github__search","github__create"]}}}`,
			capabilities: []capabilities.Name{"github__create", "github__search"},
			prompt:       "Legacy prompt",
		},
		{
			name: "legacy boolean capability set and template prompt",
			input: `{"version":"1","snapshot":{"prompts":[{"index":0,"role":"system","template":"Legacy prompt","renderer":"go"}],` +
				`"capabilities":{"tool-b":true,"tool-disabled":false,"tool-a":true}}}`,
			capabilities: []capabilities.Name{"tool-a", "tool-b"},
			prompt:       "Legacy prompt",
		},
		{
			name: "current flat capabilities and content prompt",
			input: `{"version":"2","snapshot":{"prompts":[{"index":0,"role":"system","content":"Current prompt","renderer":"go"}],` +
				`"capabilities":["tool-a","tool-b"]}}`,
			capabilities: []capabilities.Name{"tool-a", "tool-b"},
			prompt:       "Current prompt",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decoded, err := DecodeSnapshot([]byte(test.input))
			require.NoError(t, err)
			require.Equal(t, test.capabilities, decoded.Capabilities)
			require.Len(t, decoded.Prompts, 1)
			require.Equal(t, test.prompt, decoded.Prompts[0].Content)
		})
	}
}

// ULID-valued capabilities cannot be executed as current named capabilities.
func TestDecodeSnapshotRejectsCapabilityIDs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "legacy grouped tool IDs",
			input: `{"version":"1","snapshot":{"capabilities":{"tools":["01ARZ3NDEKTSV4RRFFQ69G5FBA"]}}}`,
		},
		{
			name:  "legacy boolean capability key",
			input: `{"version":"1","snapshot":{"capabilities":{"01ARZ3NDEKTSV4RRFFQ69G5FBA":true}}}`,
		},
		{
			name:  "current flat capability ID",
			input: `{"version":"2","snapshot":{"capabilities":["01ARZ3NDEKTSV4RRFFQ69G5FBA"]}}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := DecodeSnapshot([]byte(test.input))
			require.ErrorContains(t, err, "release must be deleted and re-created")
			require.ErrorContains(t, err, "named capabilities")
		})
	}
}

// Unsupported versions and legacy formats that cannot be upgraded losslessly fail clearly.
func TestDecodeSnapshotErrors(t *testing.T) {
	_, err := DecodeSnapshot([]byte(`{"version":"future","snapshot":{}}`))
	require.ErrorContains(t, err, "unsupported task snapshot version")
	require.ErrorContains(t, err, "re-deployed or re-snapshotted")

	_, err = DecodeSnapshot([]byte(`{"version":"1","snapshot":{"capabilities":{"tool":{"name":"tool"}}}}`))
	require.Error(t, err)
	require.ErrorContains(t, err, "re-snapshotted")
}
