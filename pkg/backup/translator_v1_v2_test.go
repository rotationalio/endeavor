package backup_test

import (
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/backup"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/media"
	v1models "go.rtnl.ai/endeavor/pkg/store/models"
	v2models "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/x/stats"
)

// TestTranslatorV1V2_LowRiskMappings verifies direct low-risk entity mappings.
func TestTranslatorV1V2_LowRiskMappings(t *testing.T) {
	ts := time.Date(2026, 7, 7, 10, 0, 0, 0, time.UTC)
	userID := ulid.Make()
	agentID := ulid.Make()
	taskID := ulid.Make()
	metricID := ulid.Make()
	baoID := ulid.Make()
	integrationID := ulid.Make()
	promptID := ulid.Make()
	commentID := ulid.Make()
	mediaID := ulid.Make()
	keyID := []byte("key-1")
	secretID := ulid.Make()
	notificationID := ulid.Make()

	src := &backup.V1ArchiveData{
		Users: []*v1models.User{
			{
				BaseModel: v1models.BaseModel{ID: userID, Created: ts, Modified: ts},
				Name:      "Ada",
				Email:     "ada@example.com",
			},
		},
		Agents: []*v1models.Agent{
			{
				BaseModel:   v1models.BaseModel{ID: agentID, Created: ts, Modified: ts},
				Name:        "Writer",
				Slug:        "writer",
				Description: "Writes responses",
				BAOID:       ulid.NullULID{ULID: baoID, Valid: true},
			},
		},
		Tasks: []*v1models.Task{
			{
				BaseModel:   v1models.BaseModel{ID: taskID, Created: ts, Modified: ts},
				AgentID:     agentID,
				Name:        "Summarize",
				Slug:        "summarize",
				Description: "Summarize text",
			},
		},
		Metrics: []*v1models.Metric{
			{
				BaseModel: v1models.BaseModel{ID: metricID, Created: ts, Modified: ts},
				TaskID:    taskID,
				Criterion: v1models.Criterion{
					Name: "Accuracy",
				},
			},
		},
		BAOs: []*v1models.BAO{
			{
				BaseModel:  v1models.BaseModel{ID: baoID, Created: ts, Modified: ts},
				AgentID:    ulid.NullULID{ULID: agentID, Valid: true},
				Objectives: "Reduce defects",
				EndUsers:   []string{"operators"},
			},
		},
		Integrations: []*v1models.Integration{
			{
				BaseModel:       v1models.BaseModel{ID: integrationID, Created: ts, Modified: ts},
				Name:            "Internal MCP",
				ProtocolVersion: "2024-11-05",
			},
		},
		MCPPrompts: []*v1models.MCPPrompt{
			{
				BaseModel:     v1models.BaseModel{ID: promptID, Created: ts, Modified: ts},
				IntegrationID: integrationID,
				Name:          "summarize",
				Title:         "Summarize",
			},
		},
		Comments: []*v1models.Comment{
			{
				BaseModel:  v1models.BaseModel{ID: commentID, Created: ts, Modified: ts},
				ObjectID:   taskID,
				ObjectType: enum.ContentTypeGeneration,
				UserID:     userID,
				Content:    "Looks good",
			},
		},
		Media: []*v1models.Media{
			{
				BaseModel:   v1models.BaseModel{ID: mediaID, Created: ts, Modified: ts},
				Name:        "sample.txt",
				URI:         "blobs://old",
				ContentType: "text/plain",
				FileSize:    10,
				Checksum:    []byte("abc"),
			},
		},
		Notifications: []*v1models.Notification{
			{
				BaseModel:   v1models.BaseModel{ID: notificationID, Created: ts, Modified: ts},
				RecipientID: userID,
				Type:        enum.NotificationTypeReviewRequest,
				Title:       "Review",
				Message:     "Please review",
			},
		},
		CofferKeys: []*v1models.CofferKey{
			{
				KeyID:         keyID,
				Namespace:     "default",
				LockerEdition: "v1",
				Shibboleth:    []byte("proof"),
				Created:       ts,
			},
		},
		CofferSecrets: []*v1models.CofferSecret{
			{
				Namespace:  "default",
				ID:         secretID,
				Ciphertext: []byte("cipher"),
				KeyID:      keyID,
				Created:    ts,
				Modified:   ts,
			},
		},
	}

	translator := backup.NewTranslatorV1V2()
	out, err := translator.Translate(src)
	require.NoError(t, err)

	require.Len(t, out.Users, 1)
	require.Equal(t, userID, out.Users[0].ID)
	require.Equal(t, "Ada", out.Users[0].Name)

	require.Len(t, out.Agents, 1)
	require.Equal(t, agentID, out.Agents[0].ID)
	require.Equal(t, "writer", out.Agents[0].Slug)
	require.True(t, out.Agents[0].BAOID.Valid)

	require.Len(t, out.Tasks, 1)
	require.Equal(t, taskID, out.Tasks[0].ID)
	require.Equal(t, agentID, out.Tasks[0].AgentID)

	require.Len(t, out.Metrics, 1)
	require.Equal(t, metricID, out.Metrics[0].ID)
	require.Equal(t, "accuracy", out.Metrics[0].Slug)

	require.Len(t, out.BAOs, 1)
	require.Equal(t, baoID, out.BAOs[0].ID)

	require.Len(t, out.Integrations, 1)
	require.Equal(t, integrationID, out.Integrations[0].ID)

	require.Len(t, out.MCPPrompts, 1)
	require.Equal(t, promptID, out.MCPPrompts[0].ID)

	require.Len(t, out.Comments, 1)
	require.Equal(t, commentID, out.Comments[0].ID)

	require.Len(t, out.Media, 1)
	require.Equal(t, mediaID, out.Media[0].ID)
	require.Equal(t, "blobs://old", out.Media[0].URI)

	require.Len(t, out.Notifications, 1)
	require.Equal(t, notificationID, out.Notifications[0].ID)

	require.Len(t, out.CofferKeys, 1)
	require.True(t, out.CofferKeys[0].Active)
	require.Equal(t, keyID, out.CofferKeys[0].KeyID)

	require.Len(t, out.CofferSecrets, 1)
	require.Equal(t, secretID, out.CofferSecrets[0].ID)
}

