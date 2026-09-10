package gyro

import (
	"context"
	"database/sql"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	blobmock "go.rtnl.ai/endeavor/pkg/blobs/mock"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	endeavorconfig "go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	endeavorerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	clientconfig "go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	horizonerrors "go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/mock"
	"go.rtnl.ai/endeavor/pkg/mcp"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store"
	storemock "go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=======================
// OutputText
//=======================

// Ensures outputText correctly converts various input types to sql.NullString.
func TestOutputText(t *testing.T) {
	tests := []struct {
		name   string
		input  any
		expect sql.NullString
	}{
		{
			name:   "nil",
			input:  nil,
			expect: sql.NullString{},
		},
		{
			name:  "string",
			input: "plain text",
			expect: sql.NullString{
				String: "plain text",
				Valid:  true,
			},
		},
		{
			name:  "raw JSON",
			input: json.RawMessage(`{"domain":"Healthcare"}`),
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
		{
			name:  "bytes",
			input: []byte(`{"domain":"Healthcare"}`),
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
		{
			name:  "structured value",
			input: map[string]string{"domain": "Healthcare"},
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual, err := outputText(test.input)
			require.NoError(t, err)
			require.Equal(t, test.expect, actual)
		})
	}
}

//=======================
// Release user prompt
//=======================

// Verifies API context fills the user prompt only when the rendered release
// prompt did not already provide one.
func TestFillReleaseUserPrompt(t *testing.T) {
	payload := horizon.Context{"query": "hello from api"}
	text, err := payload.String()
	require.NoError(t, err)

	t.Run("fills blank user message", func(t *testing.T) {
		got := fillReleaseUserPrompt([]horizon.Message{
			{Role: horizon.RoleSystem, Content: "You are a helper."},
			{Role: horizon.RoleUser, Content: "<no value>"},
		}, payload)
		require.Equal(t, "You are a helper.", got[0].Content)
		require.Equal(t, text, got[1].Content)
	})

	t.Run("keeps rendered user message", func(t *testing.T) {
		got := fillReleaseUserPrompt([]horizon.Message{
			{Role: horizon.RoleUser, Content: "Summarize: already rendered"},
		}, payload)
		require.Equal(t, "Summarize: already rendered", got[0].Content)
	})

	t.Run("appends user message when missing", func(t *testing.T) {
		got := fillReleaseUserPrompt([]horizon.Message{
			{Role: horizon.RoleSystem, Content: "You are a helper."},
		}, payload)
		require.Len(t, got, 2)
		require.Equal(t, horizon.RoleUser, got[1].Role)
		require.Equal(t, text, got[1].Content)
	})

	t.Run("empty context is a no-op", func(t *testing.T) {
		in := []horizon.Message{{Role: horizon.RoleUser, Content: ""}}
		got := fillReleaseUserPrompt(in, nil)
		require.Equal(t, in, got)
	})
}

//=======================
// ExecuteRelease Testing
//=======================

// Test that attachments are included on experiment execution.
func (s *executeReleaseSuite) TestExecuteExperimentAttachments() {
	prompts := `[{"index":0,"role":"user","template":"Summarize {{ .context }}","renderer":"go"}]`
	s.Inference.OnGenerate = func(_ context.Context, request *horizon.Request) (*horizon.Response, error) {
		s.Require().Equal("experiment-model", request.Model)
		s.Require().Len(request.Input, 1)
		s.Require().Equal("Summarize experiment input", request.Input[0].Content)
		return &horizon.Response{
			Model:  "experiment-model",
			Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "experiment output"}},
			Usage:  horizon.Usage{InputTokens: 3, OutputTokens: 4, TotalTokens: 7, APICost: 0.25},
		}, nil
	}

	experiment := storesuite.NewExperiment()
	experiment.Prompts = fields.NullJSONB{JSONB: fields.JSONB(prompts), Valid: true}
	s.Require().NoError(s.Store.CreateExperiment(s.Context(), experiment))

	media := storesuite.NewMedia()
	media.ContentType = "application/json"
	s.Require().NoError(s.Store.CreateMedia(s.Context(), media))

	tcv := storesuite.NewTestCaseVersion()
	tcv.Context = fields.NullJSONB{
		JSONB: fields.JSONB(`{"context": "experiment input"}`),
		Valid: true,
	}
	tcv.Attachments = []*models.Media{media}
	s.Require().NoError(s.Store.CreateMedia(s.Context(), media))

	model := storesuite.NewModel()
	model.Slug = "experiment-model"
	model.ProviderID = ulid.NullULID{ULID: s.Provider.ID, Valid: true}
	s.Require().NoError(s.Store.CreateModel(s.Context(), model))

	etc := storesuite.NewExperimentTestCase()
	experiment.Model = model
	etc.Experiment = experiment
	etc.TestCaseVersion = tcv
	etc.TestCase = storesuite.NewTestCase()
	s.Require().NoError(s.Store.CreateExperimentTestCase(s.Context(), etc))

	_, err := (&Gyro{db: s.Store}).ExecuteExperiment(s.Context(), etc)
	s.Require().NoError(err)
}

