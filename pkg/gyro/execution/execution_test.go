package execution_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/horizon/metadata"
	"go.rtnl.ai/horizon/task"
)

// Stamping replaces only the policy value and keeps the original metadata map unchanged.
func TestStampPreservesMetadata(t *testing.T) {
	original := metadata.Metadata{
		execution.MetadataKey: string(execution.Experiment),
		"source":              "test",
	}
	tsk := &task.Task{Metadata: original}

	require.NoError(t, execution.Stamp(tsk, execution.Release))
	require.Equal(t, string(execution.Release), tsk.Metadata[execution.MetadataKey])
	require.Equal(t, "test", tsk.Metadata["source"])
	require.Equal(t, string(execution.Experiment), original[execution.MetadataKey])
}

// Stamping rejects nil tasks and unsupported policies.
func TestStampRejectsInvalidInputs(t *testing.T) {
	require.ErrorIs(t, execution.Stamp(nil, execution.Experiment), execution.ErrTaskRequired)
	require.Error(t, execution.Stamp(&task.Task{}, "unknown"))
}

// Reading accepts only a recognized string policy.
func TestFromTask(t *testing.T) {
	for _, test := range []struct {
		name     string
		metadata metadata.Metadata
		want     execution.Kind
		wantErr  bool
	}{
		{name: "experiment", metadata: metadata.Metadata{execution.MetadataKey: string(execution.Experiment)}, want: execution.Experiment},
		{name: "release", metadata: metadata.Metadata{execution.MetadataKey: string(execution.Release)}, want: execution.Release},
		{name: "usage only", metadata: metadata.Metadata{execution.MetadataKey: string(execution.UsageOnly)}, want: execution.UsageOnly},
		{name: "missing", metadata: metadata.Metadata{}, wantErr: true},
		{name: "wrong type", metadata: metadata.Metadata{execution.MetadataKey: 3}, wantErr: true},
		{name: "unknown", metadata: metadata.Metadata{execution.MetadataKey: "other"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			kind, err := execution.FromTask(&task.Task{Metadata: test.metadata})
			if test.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, kind)
		})
	}

	_, err := execution.FromTask(nil)
	require.ErrorIs(t, err, execution.ErrTaskRequiredForPolicyResolution)
}
