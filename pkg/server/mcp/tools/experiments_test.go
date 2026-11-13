package tools_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/horizon/render"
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

	// Invoke the tool handle
	request := api.ExperimentCreate{
		TaskID:         "test-task-id",
		Name:           "Test Experiment",
		Description:    "Test Description",
		ContextType:    "application/json",
		InputModality:  modality.Text,
		OutputModality: modality.Text,
	}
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

	request := tools.ExperimentID{
		Experiment: id.String(),
	}
	data, err := json.Marshal(request)
	require.NoError(t, err)

	result, err := tools.GetExperimentTool(st).Handler(context.Background(), data)
	require.NoError(t, err)

	var out api.Experiment
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, id.String(), out.ID.String())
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

	request := tools.ListExperimentsInput{
		Task: "test-task-id",
		Query: &api.ExperimentListQuery{
			PageQuery: paging.PageQuery{
				PageSize: 1,
			},
		},
	}
	data, err := json.Marshal(request)
	require.NoError(t, err)

	result, err := tools.ListExperimentsTool(st).Handler(context.Background(), data)
	require.NoError(t, err)

	var out api.ExperimentList
	require.NoError(t, json.Unmarshal(result, &out))
	require.Len(t, out.Experiments, 1)
	require.Equal(t, "Test Experiment", out.Experiments[0].Name)
}

func TestUpdateExperimentTestCasesTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	testCaseVersionIDs := []ulid.ULID{ulid.Make(), ulid.Make()}
	backend.OnListExperimentTestCases = func(filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error) {
		return mock.SliceCursor([]*models.ExperimentTestCase{{ExperimentID: ulid.Make(), TestCaseVersionID: testCaseVersionIDs[0]}}), nil
	}
	backend.OnCreateExperimentTestCase = func(*models.ExperimentTestCase) (sql.Result, error) {
		return nil, nil
	}
	backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) {
		return &models.Experiment{
			BaseModel: tidal.BaseModel{ID: ulid.Make()},
		}, nil
	}

	request := tools.UpdateExperimentTestCasesInput{
		ExperimentID: ulid.Make(),
		TestCaseVersions: &api.TestCaseVersions{
			TestCaseVersionIDs: testCaseVersionIDs,
		},
	}
	data, err := json.Marshal(request)
	require.NoError(t, err)

	_, err = tools.UpdateExperimentTestCasesTool(st).Handler(context.Background(), data)
	require.NoError(t, err)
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

// createExperimentFieldCase is a valid sample for one field and a check of its decoded value.
type createExperimentFieldCase struct {
	value any
	check func(t *testing.T, in api.ExperimentCreate)
}

// createExperimentFieldCases returns a valid sample for every create_experiment field.
func createExperimentFieldCases() map[string]createExperimentFieldCase {
	modelID := ulid.Make()
	capabilityID := ulid.Make()

	return map[string]createExperimentFieldCase{
		"task_id":      {"test-task-id", func(t *testing.T, in api.ExperimentCreate) { require.Equal(t, "test-task-id", in.TaskID) }},
		"name":         {"Test Experiment", func(t *testing.T, in api.ExperimentCreate) { require.Equal(t, "Test Experiment", in.Name) }},
		"slug":         {"test-experiment", func(t *testing.T, in api.ExperimentCreate) { require.Equal(t, "test-experiment", in.Slug) }},
		"description":  {"A description", func(t *testing.T, in api.ExperimentCreate) { require.Equal(t, "A description", in.Description) }},
		"context_type": {"text/plain", func(t *testing.T, in api.ExperimentCreate) { require.Equal(t, "text/plain", in.ContextType) }},
		"input_modality": {"text", func(t *testing.T, in api.ExperimentCreate) {
			require.Equal(t, modality.Text, in.InputModality)
		}},
		"input_schema": {
			map[string]any{"name": "input", "mime_type": "application/json", "version": "1", "data": "{}"},
			func(t *testing.T, in api.ExperimentCreate) {
				require.NotNil(t, in.InputSchema)
				require.Equal(t, "input", in.InputSchema.Name)
				require.Equal(t, "application/json", in.InputSchema.MimeType)
			},
		},
		"output_modality": {[]string{"text", "image"}, func(t *testing.T, in api.ExperimentCreate) {
			require.Equal(t, modality.Text|modality.Image, in.OutputModality)
		}},
		"output_schema": {
			map[string]any{"name": "output", "mime_type": "application/json", "version": "1", "data": "{}"},
			func(t *testing.T, in api.ExperimentCreate) {
				require.NotNil(t, in.OutputSchema)
				require.Equal(t, "output", in.OutputSchema.Name)
			},
		},
		"model_id":   {modelID.String(), func(t *testing.T, in api.ExperimentCreate) { require.Equal(t, modelID, in.ModelID) }},
		"model_name": {"gpt-test", func(t *testing.T, in api.ExperimentCreate) { require.Equal(t, "gpt-test", in.ModelName) }},
		"renderer":   {"go", func(t *testing.T, in api.ExperimentCreate) { require.Equal(t, render.Go, in.Renderer) }},
		"prompts": {
			[]any{map[string]any{"index": 0, "role": "system", "template": "You are helpful."}},
			func(t *testing.T, in api.ExperimentCreate) {
				require.Len(t, in.Prompts, 1)
				require.Equal(t, prompts.RoleSystem, in.Prompts[0].Role)
				require.Equal(t, "You are helpful.", in.Prompts[0].Template)
			},
		},
		"parameters": {map[string]any{"max_tokens": 4096}, func(t *testing.T, in api.ExperimentCreate) {
			require.JSONEq(t, `{"max_tokens":4096}`, string(in.Parameters))
		}},
		"capabilities": {
			[]any{map[string]any{"type": "integration_tool", "id": capabilityID.String()}},
			func(t *testing.T, in api.ExperimentCreate) {
				require.NotNil(t, in.Capabilities)
				require.Len(t, *in.Capabilities, 1)
				require.Equal(t, resource.IntegrationTool, (*in.Capabilities)[0].Type)
				require.Equal(t, capabilityID, (*in.Capabilities)[0].ID)
			},
		},
	}
}