// TestTranslatorV1V2_HighRiskMappings verifies implemented v1->v2 translations.
func TestTranslatorV1V2_HighRiskMappings(t *testing.T) {
	ts := time.Date(2026, 7, 7, 10, 0, 0, 0, time.UTC)
	modified := ts.Add(5 * time.Minute)
	llmID := ulid.Make()
	agentID := ulid.Make()
	taskID := ulid.Make()
	experimentID := ulid.Make()
	generationID := ulid.Make()
	testCaseID := ulid.Make()
	runID := ulid.Make()
	metricID := ulid.Make()
	reviewerID := ulid.Make()
	integrationID := ulid.Make()
	resourceID := ulid.Make()
	toolID := ulid.Make()
	promptID := ulid.Make()
	reviewID := ulid.Make()

	translator := backup.NewTranslatorV1V2()
	out, err := translator.Translate(&backup.V1ArchiveData{
		Users: []*v1models.User{
			{
				BaseModel: v1models.BaseModel{ID: reviewerID, Created: ts, Modified: modified},
				Name:      "Reviewer",
				Email:     "reviewer@example.com",
			},
		},
		LLMs: []*v1models.LLM{
			{
				BaseModel:         v1models.BaseModel{ID: llmID, Created: ts, Modified: modified},
				Name:              "LLM One",
				Slug:              "llm-one",
				Description:       "desc",
				License:           sql.NullString{String: "MIT", Valid: true},
				InputCost:         sql.NullFloat64{Float64: 0.1, Valid: true},
				OutputCost:        sql.NullFloat64{Float64: 0.2, Valid: true},
				ContextSize:       sql.NullString{String: "32000", Valid: true},
				TokensPerMinute:   sql.NullInt64{Int64: 1000, Valid: true},
				RequestsPerMinute: sql.NullInt64{Int64: 100, Valid: true},
			},
		},
		Agents: []*v1models.Agent{
			{
				BaseModel: v1models.BaseModel{ID: agentID, Created: ts, Modified: modified},
				Name:      "Agent One",
				Slug:      "agent-one",
			},
		},
		Tasks: []*v1models.Task{
			{
				BaseModel: v1models.BaseModel{ID: taskID, Created: ts, Modified: modified},
				AgentID:   agentID,
				Name:      "Task One",
				Slug:      "task-one",
				State:     enum.TaskStateDraft,
			},
		},
		Metrics: []*v1models.Metric{
			{
				BaseModel: v1models.BaseModel{ID: metricID, Created: ts, Modified: modified},
				TaskID:    taskID,
				Criterion: v1models.Criterion{Name: "Quality"},
			},
		},
		Integrations: []*v1models.Integration{
			{
				BaseModel: v1models.BaseModel{ID: integrationID, Created: ts, Modified: modified},
				Name:      "Integration",
				Endpoint:  "https://example.com/mcp",
			},
		},
		MCPPrompts: []*v1models.MCPPrompt{
			{
				BaseModel:     v1models.BaseModel{ID: promptID, Created: ts, Modified: modified},
				IntegrationID: integrationID,
				Name:          "prompt",
				Title:         "Prompt",
			},
		},
		MCPResources: []*v1models.MCPResource{
			{
				BaseModel:     v1models.BaseModel{ID: resourceID, Created: ts, Modified: modified},
				IntegrationID: integrationID,
				Name:          "resource",
				Title:         "Resource",
				MimeType:      "text/plain",
				URI:           "https://example.com/resource",
				Annotations: &v1models.Annotations{
					Audience:     []v1models.Role{"user"},
					LastModified: "now",
					Priority:     1.0,
				},
			},
		},
		MCPTools: []*v1models.MCPTool{
			{
				BaseModel:     v1models.BaseModel{ID: toolID, Created: ts, Modified: modified},
				IntegrationID: integrationID,
				Name:          "tool",
				Title:         "Tool",
				InputSchema:   []byte(`{"type":"object"}`),
				OutputSchema:  []byte(`{"type":"string"}`),
				Annotations: &v1models.ToolAnnotations{
					ReadOnlyHint: true,
					Title:        "Read only",
				},
			},
		},
		Experiments: []*v1models.Experiment{
			{
				BaseModel: v1models.BaseModel{ID: experimentID, Created: ts, Modified: modified},
				Name:      "Experiment",
				Slug:      "experiment",
				Status:    enum.ExperimentStatusReady,
				TaskID:    taskID,
				LLMID:     llmID,
				AvailableCapabilities: &v1models.ExperimentCapabilities{
					Prompts:   []ulid.ULID{promptID},
					Resources: []ulid.ULID{resourceID},
					Tools:     []ulid.ULID{toolID},
				},
			},
		},
		Generations: []*v1models.Generation{
			{
				BaseModel:      v1models.BaseModel{ID: generationID, Created: ts, Modified: modified},
				TaskID:         taskID,
				ExperimentID:   experimentID,
				Name:           "Generation",
				LLMSlug:        "llm-one",
				RenderedPrompt: v1models.MessagePrompt{{Role: horizon.RoleUser, Content: "prompt"}},
				Output:         "output",
				OutputType:     media.TextPlain,
				InputTokens:    11,
				OutputTokens:   22,
				TotalTokens:    33,
				APICost:        0.12,
				EnergyCost:     0.01,
				Latency:        175 * time.Millisecond,
			},
		},
		TestCases: []*v1models.TestCase{
			{
				BaseModel:    v1models.BaseModel{ID: testCaseID, Created: ts, Modified: modified},
				TaskID:       taskID,
				Name:         "Case One",
				InputContext: horizon.Context{"prompt": "hello"},
				InputType:    media.TextPlain,
				OutputType:   media.ApplicationJSON,
				Expected:     "expected output",
			},
		},
		ExperimentRuns: []*v1models.Run{
			{
				BaseModel:        v1models.BaseModel{ID: runID, Created: ts, Modified: modified},
				ExperimentID:     experimentID,
				Status:           enum.TaskStatusCompleted,
				InputTokens:      101,
				OutputTokens:     202,
				TotalCost:        1.5,
				EnergyCost:       0.2,
				InferenceLatency: 2 * time.Second,
				Completed:        1,
			},
		},
		ExperimentRunTasks: []*v1models.RunTask{
			{
				RunID:        runID,
				TestCaseID:   testCaseID,
				GenerationID: ulid.NullULID{ULID: generationID, Valid: true},
				Status:       enum.TaskStatusCompleted,
				Created:      ts,
				Modified:     modified,
			},
		},
		Feedback: []*v1models.Feedback{
			{
				BaseModel:    v1models.BaseModel{ID: ulid.Make(), Created: ts, Modified: modified},
				GenerationID: generationID,
				UserID:       reviewerID,
				ReviewID:     ulid.NullULID{ULID: reviewID, Valid: true},
				Scores:       v1models.Scores{metricID: 0.75},
			},
		},
	})
	require.NoError(t, err)

	require.Len(t, out.Providers, 1)
	require.Len(t, out.ProviderCredentials, 1)
	require.Len(t, out.Credentials, 1)

	require.Len(t, out.Models, 1)
	require.Equal(t, llmID, out.Models[0].ID)
	require.True(t, out.Models[0].ProviderID.Valid)
	require.Len(t, out.Licenses, 1)
	require.True(t, out.Models[0].LicenseID.Valid)

	require.Len(t, out.Experiments, 1)
	require.Equal(t, out.Models[0].ID, out.Experiments[0].ModelID)
	require.True(t, out.Experiments[0].UsageID.Valid)

	require.Len(t, out.TestCases, 1)
	require.True(t, out.TestCases[0].GoldenExample.Valid)
	require.Equal(t, generationID, out.TestCases[0].GoldenExample.ULID)

	require.Len(t, out.TestCaseVersions, 1)
	require.True(t, out.TestCaseVersions[0].GenerationID.Valid)
	require.Equal(t, generationID, out.TestCaseVersions[0].GenerationID.ULID)

	require.Len(t, out.ExperimentTestCases, 1)
	require.True(t, out.ExperimentTestCases[0].GenerationID.Valid)
	require.Equal(t, generationID, out.ExperimentTestCases[0].GenerationID.ULID)

	require.Len(t, out.Usages, 2)
	taskUsageID := out.Tasks[0].UsageID.ULID
	require.NotEqual(t, ulid.Zero, taskUsageID)
	experimentUsage := usageByID(t, out.Usages, out.Experiments[0].UsageID.ULID)
	taskUsage := usageByID(t, out.Usages, taskUsageID)
	var expectedInvocations stats.Statistics[int64]
	expectedInvocations.Update(1)
	require.True(t, v2models.EqualStats(experimentUsage.Invocations, expectedInvocations))
	require.True(t, v2models.EqualStats(taskUsage.Invocations, expectedInvocations))
	var expectedInput stats.Statistics[int64]
	expectedInput.Update(11)
	require.True(t, v2models.EqualStats(experimentUsage.InputTokens, expectedInput))
	require.True(t, v2models.EqualStats(taskUsage.InputTokens, expectedInput))

	require.Len(t, out.Scores, 1)
	require.Equal(t, metricID, out.Scores[0].MetricID)
	require.Equal(t, 0.75, out.Scores[0].Score)

	require.Len(t, out.MCPResources, 1)
	require.NotNil(t, out.MCPResources[0].Annotations)
	require.Len(t, *out.MCPResources[0].Annotations, 1)
	require.Len(t, out.MCPTools, 1)
	require.True(t, out.MCPTools[0].InputSchema.Valid)
	require.True(t, out.MCPTools[0].OutputSchema.Valid)
	require.Len(t, out.Schemas, 2)

	require.Len(t, out.Generations, 1)
	require.True(t, out.Generations[0].Context.Valid)
	var ctx map[string]any
	require.NoError(t, json.Unmarshal(out.Generations[0].Context.JSONB, &ctx))
	migration, ok := ctx["_migration"].(map[string]any)
	require.True(t, ok)
	v1, ok := migration["v1"].(map[string]any)
	require.True(t, ok)
	runIDs, ok := v1["run_ids"].([]any)
	require.True(t, ok)
	require.Contains(t, runIDs, runID.String())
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
	require.Equal(t, sentinelID, out.Experiments[0].ModelID)
	require.Equal(t, sentinelID, out.Experiments[1].ModelID)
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

func usageByID(t *testing.T, rows []*v2models.Usage, id ulid.ULID) *v2models.Usage {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	require.FailNowf(t, "usage not found", "usage %s was not found", id.String())
	return nil
}