// TestReleaseExecutionSuccess exercises provider resolution, prompt rendering,
// inference, generation persistence, and usage recording for a release when no
// errors are expected to occur.
func (s *executeReleaseSuite) TestReleaseExecutionSuccess() {
	// -------------------------------------------------------------------------
	// Setup the mock inference response.
	// -------------------------------------------------------------------------
	s.Inference.OnGenerate = func(_ context.Context, request *horizon.Request) (*horizon.Response, error) {
		s.Require().Equal("release-model", request.Model)
		s.Require().Len(request.Input, 1)
		s.Require().Equal("Summarize: release input", request.Input[0].Content)
		return &horizon.Response{
			Model:  "release-model",
			Usage:  horizon.Usage{InputTokens: 3, OutputTokens: 4, TotalTokens: 7, APICost: 0.25},
			Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "release output"}},
		}, nil
	}

	// -------------------------------------------------------------------------
	// Build and persist the release configuration.
	// -------------------------------------------------------------------------
	// Seed every usage row in the parent chain up front. ExecuteRelease should
	// only aggregate into these rows; this test intentionally does not cover
	// creating and attaching missing usage rows.
	usageRows := map[string]*models.Usage{
		"agent":    storesuite.NewUsage(),
		"task":     storesuite.NewUsage(),
		"release":  storesuite.NewUsage(),
		"provider": storesuite.NewUsage(),
		"model":    storesuite.NewUsage(),
		"global":   storesuite.NewUsage(),
	}
	usageRows["global"].ID = endeavorconfig.GlobalUsageMetricsID
	for name, usage := range usageRows {
		if name == "global" {
			continue
		}
		s.Require().NoError(s.Store.CreateUsage(s.Context(), usage))
	}
	db, err := s.Store.SQLDB()
	s.Require().NoError(err)
	_, err = db.ExecContext(s.Context(), `
		INSERT INTO usage (
			id, invocations, errors, latency, input_tokens, output_tokens,
			total_tokens, api_cost, energy_cost
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		usageRows["global"].ID.Bytes(),
		usageRows["global"].Invocations,
		usageRows["global"].Errors,
		usageRows["global"].Latency,
		usageRows["global"].InputTokens,
		usageRows["global"].OutputTokens,
		usageRows["global"].TotalTokens,
		usageRows["global"].APICost,
		usageRows["global"].EnergyCost,
	)
	s.Require().NoError(err)

	agent := storesuite.NewAgent()
	agent.UsageID = ulid.NullULID{ULID: usageRows["agent"].ID, Valid: true}
	s.Require().NoError(s.Store.CreateAgent(s.Context(), agent))

	task := storesuite.NewTask()
	task.AgentID = agent.ID
	task.UsageID = ulid.NullULID{ULID: usageRows["task"].ID, Valid: true}
	s.Require().NoError(s.Store.CreateTask(s.Context(), task))

	s.Provider.UsageID = ulid.NullULID{ULID: usageRows["provider"].ID, Valid: true}
	s.Require().NoError(s.Store.UpdateProvider(s.Context(), s.Provider))

	model := storesuite.NewModel()
	model.Slug = "release-model"
	model.ProviderID = ulid.NullULID{ULID: s.Provider.ID, Valid: true}
	model.UsageID = ulid.NullULID{ULID: usageRows["model"].ID, Valid: true}
	s.Require().NoError(s.Store.CreateModel(s.Context(), model))

	experimentUsage := storesuite.NewUsage()
	s.Require().NoError(s.Store.CreateUsage(s.Context(), experimentUsage))
	experiment := storesuite.NewExperiment()
	experiment.TaskID = task.ID
	experiment.ModelID = ulid.NullULID{ULID: model.ID, Valid: true}
	experiment.UsageID = ulid.NullULID{ULID: experimentUsage.ID, Valid: true}
	s.Require().NoError(s.Store.CreateExperiment(s.Context(), experiment))

	release := storesuite.NewRelease()
	release.ID = ulid.Make()
	release.TaskID = task.ID
	release.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	release.UsageID = ulid.NullULID{ULID: usageRows["release"].ID, Valid: true}
	release.ProviderID = ulid.NullULID{ULID: s.Provider.ID, Valid: true}
	release.Horizon = fields.JSONB(`{
		"slug": "release-task",
		"version": "1.0.0",
		"modalities": {"input": "text", "output": "text", "context": "application/json"},
		"model": {"slug": "release-model", "params": {"temperature": 0.2}},
		"prompts": [{"index": 0, "role": "user", "template": "Summarize: {{ .context }}", "renderer": "go"}],
		"output": {"name": "summary", "mimetype": "text/plain"}
	}`)

	// Persist the release before executing it, as production code would.
	s.Require().NoError(s.Store.CreateRelease(s.Context(), release))

	// -------------------------------------------------------------------------
	// Execute the release through Gyro and verify the returned result.
	// -------------------------------------------------------------------------
	result, err := (&Gyro{db: s.Store}).ExecuteRelease(WithGenerationTitle(s.Context(), "01ARZ3NDEKTSV4RRFFQ69G5FAV"), &horizon.Input{
		Context: horizon.Context{horizon.DefaultKey: "release input"},
	}, release)
	s.Require().NoError(err)
	s.Require().Equal("release output", result.Output)

	// -------------------------------------------------------------------------
	// Verify the generation persisted by the runner.
	// -------------------------------------------------------------------------
	generations, err := s.Store.ListGenerationsForRelease(s.Context(), release.ID, &filter.Filter{})
	s.Require().NoError(err)
	s.Require().Len(generations, 1)
	generation := generations[0]
	s.Require().Equal(release.ID, generation.ReleaseID.ULID)
	s.Require().Equal("01ARZ3NDEKTSV4RRFFQ69G5FAV", generation.Title.String)
	s.Require().Equal("release output", generation.OutputText.String)
	s.Require().JSONEq(`{"slug":"release-model","params":{"temperature":0.2}}`, string(generation.Model.JSONB))
	s.Require().Equal(int64(3), generation.InputTokens.Int64)
	s.Require().Equal(int64(4), generation.OutputTokens.Int64)
	s.Require().Equal(int64(7), generation.TotalTokens.Int64)
	s.Require().Equal(0.25, generation.APICost.Float64)

	// -------------------------------------------------------------------------
	// Verify usage aggregation for the release's complete parent chain.
	// -------------------------------------------------------------------------
	for name, usage := range usageRows {
		recorded, retrieveErr := s.Store.RetrieveUsage(s.Context(), usage.ID)
		s.Require().NoError(retrieveErr, "retrieve %s usage", name)
		s.Require().Equal(uint64(3), recorded.Invocations, "%s invocations", name)
		s.Require().Equal(uint64(1), recorded.Errors, "%s errors", name)
		s.Require().Equal(int64(63), recorded.InputTokens.Total(), "%s input tokens", name)
		s.Require().Equal(int64(34), recorded.OutputTokens.Total(), "%s output tokens", name)
		s.Require().Equal(int64(97), recorded.TotalTokens.Total(), "%s total tokens", name)
		s.Require().InDelta(0.31, recorded.APICost.Total(), 1e-12, "%s API cost", name)
	}

	// Experiment usage should not change after release execution.
	recordedExperiment, err := s.Store.RetrieveExperiment(s.Context(), experiment.ID)
	s.Require().NoError(err)
	s.Require().True(recordedExperiment.UsageID.Valid)
	recordedExperimentUsage, err := s.Store.RetrieveUsage(s.Context(), experimentUsage.ID)
	s.Require().NoError(err)
	s.Require().True(experimentUsage.Equal(recordedExperimentUsage), "experiment usage should not change")
}

// TestReleaseExecutionAPIContextUserPrompt verifies that an API JSON body that
// does not include the experiment "context" template key is still stored as the
// generation's user prompt.
func (s *executeReleaseSuite) TestReleaseExecutionAPIContextUserPrompt() {
	payload := horizon.Context{"query": "hello from api"}
	expected, err := payload.String()
	s.Require().NoError(err)

	s.Inference.OnGenerate = func(_ context.Context, request *horizon.Request) (*horizon.Response, error) {
		s.Require().GreaterOrEqual(len(request.Input), 1)
		s.Require().Equal(horizon.RoleUser, request.Input[0].Role)
		s.Require().Equal(expected, request.Input[0].Content)
		return &horizon.Response{
			Model:  "api-context-model",
			Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "ok"}},
		}, nil
	}

	release := s.newReleaseForTest("api-context-model")
	_, err = (&Gyro{db: s.Store}).ExecuteRelease(s.Context(), &horizon.Input{Context: payload}, release)
	s.Require().NoError(err)

	generations, listErr := s.Store.ListGenerationsForRelease(s.Context(), release.ID, &filter.Filter{})
	s.Require().NoError(listErr)
	s.Require().Len(generations, 1)

	var messages []horizon.Message
	s.Require().NoError(generations[0].Prompt.UnmarshalTo(&messages))
	s.Require().Len(messages, 1)
	s.Require().Equal(horizon.RoleUser, messages[0].Role)
	s.Require().Equal(expected, messages[0].Content)
}

// TestReleaseExecutionProviderError verifies that a provider failure persists
// an error generation and returns the provider error to the caller.
func (s *executeReleaseSuite) TestReleaseExecutionProviderError() {
	expectedErr := stderrors.New("mock provider failed")
	s.Inference.OnGenerate = func(context.Context, *horizon.Request) (*horizon.Response, error) {
		return nil, expectedErr
	}

	release := s.newReleaseForTest("provider-error-model")
	_, executeErr := (&Gyro{db: s.Store}).ExecuteRelease(s.Context(), &horizon.Input{}, release)
	s.Require().ErrorIs(executeErr, horizonerrors.ErrInferenceConnectivity)

	generations, err := s.Store.ListGenerationsForRelease(s.Context(), release.ID, &filter.Filter{})
	s.Require().NoError(err)
	s.Require().Len(generations, 1)
	s.Require().Equal(executeErr.Error(), generations[0].Error.String)
	s.Require().True(generations[0].Error.Valid)
}

// TestReleaseExecutionProviderResolutionError verifies that a missing persisted
// provider stops execution before inference or generation persistence.
func (s *executeReleaseSuite) TestReleaseExecutionProviderResolutionError() {
	release := s.newReleaseForTest("resolution-error-model")
	missingProviderID := ulid.Make()
	release.ProviderID = ulid.NullULID{ULID: missingProviderID, Valid: true}

	_, err := (&Gyro{db: s.Store}).ExecuteRelease(s.Context(), &horizon.Input{}, release)
	s.Require().ErrorIs(err, tidal.ErrNotFound)
	s.Require().ErrorContains(err, fmt.Sprintf("could not resolve provider %s", missingProviderID))

	generations, listErr := s.Store.ListGenerationsForRelease(s.Context(), release.ID, &filter.Filter{})
	s.Require().NoError(listErr)
	s.Require().Empty(generations)
}

// TestReleaseExecutionValidation covers release-level failures that must occur
// before provider inference or generation persistence.
func (s *executeReleaseSuite) TestReleaseExecutionValidation() {
	tests := []struct {
		name    string
		release *models.Release
		check   func(error)
	}{
		{
			name:    "missing release ID",
			release: &models.Release{},
			check:   func(err error) { s.Require().ErrorIs(err, endeavorerrors.ErrNoReleaseID) },
		},
		{
			name: "invalid horizon",
			release: &models.Release{
				BaseModel: tidal.BaseModel{ID: ulid.Make()},
				Horizon:   fields.JSONB(`{"modalities":`),
			},
			check: func(err error) { s.Require().Error(err) },
		},
	}

	for _, test := range tests {
		s.Run(test.name, func() {
			_, err := (&Gyro{db: s.Store}).ExecuteRelease(s.Context(), &horizon.Input{}, test.release)
			test.check(err)
		})
	}
}

// TestRunnerFinalizePersistsGenerationWhenUsageFails verifies that generation
// persistence and usage recording use separate transactions.
func TestRunnerFinalizePersistsGenerationWhenUsageFails(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)

	expectedErr := stderrors.New("usage recording failed")
	var persisted *models.Generation
	persistedGenerations := make(map[ulid.ULID]*models.Generation)
	backend.OnCreateGeneration = func(generation *models.Generation) (sql.Result, error) {
		persisted = generation
		persistedGenerations[generation.ID] = generation
		return nil, nil
	}
	backend.OnRetrieveGeneration = func(id ulid.ULID) (*models.Generation, error) {
		return persistedGenerations[id], nil
	}
	backend.OnRecordUsage = func(*models.Generation, string, string) error {
		return expectedErr
	}

	provider, err := client.NewProvider(clientconfig.Provider{
		ID:                ulid.Make(),
		APIType:           types.APITypeMock,
		ProviderType:      types.ProviderTypeMock,
		InferenceEndpoint: "https://mock.example/inference",
		CatalogEndpoint:   "https://mock.example/catalog",
		Credentials:       credentials.APIKey("test-key"),
		NoCache:           true,
	})
	require.NoError(t, err)

	runner := &Runner{
		gyro:       &Gyro{db: st},
		inference:  provider,
		generation: &models.Generation{ReleaseID: ulid.NullULID{ULID: ulid.Make(), Valid: true}},
	}
	err = runner.Finalize(context.Background(), &horizon.Result{
		Output: "output",
		LLM:    horizon.Model{Slug: "model"},
	})
	require.ErrorIs(t, err, expectedErr)
	require.NotNil(t, persisted)
	retrieved, err := st.RetrieveGeneration(context.Background(), persisted.ID)
	require.NoError(t, err)
	require.Same(t, persisted, retrieved)
	backend.AssertCalls(t, storemock.CreateGeneration, 1)
	backend.AssertCalls(t, storemock.RecordUsage, 1)
}

// TestRunnerGenerateRecordsErrorUsage verifies that a persisted provider failure
// contributes an error invocation to usage independently of the returned error.
func TestRunnerGenerateRecordsErrorUsage(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)

	expectedErr := stderrors.New("mock provider failed")
	var persisted *models.Generation
	backend.OnCreateGeneration = func(generation *models.Generation) (sql.Result, error) {
		persisted = generation
		return nil, nil
	}
	backend.OnRecordUsage = func(generation *models.Generation, provider, model string) error {
		require.Same(t, persisted, generation)
		require.NotEmpty(t, provider)
		require.Equal(t, "model", model)
		return nil
	}
	backend.OnUpdateProviderStatus = func(sql.NamedArg, types.Status) error {
		t.Errorf("generation failure must not update provider status")
		return nil
	}
	backend.OnUpdateProviderCredentialStatus = func(ulid.ULID, ulid.ULID, types.Status) error {
		t.Errorf("generation failure must not update provider credential status")
		return nil
	}

	provider, err := client.NewProvider(clientconfig.Provider{
		ID:                ulid.Make(),
		APIType:           types.APITypeMock,
		ProviderType:      types.ProviderTypeMock,
		InferenceEndpoint: "https://mock.example/inference",
		CatalogEndpoint:   "https://mock.example/catalog",
		Credentials:       credentials.APIKey("test-key"),
		NoCache:           true,
	})
	require.NoError(t, err)
	inference := client.MockInferenceForTest(t, provider)
	inference.OnGenerate = func(context.Context, *horizon.Request) (*horizon.Response, error) {
		return nil, expectedErr
	}

	runner := &Runner{
		gyro:       &Gyro{db: st},
		inference:  provider,
		generation: &models.Generation{ReleaseID: ulid.NullULID{ULID: ulid.Make(), Valid: true}},
	}
	_, err = runner.Generate(context.Background(), &horizon.Request{Model: "model"})
	require.Error(t, err)
	require.NotNil(t, persisted)
	require.True(t, persisted.Error.Valid)
	require.Equal(t, "provider generate: inference connectivity check failed", persisted.Error.String)
	backend.AssertCalls(t, storemock.CreateGeneration, 1)
	backend.AssertCalls(t, storemock.RecordUsage, 1)
	backend.AssertCalls(t, storemock.UpdateProviderStatus, 0)
	backend.AssertCalls(t, storemock.UpdateProviderCredentialStatus, 0)
}

// Verifies that a terminal inference failure after an earlier turn persists
// the complete Horizon usage.
func TestRunnerGenerationFailureRetainsAccumulatedUsage(t *testing.T) {
	expectedErr := stderrors.New("mock provider failed")

	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	var persisted *models.Generation
	backend.OnCreateGeneration = func(generation *models.Generation) (sql.Result, error) {
		persisted = generation
		return nil, nil
	}
	backend.OnRecordUsage = func(*models.Generation, string, string) error {
		return nil
	}

	provider, err := client.NewProvider(clientconfig.Provider{
		ID:                ulid.Make(),
		APIType:           types.APITypeMock,
		ProviderType:      types.ProviderTypeMock,
		InferenceEndpoint: "https://mock.example/inference",
		CatalogEndpoint:   "https://mock.example/catalog",
		Credentials:       credentials.APIKey("test-key"),
		NoCache:           true,
	})
	require.NoError(t, err)

	inference := client.MockInferenceForTest(t, provider)
	var attempts int
	inference.OnGenerate = func(context.Context, *horizon.Request) (*horizon.Response, error) {
		attempts++
		if attempts == 1 {
			return &horizon.Response{Usage: horizon.Usage{
				InputTokens:  2,
				OutputTokens: 3,
				TotalTokens:  5,
			}}, nil
		}
		return nil, expectedErr
	}

	runner := &Runner{
		gyro:       &Gyro{db: st},
		inference:  provider,
		generation: &models.Generation{ReleaseID: ulid.NullULID{ULID: ulid.Make(), Valid: true}},
	}

	// Make 2 calls to the runner, then verify that the error is returned on the second call.
	_, err = runner.Generate(context.Background(), &horizon.Request{Model: "model"})
	require.NoError(t, err)
	_, err = runner.Generate(context.Background(), &horizon.Request{Model: "model"})
	require.Error(t, err)

	// Record the generation failure, then verify that the error is persisted.
	err = runner.RecordGenerationFailure(context.Background(), &horizon.Request{Model: "model"}, horizon.Usage{
		Invocations:  2,
		ToolCalls:    1,
		InputTokens:  7,
		OutputTokens: 9,
		TotalTokens:  16,
	}, err)
	require.NoError(t, err)

	require.Same(t, runner.generation, persisted)
	require.Equal(t, int64(2), persisted.Invocations.Int64)
	require.Equal(t, int64(1), persisted.ToolCalls.Int64)
	require.Equal(t, int64(7), persisted.InputTokens.Int64)
	require.Equal(t, int64(9), persisted.OutputTokens.Int64)
	backend.AssertCalls(t, storemock.CreateGeneration, 1)
	backend.AssertCalls(t, storemock.RecordUsage, 1)
}

//=======================
// ExecuteRelease Suite
//=======================

// TestExecuteRelease runs all of the executeReleaseSuite tests.
func TestExecuteRelease(t *testing.T) {
	opts := conftest.SuiteDefaults()
	opts.Providers = []string{conftest.ProviderSQLite}
	conftest.RunSuites(t, opts, func(provider string) suite.TestingSuite {
		s := &executeReleaseSuite{}
		conftest.ConfigureSuite(t, &s.DatabaseSuite, provider)
		return s
	})
}

type executeReleaseSuite struct {
	tsuite.DatabaseSuite
	Store     *store.Store
	Provider  *models.Provider
	Inference *mock.MockInference
}

func newBlobMockNoopClose() *blobmock.Store {
	b := blobmock.New()
	b.OnClose = func() error { return nil }
	return b
}

// SetupSuite creates the SQLite database used by the end-to-end release test.
func (s *executeReleaseSuite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()
	dsn := s.DSN()
	var err error
	s.Store, err = store.Open((&dsn).String())
	s.Require().NoError(err)

	// Start the media server for media grants
	blobs := newBlobMockNoopClose()
	mediaserve.Init("https://app.test", s.Store, blobs)
}

// SetupTest resets database fixtures, initializes Coffer, and registers a
// persisted mock provider whose client can be configured by each test.
func (s *executeReleaseSuite) SetupTest() {
	// Reset the database and seed the common reference data used by the store.
	s.DatabaseSuite.SetupTest()
	cfg := conftest.PrepareTestConfig(s.T(), &s.DatabaseSuite, conftest.TestConfigOptions{})
	conftest.SetupSuiteData(s.T(), &s.DatabaseSuite, s.Store, cfg, conftest.SuiteDefaults())

	// Initialize Coffer so provider credentials follow the production lookup path.
	s.Require().NoError(coffer.Init(context.Background(), s.Store, cfg.Coffer))

	// Register a persisted mock provider for ExecuteRelease to resolve.
	s.Provider = storesuite.NewProvider()
	s.Provider.ProviderType = types.ProviderTypeMock
	s.Provider.APIType = types.APITypeMock
	s.Provider.Endpoint = "https://mock.example/inference"
	s.Provider.CatalogURL = "https://mock.example/catalog"
	s.Provider.IsDefault = true
	s.Require().NoError(s.Store.CreateProvider(s.Context(), s.Provider))

	// Store the provider credential through Coffer and associate it with the provider.
	secretID, err := credentials.Store(s.Context(), coffer.ProviderCredentialsNamespace, credentials.APIKey("test-key"))
	s.Require().NoError(err)
	s.Require().NoError(s.Store.CreateProviderCredential(s.Context(), &models.ProviderCredential{
		ProviderID: s.Provider.ID,
		SecretID:   secretID,
		Name:       "Default",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  true,
	}))

	// Build the client from the same provider configuration Gyro will resolve,
	// then expose its mock inference backend for the test response.
	p, err := client.NewProvider(clientconfig.Provider{
		ID:                s.Provider.ID,
		APIType:           s.Provider.APIType,
		ProviderType:      s.Provider.ProviderType,
		InferenceEndpoint: s.Provider.Endpoint,
		CatalogEndpoint:   s.Provider.CatalogURL,
		Credentials:       credentials.APIKey("test-key"),
	})
	s.Require().NoError(err)
	s.Inference = client.MockInferenceForTest(s.T(), p)
	s.T().Cleanup(func() { client.ResetProviderCacheForTest(s.T()) })
}

// TearDownSuite closes the SQLite store and removes the temporary database.
func (s *executeReleaseSuite) TearDownSuite() {
	if s.Store != nil {
		_ = s.Store.Close()
	}
	s.DatabaseSuite.TearDownSuite()
}

// newReleaseForTest creates and persists a minimal release for error-path tests.
// The release uses the suite's seeded task and the suite's persisted provider,
// while allowing each test to choose the model slug used by Horizon.
func (s *executeReleaseSuite) newReleaseForTest(model string) *models.Release {
	release := storesuite.NewRelease()
	release.ID = ulid.Make()
	release.TaskID = storesuite.TaskID
	release.ProviderID = ulid.NullULID{ULID: s.Provider.ID, Valid: true}
	release.Horizon = fields.JSONB(fmt.Sprintf(`{
		"slug": "release-task",
		"version": "1.0.0",
		"modalities": {"input": "text", "output": "text"},
		"model": {"slug": %q},
		"prompts": [{"index": 0, "role": "user", "template": "{{ .context }}", "renderer": "go"}],
		"output": {"mimetype": "text/plain"}
	}`, model))
	modelRow := storesuite.NewModel()
	modelRow.Slug = model
	modelRow.ProviderID = ulid.NullULID{ULID: s.Provider.ID, Valid: true}
	s.Require().NoError(s.Store.CreateModel(s.Context(), modelRow))
	s.Require().NoError(s.Store.CreateRelease(s.Context(), release))
	return release
}

// Verifies experiment, release, and task capability scope precedence when
// preparing a runner.
func TestCapabilityProviderScopeResolution(t *testing.T) {
	// Set up identifiers for each possible source and a factory that captures
	// the scope requested by the runner.
	experimentID := ulid.Make()
	releaseID := ulid.Make()
	taskToolID := ulid.Make()
	factory := &scopeFactory{}

	tests := []struct {
		name       string
		generation *models.Generation
		task       *horizon.Task
		assert     func(t *testing.T, scope mcp.ProviderScope)
	}{
		{
			name:       "experiment takes precedence",
			generation: &models.Generation{ExperimentID: ulid.NullULID{ULID: experimentID, Valid: true}},
			task:       &horizon.Task{Capabilities: &horizon.Capabilities{Tools: []string{taskToolID.String()}}},
			assert: func(t *testing.T, scope mcp.ProviderScope) {
				require.Equal(t, experimentID, scope.ExperimentID.ULID)
				require.False(t, scope.ReleaseID.Valid)
				require.Nil(t, scope.Capabilities)
			},
		},
		{
			name:       "release takes precedence",
			generation: &models.Generation{ReleaseID: ulid.NullULID{ULID: releaseID, Valid: true}},
			task:       &horizon.Task{Capabilities: &horizon.Capabilities{Tools: []string{taskToolID.String()}}},
			assert: func(t *testing.T, scope mcp.ProviderScope) {
				require.Equal(t, releaseID, scope.ReleaseID.ULID)
				require.False(t, scope.ExperimentID.Valid)
				require.Nil(t, scope.Capabilities)
			},
		},
		{
			name: "task capabilities are explicit fallback",
			task: &horizon.Task{Capabilities: &horizon.Capabilities{
				Tools:     []string{taskToolID.String()},
				Resources: []string{ulid.Make().String()},
				Prompts:   []string{ulid.Make().String()},
			}},
			assert: func(t *testing.T, scope mcp.ProviderScope) {
				require.NotNil(t, scope.Capabilities)
				require.Equal(t, taskToolID, scope.Capabilities.Tools[0])
				require.Len(t, scope.Capabilities.Resources, 1)
				require.Len(t, scope.Capabilities.Prompts, 1)
			},
		},
	}

	// Run each precedence case through the runner's capability resolver and inspect
	// the exact scope handed to the provider factory.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			factory.scope = mcp.ProviderScope{}
			runner := &Runner{gyro: &Gyro{capabilities: factory}, generation: test.generation}
			require.NoError(t, runner.resolveCapabilities(context.Background(), test.task))
			test.assert(t, factory.scope)
		})
	}
}

// Verifies tasks without capability scope do not resolve a provider and remain
// valid ordinary runners.
func TestCapabilityProviderOptional(t *testing.T) {
	factory := &scopeFactory{}
	runner := &Runner{gyro: &Gyro{capabilities: factory}}

	require.NoError(t, runner.resolveCapabilities(context.Background(), &horizon.Task{}))
	require.Equal(t, 0, factory.calls)
	require.Nil(t, runner.Capabilities())
}

// Task capability IDs should reach the provider during preparation.
func TestRunnerPrepareWiresTaskCapabilities(t *testing.T) {
	provider := mcp.NewToolProvider(nil, nil)
	factory := &scopeFactory{provider: provider}
	runner := &Runner{gyro: &Gyro{capabilities: factory}}
	toolID := ulid.Make()

	task := &horizon.Task{
		Modalities: &horizon.Modalities{},
		Model:      horizon.Model{Slug: "test-model"},
		Provider: &clientconfig.Provider{
			ID:                ulid.Make(),
			APIType:           types.APITypeMock,
			ProviderType:      types.ProviderTypeMock,
			InferenceEndpoint: "https://mock.example/inference",
			CatalogEndpoint:   "https://mock.example/catalog",
			Credentials:       credentials.APIKey("test-key"),
			NoCache:           true,
		},
		Capabilities: &horizon.Capabilities{Tools: []string{toolID.String()}},
	}

	require.NoError(t, runner.Prepare(context.Background(), task))
	require.Same(t, provider, runner.Capabilities())
	require.Equal(t, 1, factory.calls)
	require.Equal(t, toolID, factory.scope.Capabilities.Tools[0])
	require.False(t, factory.scope.ExperimentID.Valid)
	require.False(t, factory.scope.ReleaseID.Valid)
}

// Verifies batched capability metrics are translated into integration usage and
// persisted once.
func TestRunnerRecordsCapabilityUsage(t *testing.T) {
	// Set up a mock store callback that checks the translated counters and
	// latency samples.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)

	integrationID := ulid.Make()
	backend.OnRecordToolUsage = func(gotID ulid.ULID, usage *models.Usage) error {
		require.Equal(t, integrationID, gotID)
		require.Equal(t, uint64(2), usage.Invocations)
		require.Equal(t, uint64(1), usage.Errors)
		require.Equal(t, int64(2), usage.Latency.N())
		require.Equal(t, time.Duration(1*time.Millisecond), usage.Latency.Minimum())
		require.Equal(t, time.Duration(2*time.Millisecond), usage.Latency.Maximum())
		require.Equal(t, int64(0), usage.TotalTokens.N())
		require.Equal(t, float64(0), usage.APICost.Mean())
		return nil
	}

	// Record one batch and assert the store receives exactly one update.
	runner := &Runner{gyro: &Gyro{db: st}}
	err = runner.RecordToolUsage(context.Background(), integrationID, horizon.ToolUsage{
		Invocations: 2,
		Errors:      1,
		Latencies:   []time.Duration{time.Millisecond, 2 * time.Millisecond},
	})

	require.NoError(t, err)
	backend.AssertCalls(t, storemock.RecordToolUsage, 1)
}

// scopeFactory captures provider-scope resolution requests for assertions.
type scopeFactory struct {
	scope    mcp.ProviderScope
	calls    int
	provider capabilities.Provider
}

// ResolveProvider records the requested scope without returning a provider.
func (f *scopeFactory) ResolveProvider(_ context.Context, scope mcp.ProviderScope) (capabilities.Provider, error) {
	f.scope = scope
	f.calls++
	return f.provider, nil
}