// TestCreateExperimentSchemaFieldsDecode checks each advertised field validates
// against the schema and decodes.
func TestCreateExperimentSchemaFieldsDecode(t *testing.T) {
	var schema jsonschema.Schema
	require.NoError(t, json.Unmarshal(tools.CreateExperimentTool(nil).InputSchema, &schema))

	cases := createExperimentFieldCases()

	// Every advertised field must have a case, and every case must be advertised.
	for name := range schema.Properties {
		require.Contains(t, cases, name, "schema property %q has no decode test", name)
	}
	for name := range cases {
		require.Contains(t, schema.Properties, name, "decode test %q is not in the schema", name)
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			raw, err := json.Marshal(map[string]any{name: tc.value})
			require.NoError(t, err)

			var instance map[string]any
			require.NoError(t, json.Unmarshal(raw, &instance))

			// Validate only this property; other required fields are absent.
			prop, err := schema.Properties[name].Resolve(nil)
			require.NoError(t, err)
			require.NoError(t, prop.Validate(instance[name]))

			in, err := tools.DecodeCreateExperiment(raw)
			require.NoError(t, err)
			tc.check(t, in)
		})
	}
}

// callTool invokes a named tool through tool_call and returns its result.
func callTool(t *testing.T, registry tools.Registry, name string, input map[string]any) (json.RawMessage, error) {
	t.Helper()

	raw, err := json.Marshal(map[string]any{"tool": name, "input": input})
	require.NoError(t, err)

	result, err := tools.APITools(registry)[0].Handler(context.Background(), raw)
	if err != nil {
		return nil, err
	}

	var output tools.ToolCallOutput
	require.NoError(t, json.Unmarshal(result, &output))
	require.Equal(t, name, output.Tool)
	return output.Result, nil
}

// TestToolCallCreateExperimentRoundTripsEveryField sends every advertised field
// through tool_call and checks each decodes.
func TestToolCallCreateExperimentRoundTripsEveryField(t *testing.T) {
	cases := createExperimentFieldCases()
	input := make(map[string]any, len(cases))
	for name, tc := range cases {
		input[name] = tc.value
	}

	tool, decoded := tools.CreateExperimentCaptureTool()
	_, err := callTool(t, tools.Registry{tool}, "create_experiment", input)
	require.NoError(t, err)

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) { tc.check(t, decoded()) })
	}
}

