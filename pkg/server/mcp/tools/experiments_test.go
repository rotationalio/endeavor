package tools_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

type mockPurser struct{}

func (m *mockPurser) Store(ctx context.Context, namespace string, data []byte) (string, error) {
	return "", nil
}

func (m *mockPurser) Retrieve(ctx context.Context, namespace string, id string) ([]byte, error) {
	return json.RawMessage(`{"type": "api_key", "api_key": "secret"}`), nil
}

func (m *mockPurser) Update(ctx context.Context, namespace string, id string, data []byte) error {
	return nil
}

func (m *mockPurser) Delete(ctx context.Context, namespace string, id string) error {
	return nil
}

func TestCreateExperimentTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) {
		return ulid.Make(), nil
	}
	backend.OnCreateExperiment = func(*models.Experiment) (sql.Result, error) {
		return nil, nil
	}

	request := api.ExperimentCreate{
		Name:           "Test Experiment",
		Description:    "Test Description",
		ContextType:    "application/json",
		InputModality:  modality.Text,
		OutputModality: modality.Text,
	}

	t.Run("slug", func(t *testing.T) {
		request.TaskID = "test-task-slug"

		data, err := json.Marshal(request)
		require.NoError(t, err)

		result, err := tools.CreateExperimentTool(st).Handler(context.Background(), data)
		require.NoError(t, err)

		var out api.Experiment
		require.NoError(t, json.Unmarshal(result, &out))
		require.Equal(t, request.Name, out.Name)
		require.Equal(t, request.Description, out.Description)
		require.Equal(t, enum.ExperimentStatusDraft, out.Status)
		require.Equal(t, request.ContextType, out.ContextType)
		require.Equal(t, request.InputModality, out.InputModality)
		require.Equal(t, request.OutputModality, out.OutputModality)
	})

	t.Run("ulid", func(t *testing.T) {
		request.TaskID = ulid.Make().String()

		data, err := json.Marshal(request)
		require.NoError(t, err)

		result, err := tools.CreateExperimentTool(st).Handler(context.Background(), data)
		require.NoError(t, err)

		var out api.Experiment
		require.NoError(t, json.Unmarshal(result, &out))
		require.Equal(t, request.Name, out.Name)
		require.Equal(t, request.Description, out.Description)
		require.Equal(t, enum.ExperimentStatusDraft, out.Status)
		require.Equal(t, request.ContextType, out.ContextType)
		require.Equal(t, request.InputModality, out.InputModality)
		require.Equal(t, request.OutputModality, out.OutputModality)
	})

	t.Run("model name", func(t *testing.T) {
		// Validates that a model name can be resolved to a model ID when
		// creating an experiment.
		taskID, modelID := ulid.Make(), ulid.Make()
		backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) { return taskID, nil }
		backend.OnListModels = func(filter.ListFilter) (tidal.Cursor[*models.Model], error) {
			return mock.SliceCursor([]*models.Model{{BaseModel: tidal.BaseModel{ID: modelID}, Name: "Test Model"}}), nil
		}
		backend.OnCreateExperiment = func(experiment *models.Experiment) (sql.Result, error) {
			require.Equal(t, modelID, experiment.ModelID.ULID)
			return nil, nil
		}

		request.TaskID = taskID.String()
		request.ModelName = "Test Model"
		data, err := json.Marshal(request)
		require.NoError(t, err)

		result, err := tools.CreateExperimentTool(st).Handler(context.Background(), data)
		require.NoError(t, err)

		var out api.Experiment
		require.NoError(t, json.Unmarshal(result, &out))
		require.Equal(t, modelID, out.ModelID)
	})
}

func TestGetExperimentTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	id := ulid.Make()
	backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) {
		return &models.Experiment{
			BaseModel: tidal.BaseModel{ID: id},
			Name:      "Test Experiment",
		}, nil
	}

	request := tools.ExperimentID{}

	t.Run("slug", func(t *testing.T) {
		request.Experiment = "test-experiment-slug"

		data, err := json.Marshal(request)
		require.NoError(t, err)

		result, err := tools.GetExperimentTool(st).Handler(context.Background(), data)
		require.NoError(t, err)

		var out api.Experiment
		require.NoError(t, json.Unmarshal(result, &out))
		require.Equal(t, id.String(), out.ID.String())
	})

	t.Run("ulid", func(t *testing.T) {
		request.Experiment = id.String()

		data, err := json.Marshal(request)
		require.NoError(t, err)

		result, err := tools.GetExperimentTool(st).Handler(context.Background(), data)
		require.NoError(t, err)

		var out api.Experiment
		require.NoError(t, json.Unmarshal(result, &out))
		require.Equal(t, id.String(), out.ID.String())
	})
}

func TestListExperimentsTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) {
		return ulid.Make(), nil
	}
	backend.OnListExperiments = func(filter.ListFilter) (tidal.Cursor[*models.Experiment], error) {
		return mock.SliceCursor([]*models.Experiment{{Name: "Test Experiment", BaseModel: tidal.BaseModel{ID: ulid.Make()}}}), nil
	}

	// Exercise task resolution and query shapes against the same fixture.
	for _, tc := range []struct {
		name  string
		task  string
		query json.RawMessage
	}{
		{"slug", "test-task-slug", json.RawMessage(`{"page_size":1}`)},
		{"ulid", ulid.Make().String(), json.RawMessage(`{"page_size":1}`)},
		{"omitted query", "test-task-slug", nil},
		{"empty query", "test-task-slug", json.RawMessage(`{}`)},
		{"null query", "test-task-slug", json.RawMessage(`null`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := struct {
				Task  string          `json:"task"`
				Query json.RawMessage `json:"query,omitempty"`
			}{Task: tc.task, Query: tc.query}
			data, err := json.Marshal(request)
			require.NoError(t, err)

			result, err := tools.ListExperimentsTool(st).Handler(context.Background(), data)
			require.NoError(t, err)

			var out api.ExperimentList
			require.NoError(t, json.Unmarshal(result, &out))
			require.Len(t, out.Experiments, 1)
			require.Equal(t, "Test Experiment", out.Experiments[0].Name)
		})
	}

	// Missing and blank task values must fail before the operation reaches storage.
	for _, tc := range []struct {
		name string
		args string
	}{
		{name: "missing", args: `{"query":{}}`},
		{name: "empty", args: `{"task":""}`},
		{name: "whitespace", args: `{"task":" \t "}`},
	} {
		t.Run("required task/"+tc.name, func(t *testing.T) {
			_, err := tools.ListExperimentsTool(st).Handler(context.Background(), json.RawMessage(tc.args))
			require.Error(t, err)

			var toolErr *tools.ToolError
			require.ErrorAs(t, err, &toolErr)
			require.Equal(t, tools.OutcomeInvalidArgs, toolErr.Outcome())
			require.Equal(t, tools.CategoryMissingField, toolErr.Category())
			require.Equal(t, "task", toolErr.Field())
			require.Equal(t, "task is required", toolErr.Message())
		})
	}
}

func TestUpdateExperimentTestCasesTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	experimentID := ulid.Make()
	testCaseVersionIDs := []ulid.ULID{ulid.Make(), ulid.Make()}
	var createdAssociation *models.ExperimentTestCase
	backend.OnListExperimentTestCases = func(filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error) {
		return mock.SliceCursor([]*models.ExperimentTestCase{{ExperimentID: experimentID, TestCaseVersionID: testCaseVersionIDs[0]}}), nil
	}
	backend.OnCreateExperimentTestCase = func(row *models.ExperimentTestCase) (sql.Result, error) {
		createdAssociation = row
		return nil, nil
	}
	backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) {
		return &models.Experiment{
			BaseModel: tidal.BaseModel{ID: experimentID},
		}, nil
	}

	request := tools.UpdateExperimentTestCasesInput{
		ExperimentID: experimentID,
		TestCaseVersions: &api.TestCaseVersions{
			TestCaseVersionIDs: testCaseVersionIDs,
		},
	}
	data, err := json.Marshal(request)
	require.NoError(t, err)

	result, err := tools.UpdateExperimentTestCasesTool(st).Handler(context.Background(), data)
	require.NoError(t, err)

	var out api.Experiment
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, experimentID, out.ID)
	require.NotNil(t, createdAssociation)
	require.Equal(t, experimentID, createdAssociation.ExperimentID)
	require.Equal(t, testCaseVersionIDs[1], createdAssociation.TestCaseVersionID)
	require.Equal(t, status.Pending, createdAssociation.Status)
}

func TestRunExperimentTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	credentials.SetTransactionPurser(func(tx conn.Tx) (credentials.SecretPurser, error) {
		return &mockPurser{}, nil
	})

	model := &models.Model{
		BaseModel:  tidal.BaseModel{ID: ulid.Make()},
		Name:       "Test Model",
		Slug:       "test-model",
		ProviderID: ulid.NullULID{Valid: true, ULID: ulid.Make()},
	}

	// Return a draft experiment ready to be run.
	prompts := templates.Templates{
		{
			Index:    0,
			Role:     prompts.RoleUser,
			Content:  "Test Prompt: {{ .Context }}",
			Renderer: render.Go,
		},
	}
	promptsJSON, err := json.Marshal(prompts)
	require.NoError(t, err)

	experiment := &models.Experiment{
		BaseModel: tidal.BaseModel{ID: ulid.Make()},
		Status:    enum.ExperimentStatusDraft,
		Name:      "Test Experiment",
		ModelID:   ulid.NullULID{Valid: true, ULID: model.ID},
		Prompts:   fields.NullJSONB{Valid: true, JSONB: promptsJSON},
	}

	backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) {
		return experiment, nil
	}
	backend.OnUpdateExperiment = func(*models.Experiment) error {
		return nil
	}
	backend.OnExperimentReady = func(ulid.ULID) error {
		return nil
	}
	backend.OnRetrieveModel = func(sql.NamedArg) (*models.Model, error) {
		return model, nil
	}
	backend.OnRetrieveProvider = func(sql.NamedArg) (*models.Provider, error) {
		return &models.Provider{
			BaseModel:    tidal.BaseModel{ID: model.ProviderID.ULID},
			ProviderType: provider.ProviderTypeOpenAI,
			Endpoint:     "http://example.com",
			CatalogURL:   "http://example.com/models",
			APIType:      provider.APITypeOpenAIChatCompletions,
		}, nil
	}
	backend.OnRetrieveDefaultProviderCredential = func(providerID ulid.ULID) (*models.ProviderCredential, error) {
		return &models.ProviderCredential{
			AuthType: auth.TypeAPIKey,
		}, nil
	}
	backend.OnListExperimentTestCases = func(filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error) {
		return mock.SliceCursor([]*models.ExperimentTestCase{{ExperimentID: experiment.ID, TestCaseVersionID: ulid.Make()}}), nil
	}
	backend.OnRetrieveTestCaseVersion = func(id ulid.ULID) (*models.TestCaseVersion, error) {
		return &models.TestCaseVersion{
			Context: fields.NullJSONB{Valid: true, JSONB: fields.JSONB(json.RawMessage(`{"context": "value"}`))},
		}, nil
	}

	request := tools.ExperimentID{
		Experiment: experiment.ID.String(),
	}
	data, err := json.Marshal(request)
	require.NoError(t, err)

	result, err := tools.RunExperimentTool(st).Handler(context.Background(), data)
	require.NoError(t, err)

	var out api.Experiment
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, experiment.ID.String(), out.ID.String())
}

func TestCloneExperimentTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	experiment := &models.Experiment{
		BaseModel: tidal.BaseModel{ID: ulid.Make()},
		ModelID:   ulid.NullULID{Valid: true, ULID: ulid.Make()},
	}
	backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) {
		return experiment, nil
	}
	backend.OnCreateUsage = func(*models.Usage) (sql.Result, error) {
		return nil, nil
	}
	backend.OnCreateExperiment = func(*models.Experiment) (sql.Result, error) {
		return nil, nil
	}
	backend.OnListExperimentTestCases = func(filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error) {
		return mock.SliceCursor([]*models.ExperimentTestCase{}), nil
	}
	backend.OnListExperimentPrompts = func(filter.ListFilter) (tidal.Cursor[*models.ExperimentPrompt], error) {
		return mock.SliceCursor([]*models.ExperimentPrompt{}), nil
	}
	backend.OnListExperimentResources = func(filter.ListFilter) (tidal.Cursor[*models.ExperimentResource], error) {
		return mock.SliceCursor([]*models.ExperimentResource{}), nil
	}
	backend.OnListExperimentTools = func(filter.ListFilter) (tidal.Cursor[*models.ExperimentTool], error) {
		return mock.SliceCursor([]*models.ExperimentTool{}), nil
	}
	backend.OnLoadExperimentCapabilities = func(*models.Experiment) error {
		return nil
	}

	request := tools.ExperimentID{
		Experiment: experiment.ID.String(),
	}
	data, err := json.Marshal(request)
	require.NoError(t, err)

	result, err := tools.CloneExperimentTool(st).Handler(context.Background(), data)
	require.NoError(t, err)

	var out api.Experiment
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, experiment.ModelID.ULID.String(), out.ModelID.String())
}

func TestCompareExperimentsTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	taskID := ulid.Make()
	backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) {
		return &models.Experiment{
			BaseModel: tidal.BaseModel{ID: ulid.Make()},
			TaskID:    taskID,
		}, nil
	}
	backend.OnListExperiments = func(filter.ListFilter) (tidal.Cursor[*models.Experiment], error) {
		return mock.SliceCursor([]*models.Experiment{
			{
				BaseModel: tidal.BaseModel{ID: ulid.Make()},
				TaskID:    taskID,
			},
		}), nil
	}
	backend.OnListMetricsForTask = func(any, *filter.Filter) (tidal.Cursor[*models.Metric], error) {
		return mock.SliceCursor([]*models.Metric{}), nil
	}
	backend.OnListGenerations = func(filter.ListFilter) (tidal.Cursor[*models.Generation], error) {
		return mock.SliceCursor([]*models.Generation{}), nil
	}

	request := api.EvaluationCompareQuery{
		ExperimentID:        ulid.Make(),
		CompareExperimentID: ulid.Make(),
	}
	data, err := json.Marshal(request)
	require.NoError(t, err)

	result, err := tools.CompareExperimentsTool(st).Handler(context.Background(), data)
	require.NoError(t, err)

	var out api.EvaluationComparison
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, taskID.String(), out.TaskID.String())
}
