package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/metadata"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Verifies policy stamping keeps other values.
func TestStampExecutionKindPreservesMetadata(t *testing.T) {
	original := metadata.Metadata{
		models.ExecutionKindMetadataKey: string(models.ExecutionKindExperiment),
		"source":                        "test",
	}
	tsk := &task.Task{Metadata: original}

	require.NoError(t, models.StampExecutionKind(tsk, models.ExecutionKindRelease))
	require.Equal(t, string(models.ExecutionKindRelease), tsk.Metadata[models.ExecutionKindMetadataKey])
	require.Equal(t, "test", tsk.Metadata["source"])
	require.Equal(t, string(models.ExecutionKindExperiment), original[models.ExecutionKindMetadataKey])
}

// Verifies nil tasks and unknown policies fail.
func TestStampExecutionKindRejectsInvalidInputs(t *testing.T) {
	require.Error(t, models.StampExecutionKind(nil, models.ExecutionKindExperiment))
	require.Error(t, models.StampExecutionKind(&task.Task{}, "unknown"))
}

// Verifies conversion preserves metadata and uses a fresh snapshot.
func TestReleaseHorizonTaskStampsReleaseMetadata(t *testing.T) {
	snapshot, err := json.Marshal(&task.Task{
		Slug:  "frozen-task",
		Model: task.Model{Slug: "provider/model"},
		Metadata: metadata.Metadata{
			models.ExecutionKindMetadataKey: string(models.ExecutionKindExperiment),
			"source":                        "snapshot",
		},
	})
	require.NoError(t, err)

	release := &models.Release{Horizon: fields.JSONB(snapshot)}
	release.ID = ulid.Make()

	converted, err := release.HorizonTask()
	require.NoError(t, err)
	require.Equal(t, release.ID, converted.ID)
	require.Equal(t, "provider/model", converted.Model.Slug)
	require.Equal(t, string(models.ExecutionKindRelease), converted.Metadata[models.ExecutionKindMetadataKey])
	require.Equal(t, "snapshot", converted.Metadata["source"])

	converted.Metadata["source"] = "changed"
	reloaded, err := release.HorizonTask()
	require.NoError(t, err)
	require.Equal(t, "snapshot", reloaded.Metadata["source"])
}

// Verifies empty and malformed data fail.
func TestReleaseHorizonTaskRejectsInvalidSnapshots(t *testing.T) {
	_, err := (&models.Release{}).HorizonTask()
	require.Error(t, err)

	_, err = (&models.Release{Horizon: fields.JSONB("{")}).HorizonTask()
	require.Error(t, err)
}
