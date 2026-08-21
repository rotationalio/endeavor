package backup_test

import (
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/backup"
	v1models "go.rtnl.ai/endeavor/pkg/backup/archivev1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	v2models "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/radish/status"
)

// Verifies that a supplied API key creates one default OpenRouter provider and
// credential and associates migrated models with that provider.
func TestTranslatorV1V2_OpenRouterProvider(t *testing.T) {
	t.Setenv("ENDEAVOR_OPENROUTER_API_KEY", "test-openrouter-key")
	created := time.Date(2026, 7, 7, 10, 0, 0, 0, time.UTC)
	llmID := ulid.Make()

	out, err := backup.NewTranslatorV1V2().Translate(&backup.V1ArchiveData{
		LLMs: []*v1models.LLM{
			{
				BaseModel: v1models.BaseModel{
					ID:       llmID,
					Created:  created,
					Modified: created,
				},
				Name: "Test model",
				Slug: "test-model",
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, out.Providers, 1)
	require.Len(t, out.ProviderCredentials, 1)
	require.Len(t, out.Credentials, 1)
	require.Len(t, out.Models, 1)
	apiKey, err := out.Credentials[0].APIKey()
	require.NoError(t, err)
	require.Equal(t, "test-openrouter-key", apiKey)

	provider := out.Providers[0]
	require.Equal(t, types.ProviderTypeOpenRouter, provider.ProviderType)
	require.Equal(t, "https://openrouter.ai/api/v1/", provider.Endpoint)
	require.True(t, provider.IsDefault)
	require.Equal(t, provider.ID, out.Models[0].ProviderID.ULID)
	require.True(t, out.Models[0].ProviderID.Valid)
	require.True(t, out.ProviderCredentials[0].IsDefault)
	require.Equal(t, provider.ID, out.ProviderCredentials[0].ProviderID)
}

// Verifies that translating LLM rows fails with an actionable error when the
// OpenRouter API key is absent.
func TestTranslatorV1V2_RequiresOpenRouterAPIKey(t *testing.T) {
	t.Setenv("ENDEAVOR_OPENROUTER_API_KEY", "")

	_, err := backup.NewTranslatorV1V2().Translate(&backup.V1ArchiveData{
		LLMs: []*v1models.LLM{{Slug: "test-model"}},
	})
	require.ErrorContains(t, err, "ENDEAVOR_OPENROUTER_API_KEY")
}

// Verifies that a legacy integration category becomes a v2 category association.
func TestTranslatorV1V2_IntegrationCategory(t *testing.T) {
	created := time.Date(2026, 7, 7, 10, 0, 0, 0, time.UTC)
	integrationID := ulid.Make()

	out, err := backup.NewTranslatorV1V2().Translate(&backup.V1ArchiveData{
		Integrations: []*v1models.Integration{
			{
				BaseModel: v1models.BaseModel{
					ID:       integrationID,
					Created:  created,
					Modified: created,
				},
				Name:     "MCP server",
				Category: "Data",
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, out.Categories, 1)
	require.Len(t, out.IntegrationCategories, 1)
	require.Equal(t, "Data", out.Categories[0].Name)
	require.Equal(t, "data", out.Categories[0].Slug)
	require.Equal(t, integrationID, out.IntegrationCategories[0].IntegrationID)
	require.Equal(t, out.Categories[0].ID, out.IntegrationCategories[0].CategoryID)
}

// Verifies that generation model metadata and legacy MIME types populate the
// corresponding v2 model and modality fields.
func TestTranslatorV1V2_CurrentGenerationAndTestCaseFields(t *testing.T) {
	created := time.Date(2026, 7, 7, 10, 0, 0, 0, time.UTC)
	experimentID := ulid.Make()
	generationID := ulid.Make()
	testCaseID := ulid.Make()

	translator := backup.NewTranslatorV1V2()
	generations, _, err := translator.TranslateGenerations([]*v1models.Generation{
		{
			BaseModel: v1models.BaseModel{
				ID:       generationID,
				Created:  created,
				Modified: created,
			},
			ExperimentID: experimentID,
			LLMSlug:      "openrouter/test-model",
			ModelParams:  v1models.ModelParameters{"temperature": 0.2},
			OutputType:   media.Type("application/json"),
		},
	})
	require.NoError(t, err)
	require.Len(t, generations, 1)
	require.True(t, generations[0].Model.Valid)

	var generationModel map[string]any
	require.NoError(t, json.Unmarshal(generations[0].Model.JSONB, &generationModel))
	require.Equal(t, "openrouter/test-model", generationModel["slug"])
	require.Equal(t, map[string]any{"temperature": 0.2}, generationModel["params"])
	require.Equal(t, modality.Document, generations[0].OutputModality.Modality)

	_, versions, _, err := translator.TranslateTestCases([]*v1models.TestCase{
		{
			BaseModel: v1models.BaseModel{
				ID:       testCaseID,
				Created:  created,
				Modified: created,
			},
			InputType: media.Type("image/png"),
		},
	})
	require.NoError(t, err)
	require.Len(t, versions, 1)
	require.Equal(t, modality.Image, versions[0].InputModality)
}

// Verifies that failed run-task data preserves v2 status and timestamps and
// contributes to usage error counts.
func TestTranslatorV1V2_RunTaskStatusAndUsageErrors(t *testing.T) {
	created := time.Date(2026, 7, 7, 10, 0, 0, 0, time.UTC)
	modified := created.Add(time.Minute)
	agentID := ulid.Make()
	taskID := ulid.Make()
	experimentID := ulid.Make()
	testCaseID := ulid.Make()
	generationID := ulid.Make()
	runID := ulid.Make()

	out, err := backup.NewTranslatorV1V2().Translate(&backup.V1ArchiveData{
		Agents: []*v1models.Agent{
			{
				BaseModel: v1models.BaseModel{ID: agentID, Created: created, Modified: created},
				Name:      "Agent",
				Slug:      "agent",
			},
		},
		Tasks: []*v1models.Task{
			{
				BaseModel: v1models.BaseModel{ID: taskID, Created: created, Modified: created},
				AgentID:   agentID,
				Name:      "Task",
				Slug:      "task",
				State:     enum.TaskStateDraft,
			},
		},
		TestCases: []*v1models.TestCase{
			{
				BaseModel: v1models.BaseModel{ID: testCaseID, Created: created, Modified: created},
				TaskID:    taskID,
				Name:      "Case",
				InputType: media.Type("text/plain"),
			},
		},
		Experiments: []*v1models.Experiment{
			{
				BaseModel: v1models.BaseModel{ID: experimentID, Created: created, Modified: created},
				Name:      "Experiment",
				Slug:      "experiment",
				Status:    enum.ExperimentStatusReady,
				TaskID:    taskID,
			},
		},
		ExperimentRuns: []*v1models.Run{
			{
				BaseModel:    v1models.BaseModel{ID: runID, Created: created, Modified: modified},
				ExperimentID: experimentID,
				Failed:       1,
			},
		},
		Generations: []*v1models.Generation{
			{
				BaseModel:    v1models.BaseModel{ID: generationID, Created: created, Modified: modified},
				ExperimentID: experimentID,
				Error:        sql.NullString{String: "failed", Valid: true},
			},
		},
		ExperimentRunTasks: []*v1models.RunTask{
			{
				RunID:        runID,
				TestCaseID:   testCaseID,
				GenerationID: ulid.NullULID{ULID: generationID, Valid: true},
				Status:       enum.TaskStatusFailed,
				Error:        sql.NullString{String: "failed", Valid: true},
				Created:      created,
				Modified:     modified,
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, out.ExperimentTestCases, 1)
	require.Equal(t, status.Failed, out.ExperimentTestCases[0].Status)
	require.Equal(t, modified, out.ExperimentTestCases[0].Modified.Time())

	require.Len(t, out.Usages, 2)
	for _, usage := range out.Usages {
		require.Equal(t, uint64(1), usage.Errors)
	}
}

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
