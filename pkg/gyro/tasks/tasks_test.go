package tasks

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/horizon/capabilities"
)

// Snapshot fixtures for every supported version upgrade and round-trip through
// the current versioned representation.
func TestSnapshotVersionRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		snapshot string
		wantSlug string
		wantCaps []capabilities.Name
	}{
		{
			name:     "v1 empty capability object",
			snapshot: `{"version":"1","snapshot":{"version":"1.0.0","slug":"legacy-empty","capabilities":{}}}`,
			wantSlug: "legacy-empty",
			wantCaps: []capabilities.Name{},
		},
		{
			name:     "v1 boolean capability set",
			snapshot: `{"version":"1","snapshot":{"version":"1.0.0","slug":"legacy-set","capabilities":{"tool-b":true,"tool-a":true,"disabled":false}}}`,
			wantSlug: "legacy-set",
			wantCaps: []capabilities.Name{"tool-a", "tool-b"},
		},
		{
			name:     "v1 capability slice",
			snapshot: `{"version":"1","snapshot":{"version":"1.0.0","slug":"legacy-slice","capabilities":["tool-a"]}}`,
			wantSlug: "legacy-slice",
			wantCaps: []capabilities.Name{"tool-a"},
		},
		{
			name:     "v2 current snapshot",
			snapshot: `{"version":"2","snapshot":{"version":"1.0.0","slug":"current","capabilities":["tool-a"]}}`,
			wantSlug: "current",
			wantCaps: []capabilities.Name{"tool-a"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			decoded, err := DecodeSnapshot([]byte(tc.snapshot))
			require.NoError(t, err)
			require.Equal(t, tc.wantSlug, decoded.Slug)
			require.Equal(t, tc.wantCaps, decoded.Capabilities)

			encoded, err := MarshalSnapshot(decoded)
			require.NoError(t, err)

			var envelope VersionedTaskSnapshot
			require.NoError(t, json.Unmarshal(encoded, &envelope))
			require.Equal(t, SnapshotVersionV2, envelope.Version)

			roundTripped, err := DecodeSnapshot(encoded)
			require.NoError(t, err)
			require.Equal(t, tc.wantSlug, roundTripped.Slug)
			require.ElementsMatch(t, tc.wantCaps, roundTripped.Capabilities)
		})
	}
}

// Unwrapped snapshots are treated as version 1, including Horizon's own version field.
func TestDecodeUnwrappedLegacySnapshot(t *testing.T) {
	got, err := DecodeSnapshot([]byte(`{"version":"1.0.0","slug":"unwrapped","capabilities":{}}`))
	require.NoError(t, err)
	require.Equal(t, "unwrapped", got.Slug)
	require.Empty(t, got.Capabilities)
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
