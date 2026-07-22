package backup_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/backup"
	v1models "go.rtnl.ai/endeavor/pkg/backup/archivev1"
	"go.rtnl.ai/endeavor/pkg/enum"
	v2models "go.rtnl.ai/endeavor/pkg/store/models"
)

// TestTranslatorV1V2_MissingLLMUsesSingleSentinelModel ensures orphaned llm_id
// references all map to one synthesized v2 model row.
func TestTranslatorV1V2_MissingLLMUsesSingleSentinelModel(t *testing.T) {
	ts := time.Date(2026, 7, 7, 11, 0, 0, 0, time.UTC)
	agentID := ulid.Make()
	taskID := ulid.Make()
	missingLLM1 := ulid.Make()
	missingLLM2 := ulid.Make()

	translator := backup.NewTranslatorV1V2()
	out, err := translator.Translate(&backup.V1ArchiveData{
		Agents: []*v1models.Agent{
			{
				BaseModel: v1models.BaseModel{ID: agentID, Created: ts, Modified: ts},
				Name:      "Agent",
				Slug:      "agent",
			},
		},
		Tasks: []*v1models.Task{
			{
				BaseModel: v1models.BaseModel{ID: taskID, Created: ts, Modified: ts},
				AgentID:   agentID,
				Name:      "Task",
				Slug:      "task",
				State:     enum.TaskStateDraft,
			},
		},
		Experiments: []*v1models.Experiment{
			{
				BaseModel: v1models.BaseModel{ID: ulid.Make(), Created: ts, Modified: ts},
				Name:      "Experiment A",
				Slug:      "experiment-a",
				Status:    enum.ExperimentStatusReady,
				TaskID:    taskID,
				LLMID:     missingLLM1,
			},
			{
				BaseModel: v1models.BaseModel{ID: ulid.Make(), Created: ts, Modified: ts},
				Name:      "Experiment B",
				Slug:      "experiment-b",
				Status:    enum.ExperimentStatusReady,
				TaskID:    taskID,
				LLMID:     missingLLM2,
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, out.Models, 1)
	require.Len(t, out.Experiments, 2)

	sentinelID := out.Models[0].ID
	require.Equal(t, sentinelID, out.Experiments[0].ModelID.ULID)
	require.Equal(t, sentinelID, out.Experiments[1].ModelID.ULID)
	require.Equal(t, "migrated-v1-missing-model-sentinel", out.Models[0].Slug)
}

// TestTranslatorV1V2_TwoPassSelfReferences preserves self-referential links even
// when rows are out of insertion order.
func TestTranslatorV1V2_TwoPassSelfReferences(t *testing.T) {
	ts := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)
	userID := ulid.Make()
	objectID := ulid.Make()
	parentCommentID := ulid.Make()
	childCommentID := ulid.Make()
	parentMediaID := ulid.Make()
	childMediaID := ulid.Make()

	translator := backup.NewTranslatorV1V2()
	out, err := translator.Translate(&backup.V1ArchiveData{
		Users: []*v1models.User{
			{
				BaseModel: v1models.BaseModel{ID: userID, Created: ts, Modified: ts},
				Name:      "User",
				Email:     "user@example.com",
			},
		},
		Comments: []*v1models.Comment{
			{
				BaseModel:  v1models.BaseModel{ID: childCommentID, Created: ts, Modified: ts},
				ObjectID:   objectID,
				ObjectType: enum.ContentTypeGeneration,
				UserID:     userID,
				Content:    "child",
				ReplyTo:    ulid.NullULID{ULID: parentCommentID, Valid: true},
			},
			{
				BaseModel:  v1models.BaseModel{ID: parentCommentID, Created: ts, Modified: ts},
				ObjectID:   objectID,
				ObjectType: enum.ContentTypeGeneration,
				UserID:     userID,
				Content:    "parent",
			},
		},
		Media: []*v1models.Media{
			{
				BaseModel:     v1models.BaseModel{ID: childMediaID, Created: ts, Modified: ts},
				Name:          "child.txt",
				URI:           "blobs://child",
				ContentType:   "text/plain",
				FileSize:      1,
				Checksum:      []byte("c"),
				ConvertedFrom: ulid.NullULID{ULID: parentMediaID, Valid: true},
			},
			{
				BaseModel:   v1models.BaseModel{ID: parentMediaID, Created: ts, Modified: ts},
				Name:        "parent.txt",
				URI:         "blobs://parent",
				ContentType: "text/plain",
				FileSize:    1,
				Checksum:    []byte("p"),
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, out.Comments, 2)
	require.Len(t, out.Media, 2)

	var childComment *v2models.Comment
	for _, row := range out.Comments {
		if row.ID == childCommentID {
			childComment = row
			break
		}
	}
	require.NotNil(t, childComment)
	require.True(t, childComment.ReplyTo.Valid)
	require.Equal(t, parentCommentID, childComment.ReplyTo.ULID)

	var childMedia *v2models.Media
	for _, row := range out.Media {
		if row.ID == childMediaID {
			childMedia = row
			break
		}
	}
	require.NotNil(t, childMedia)
	require.True(t, childMedia.ConvertedFrom.Valid)
	require.Equal(t, parentMediaID, childMedia.ConvertedFrom.ULID)
}

// TestTranslatorV1V2_BAOSkipsRowsWithoutOwners ensures BAOs with no valid owners
// are dropped instead of violating v2's exactly-one-owner constraint.
func TestTranslatorV1V2_BAOSkipsRowsWithoutOwners(t *testing.T) {
	ts := time.Date(2026, 7, 7, 13, 0, 0, 0, time.UTC)
	translator := backup.NewTranslatorV1V2()
	out, err := translator.Translate(&backup.V1ArchiveData{
		BAOs: []*v1models.BAO{
			{
				BaseModel:  v1models.BaseModel{ID: ulid.Make(), Created: ts, Modified: ts},
				AgentID:    ulid.NullULID{ULID: ulid.Make(), Valid: true},
				Objectives: "orphan",
			},
			{
				BaseModel:  v1models.BaseModel{ID: ulid.Make(), Created: ts, Modified: ts},
				TaskID:     ulid.NullULID{ULID: ulid.Make(), Valid: true},
				Objectives: "orphan task",
			},
		},
	})
	require.NoError(t, err)
	require.Empty(t, out.BAOs)
}

// TestTranslatorV1V2_CofferKeyRetiredMapsActive verifies retired key mapping.
func TestTranslatorV1V2_CofferKeyRetiredMapsActive(t *testing.T) {
	translator := backup.NewTranslatorV1V2()
	now := time.Now().UTC()
	rows, err := translator.TranslateCofferKeys([]*v1models.CofferKey{
		{
			KeyID:         []byte("k1"),
			Namespace:     "default",
			LockerEdition: "v1",
			Shibboleth:    []byte("s"),
			Retired:       sql.NullTime{Valid: true, Time: now},
			Created:       now,
		},
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.False(t, rows[0].Active)
	require.False(t, rows[0].Retired.IsZero())
}