// TestToolCallCreateExperimentWithStore sends the persistable fields through
// tool_call to the real tool. Capabilities are excluded: the mock store cannot
// reconcile them.
func TestToolCallCreateExperimentWithStore(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) {
		return ulid.Make(), nil
	}
	backend.OnCreateExperiment = func(*models.Experiment) (sql.Result, error) {
		return nil, nil
	}

	cases := createExperimentFieldCases()
	delete(cases, "capabilities")
	input := make(map[string]any, len(cases))
	for name, tc := range cases {
		input[name] = tc.value
	}

	result, err := callTool(t, tools.Registry{tools.CreateExperimentTool(st)}, "create_experiment", input)
	require.NoError(t, err)

	var out api.Experiment
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, "Test Experiment", out.Name)
	require.Equal(t, "test-experiment", out.Slug)
	require.Equal(t, "A description", out.Description)
	require.Equal(t, "text/plain", out.ContextType)
	require.Equal(t, modality.Text, out.InputModality)
	require.Equal(t, modality.Text|modality.Image, out.OutputModality)
	require.Equal(t, cases["model_id"].value, out.ModelID.String())
	require.Equal(t, render.Go, out.Renderer)
	require.Len(t, out.Prompts, 1)
	require.Equal(t, "You are helpful.", out.Prompts[0].Template)
	require.JSONEq(t, `{"max_tokens":4096}`, string(out.Parameters))
	require.Equal(t, enum.ExperimentStatusDraft, out.Status)
}

// TestToolCallCreateExperimentQAReproPayloads replays the payloads from the QA
// report, where each failed with "invalid tool arguments". Each must now satisfy
// the advertised schema and create the experiment, except that parameters must
// be an object, so an array is rejected.
func TestToolCallCreateExperimentQAReproPayloads(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) { return ulid.Make(), nil }
	backend.OnCreateExperiment = func(*models.Experiment) (sql.Result, error) { return nil, nil }

	var schema jsonschema.Schema
	require.NoError(t, json.Unmarshal(tools.CreateExperimentTool(st).InputSchema, &schema))
	resolved, err := schema.Resolve(nil)
	require.NoError(t, err)

	// Schema-compliant base: no model_id, empty object parameters, model_name set.
	base := func() map[string]any {
		return map[string]any{
			"task_id":         "01M7955RPFW4QDQWZRKJQ38J12",
			"name":            "QA experiment",
			"input_modality":  "text",
			"output_modality": "text",
			"renderer":        "go",
			"prompts":         []any{map[string]any{"index": 0, "role": "system", "template": "hi"}},
			"model_name":      "gpt-test",
			"parameters":      map[string]any{},
		}
	}

	tests := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"schema-compliant payload with empty object parameters", func(map[string]any) {}},
		{"with context_type", func(m map[string]any) { m["context_type"] = "text/plain" }},
		{"parameters as object", func(m map[string]any) { m["parameters"] = map[string]any{"max_tokens": 4096} }},
		{"model_id as ULID string", func(m map[string]any) { m["model_id"] = ulid.Make().String() }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := base()
			tc.mutate(input)

			raw, err := json.Marshal(input)
			require.NoError(t, err)
			var instance map[string]any
			require.NoError(t, json.Unmarshal(raw, &instance))
			require.NoError(t, resolved.Validate(instance))

			result, err := callTool(t, tools.Registry{tools.CreateExperimentTool(st)}, "create_experiment", input)
			require.NoError(t, err)

			var out api.Experiment
			require.NoError(t, json.Unmarshal(result, &out))
			require.Equal(t, "QA experiment", out.Name)
		})
	}

	// parameters must be an object, so the old schema's array shape is rejected,
	// with a validation error naming the field, not a generic decode failure.
	t.Run("parameters as empty array is rejected", func(t *testing.T) {
		input := base()
		input["parameters"] = []any{}

		raw, err := json.Marshal(input)
		require.NoError(t, err)
		var instance map[string]any
		require.NoError(t, json.Unmarshal(raw, &instance))
		require.Error(t, resolved.Validate(instance), "schema should not advertise an array")

		_, err = callTool(t, tools.Registry{tools.CreateExperimentTool(st)}, "create_experiment", input)
		require.ErrorContains(t, err, "parameters")

		var toolErr *tools.ToolError
		require.ErrorAs(t, err, &toolErr)
		require.False(t, toolErr.IsDecodeFailure())
	})

	// A 16-integer byte array was the schema's old model_id shape; it is no longer
	// advertised, so the decoder must reject it and name the field.
	t.Run("model_id as 16-int array is rejected with its field", func(t *testing.T) {
		input := base()
		input["model_id"] = make([]int, 16)

		_, err := callTool(t, tools.Registry{tools.CreateExperimentTool(st)}, "create_experiment", input)
		require.Error(t, err)

		var toolErr *tools.ToolError
		require.ErrorAs(t, err, &toolErr)
		require.True(t, toolErr.IsDecodeFailure())
		require.Equal(t, "model_id", toolErr.Field())
	})
}
