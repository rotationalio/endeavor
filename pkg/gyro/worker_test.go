package gyro_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
	blobmock "go.rtnl.ai/endeavor/pkg/blobs/mock"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	endeavorconfig "go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/enum"
	endeavorerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	providermock "go.rtnl.ai/horizon/provider/mock"
	"go.rtnl.ai/radish"
	radishmodels "go.rtnl.ai/radish/models"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//============================================================================
// Experiment Generation Test
//============================================================================

// TestMockProviderGeneration executes two experiment test cases through the worker
// using Horizon's mock provider, then verifies their generations and final status.
func (s *experimentGenerationSuite) TestMockProviderGeneration() {
	ctx := s.Context()

	// SetupTest has already registered a mock with known output and usage totals.
	// Create two cases so we can check both per-run persistence and aggregation.
	// The second case ensures the first completion does not end the experiment early.
	experiment, testCaseVersionIDs := s.createExperimentWithTestCases(ctx, 2)

	// Run one worker task per test case without starting a background worker.
	for i, versionID := range testCaseVersionIDs {
		s.Require().NoError(gyro.RunExperimentGeneratorForTest(ctx, s.Gyro, int64(i+1), 1, gyro.ExperimentGeneration{
			ExperimentID:      experiment.ID,
			TestCaseVersionID: versionID,
		}))

		// Each successful run must persist both the association state and its
		// generated output.
		association, err := s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, versionID)
		s.Require().NoError(err)
		s.Require().Equal(status.Succeeded, association.Status)
		s.Require().True(association.GenerationID.Valid)

		generation, err := s.Store.RetrieveGeneration(ctx, association.GenerationID.ULID)
		s.Require().NoError(err)
		s.Require().Equal("mock completion", generation.OutputText.String)
		s.Require().Equal(experiment.ID, generation.ExperimentID.ULID)
		s.Require().Equal(association.TestCase.Title, generation.Title.String)

		// Persist the actual execution input, including the empty-context fallback
		// used when a test case has no stored context.
		input, err := association.TestCaseVersion.Horizon()
		s.Require().NoError(err)
		var storedContext prompts.Context
		s.Require().NoError(generation.Context.UnmarshalTo(&storedContext))
		s.Require().Equal(input.Context, storedContext)

		expectedModel := fmt.Sprintf(`{"slug":%q,"parameters":{"temperature":0.1}}`, association.Experiment.Model.Slug)
		s.Require().JSONEq(expectedModel, string(generation.Model.JSONB))
		s.Require().False(generation.Error.Valid)
		s.Require().NotZero(generation.Started)
		s.Require().True(generation.Latency.Valid)
		s.Require().Equal(int64(1), generation.Invocations.Int64)
		s.Require().Equal(int64(3), generation.InputTokens.Int64)
		s.Require().Equal(int64(4), generation.OutputTokens.Int64)
		s.Require().Equal(int64(7), generation.TotalTokens.Int64)
		s.Require().Equal(0.25, generation.APICost.Float64)

		// The stored transcript should contain both the rendered request and answer.
		var transcript prompts.Prompts
		s.Require().NoError(generation.Prompt.UnmarshalTo(&transcript))
		s.Require().Len(transcript, 2)
		s.Require().Equal(prompts.RoleUser, transcript[0].Role)
		s.Require().Equal(prompts.RoleAssistant, transcript[1].Role)
		s.Require().Equal("mock completion", transcript[1].Content)

		// A remaining pending case must keep the experiment active after the first
		// worker succeeds; only the final success can transition it to review.
		if i == 0 {
			experiment, err = s.Store.RetrieveExperiment(ctx, experiment.ID)
			s.Require().NoError(err)
			s.Require().Equal(enum.ExperimentStatusActive, experiment.Status)
		}
	}

	// Once both cases succeed, the experiment should move into review.
	experiment, err := s.Store.RetrieveExperiment(ctx, experiment.ID)
	s.Require().NoError(err)
	s.Require().Equal(enum.ExperimentStatusReview, experiment.Status)
	s.Mock.AssertCalled(s.T(), providermock.Generate, 2)

	// Both runs must be charged to this experiment and its selected model/provider.
	model, err := s.Store.RetrieveModel(ctx, experiment.ModelID.ULID)
	s.Require().NoError(err)
	providerRow, err := s.Store.RetrieveProvider(ctx, s.Provider.ID)
	s.Require().NoError(err)
	for _, usageID := range []ulid.NullULID{experiment.UsageID, model.UsageID, providerRow.UsageID} {
		s.Require().True(usageID.Valid)
		usage, err := s.Store.RetrieveUsage(ctx, usageID.ULID)
		s.Require().NoError(err)
		s.Require().Equal(uint64(2), usage.Invocations)
		s.Require().Zero(usage.Errors)
		s.Require().Equal(int64(6), usage.InputTokens.Total())
		s.Require().Equal(int64(8), usage.OutputTokens.Total())
		s.Require().Equal(int64(14), usage.TotalTokens.Total())
		s.Require().Equal(0.5, usage.APICost.Total())
	}
}

// TestDuplicateGenerationTaskIsIgnored verifies a duplicate Radish task cannot
// take ownership of a completed test case or invoke the provider a second time.
func (s *experimentGenerationSuite) TestDuplicateGenerationTaskIsIgnored() {
	ctx := s.Context()

	// Stage 1: configure a successful mock provider and create one executable
	// association for two distinct generation task IDs to contend over.

	experiment, testCaseVersionIDs := s.createExperimentWithTestCases(ctx, 1)
	task := gyro.ExperimentGeneration{
		ExperimentID:      experiment.ID,
		TestCaseVersionID: testCaseVersionIDs[0],
	}

	// Stage 2: the first task claims the association and persists its generation.
	s.Require().NoError(gyro.RunExperimentGeneratorForTest(ctx, s.Gyro, 101, 1, task))
	association, err := s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, testCaseVersionIDs[0])
	s.Require().NoError(err)
	s.Require().Equal(int64(101), association.RadishID.Int64)
	s.Require().True(association.GenerationID.Valid)
	generationID := association.GenerationID.ULID

	// Stage 3: a second task for the same association is a no-op. It must not
	// replace the original owner or create another provider generation.
	s.Require().NoError(gyro.RunExperimentGeneratorForTest(ctx, s.Gyro, 102, 1, task))
	association, err = s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, testCaseVersionIDs[0])
	s.Require().NoError(err)
	s.Require().Equal(int64(101), association.RadishID.Int64)
	s.Require().Equal(generationID, association.GenerationID.ULID)
}

// TestMockProviderRetryPreservesRunningState verifies a retryable provider error does
// not prematurely mark an experiment test case as failed.
func (s *experimentGenerationSuite) TestMockProviderRetryPreservesRunningState() {
	s.Mock.OnGenerate = func(context.Context, *provider.Request) (*provider.Response, error) {
		return nil, errors.New("mock provider failed")
	}
	ctx := s.Context()

	// Stage 1: execute the first attempt of a one-case experiment. Radish will retry
	// attempts below maxTaskAttempts, so the association must remain running.
	experiment, testCaseVersionIDs := s.createExperimentWithTestCases(ctx, 1)
	err := gyro.RunExperimentGeneratorForTest(ctx, s.Gyro, 1, 1, gyro.ExperimentGeneration{
		ExperimentID:      experiment.ID,
		TestCaseVersionID: testCaseVersionIDs[0],
	})
	s.Require().Error(err)

	// Stage 2: verify no terminal state is persisted while a retry is still possible.
	association, err := s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, testCaseVersionIDs[0])
	s.Require().NoError(err)
	s.Require().Equal(status.Running, association.Status)
	s.Require().False(association.GenerationID.Valid)

	experiment, err = s.Store.RetrieveExperiment(ctx, experiment.ID)
	s.Require().NoError(err)
	s.Require().Equal(enum.ExperimentStatusActive, experiment.Status)
}

// TestMockProviderTerminalFailure verifies the final failed attempt persists the
// generation error and transitions the parent experiment to error.
func (s *experimentGenerationSuite) TestMockProviderTerminalFailure() {
	s.Mock.OnGenerate = func(context.Context, *provider.Request) (*provider.Response, error) {
		return nil, errors.New("mock provider failed")
	}
	ctx := s.Context()

	// Stage 1: execute the final permitted attempt so the worker must finalize the
	// test case and reconcile its parent experiment.
	experiment, testCaseVersionIDs := s.createExperimentWithTestCases(ctx, 1)
	err := gyro.RunExperimentGeneratorForTest(ctx, s.Gyro, 1, 3, gyro.ExperimentGeneration{
		ExperimentID:      experiment.ID,
		TestCaseVersionID: testCaseVersionIDs[0],
	})
	s.Require().Error(err)

	// Stage 2: the failed generation is linked to the association and the experiment
	// cannot remain active after all of its work has failed.
	association, err := s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, testCaseVersionIDs[0])
	s.Require().NoError(err)
	s.Require().Equal(status.Failed, association.Status)
	s.Require().True(association.GenerationID.Valid)

	generation, err := s.Store.RetrieveGeneration(ctx, association.GenerationID.ULID)
	s.Require().NoError(err)
	s.Require().True(generation.Error.Valid)
	s.Require().Contains(generation.Error.String, "mock provider failed")
	s.Require().False(generation.OutputText.Valid)
	s.Require().Equal(int64(1), generation.Invocations.Int64)
	s.Require().Contains(string(generation.Model.JSONB), association.Experiment.Model.Slug)

	experiment, err = s.Store.RetrieveExperiment(ctx, experiment.ID)
	s.Require().NoError(err)
	s.Require().Equal(enum.ExperimentStatusError, experiment.Status)
}

// A provider lookup failure must still produce an error generation, even though
// experiment preparation now happens before Horizon.Run instead of in the runner.
func (s *experimentGenerationSuite) TestProviderPreparationFailurePersistsGeneration() {
	ctx := s.Context()
	experiment, versionIDs := s.createExperimentWithTestCases(ctx, 1)

	// Select a real provider with no credential. The configured default mock must
	// not be used as a fallback for this model-specific provider.
	p := storesuite.NewProvider()
	p.ProviderType = provider.ProviderTypeMock
	p.APIType = provider.APITypeMock
	s.Require().NoError(s.Store.CreateProvider(ctx, p))

	// A model's provider association is immutable, so create a model on the
	// credential-less provider and select it for this experiment.
	model := storesuite.NewModel()
	model.ProviderID = ulid.NullULID{ULID: p.ID, Valid: true}
	s.Require().NoError(s.Store.CreateModel(ctx, model))
	experiment.ModelID = ulid.NullULID{ULID: model.ID, Valid: true}
	s.Require().NoError(s.Store.UpdateExperiment(ctx, experiment))

	association, err := s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, versionIDs[0])
	s.Require().NoError(err)
	generation, execErr := s.Gyro.ExecuteExperiment(ctx, association)
	s.Require().ErrorIs(execErr, endeavorerrors.ErrNoDefaultProviderCredential)
	s.Require().ErrorContains(execErr, "credential")
	s.Require().NotNil(generation)
	s.Require().NotZero(generation.ID)

	// Check the committed row, not just the value returned by ExecuteExperiment.
	stored, err := s.Store.RetrieveGeneration(ctx, generation.ID)
	s.Require().NoError(err)
	s.Require().Equal(execErr.Error(), stored.Error.String)
	s.Require().Equal(experiment.ID, stored.ExperimentID.ULID)
	s.Require().Contains(string(stored.Model.JSONB), model.Slug)
	s.Require().True(stored.Invocations.Valid)
	s.Require().Zero(stored.Invocations.Int64)
	s.Mock.AssertNotCalled(s.T(), providermock.Generate)
}

// TestMissingModelExecution verifies incomplete experiment dependencies return a
// defined error rather than reaching the provider or panicking.
func (s *experimentGenerationSuite) TestMissingModelExecution() {
	ctx := s.Context()

	// Persisted experiments require a model, so exercise the execution guard with
	// the incomplete association shape that a corrupted or manually assembled input
	// would provide.
	generation, err := gyro.ExecuteExperimentForTest(ctx, s.Store, &models.ExperimentTestCase{
		Experiment: &models.Experiment{},
	})
	s.Require().ErrorIs(err, endeavorerrors.ErrCannotExecuteExperiment)
	s.Require().Nil(generation)
}

// TestExecuteExperimentAttachments checks the complete attachment path: create a
// media grant, let Horizon download it, and verify the provider receives its bytes.
func (s *experimentGenerationSuite) TestExecuteExperimentAttachments() {
	// Stage 1: provide the file bytes without an external blob service. The local
	// HTTP endpoint still redeems a real one-use grant through the application store.
	blobs := blobmock.New()
	blobs.OnClose = func() error { return nil }
	blobs.OnGet = func(context.Context, string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(`{"attachment":"test"}`)), nil
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		result, err := mediaserve.Open(req.Context(), req.URL.Query().Get("token"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer result.ReadCloser.Close()
		w.Header().Set("Content-Type", result.ContentType)
		_, _ = io.Copy(w, result.ReadCloser)
	}))
	defer server.Close()
	mediaserve.Init(server.URL, s.Store, blobs)

	// Stage 2: inspect the request after Horizon has downloaded the attachment.
	// Seeing the bytes here proves more than checking that an input URL was set.
	s.Mock.OnGenerate = func(_ context.Context, req *provider.Request) (*provider.Response, error) {
		s.Require().Len(req.Attachments, 1)
		s.Require().Equal(`{"attachment":"test"}`, string(req.Attachments[0].Data))
		s.Require().Contains(req.Attachments[0].URL, server.URL+mediaserve.RedeemURLPath)
		return &provider.Response{Model: req.Model, Output: prompts.Prompts{
			{Role: prompts.RoleAssistant, Type: prompts.TypeMessage, Content: "attachment summary"},
		}}, nil
	}

	// Stage 3: create a normal experiment/testcase association and add one stored
	// media record to its loaded input. The helper selects the suite's mock provider.
	ctx := s.Context()
	experiment, versionIDs := s.createExperimentWithTestCases(ctx, 1)
	association, err := s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, versionIDs[0])
	s.Require().NoError(err)

	media := storesuite.NewMedia()
	media.ContentType = "application/json"
	s.Require().NoError(s.Store.CreateMedia(ctx, media))

	association.TestCaseVersion.Context = fields.NullJSONB{
		JSONB: fields.JSONB(`{"context": "experiment input"}`),
		Valid: true,
	}
	association.TestCaseVersion.Attachments = []*models.Media{media}

	// Stage 4: execution issues the grant and downloads the attachment before
	// invoking the provider callback above. The completion must also be persisted.
	generation, err := s.Gyro.ExecuteExperiment(ctx, association)
	s.Require().NoError(err)
	s.Require().Equal("attachment summary", generation.OutputText.String)
	s.Mock.AssertCalled(s.T(), providermock.Generate, 1)

	// Stage 5: verify the generation links the original media record as input.
	// This confirms generation persistence records the association without
	// replacing the test-case media with a newly created media row.
	saved, err := s.Store.RetrieveGeneration(ctx, generation.ID)
	s.Require().NoError(err)
	s.Require().Len(saved.InputAttachments, 1)
	s.Require().Equal(media.ID, saved.InputAttachments[0].ID)
}

// Finalization failures stop retries, retaining any generation already committed.
func (s *experimentGenerationSuite) TestFinalizationFailuresStopWorkerRetries() {
	for _, test := range []struct {
		name      string
		table     string
		operation string
		persisted bool
	}{
		{name: "generation insert fails", table: "generations", operation: "INSERT"},
		{name: "usage update fails", table: "usage", operation: "UPDATE", persisted: true},
	} {
		s.Run(test.name, func() {
			ctx := s.Context()
			experiment, versions := s.createExperimentWithTestCases(ctx, 1)
			db, err := s.Store.SQLDB()
			s.Require().NoError(err)

			// Fail the real write, not inference or an earlier preparation step.
			_, err = db.ExecContext(ctx, fmt.Sprintf("CREATE TRIGGER fail_finalization BEFORE %s ON %s BEGIN SELECT RAISE(ABORT, 'finalization write failed'); END", test.operation, test.table))
			s.Require().NoError(err)
			defer func() {
				_, err := db.ExecContext(ctx, "DROP TRIGGER fail_finalization")
				s.Require().NoError(err)
			}()

			gyro.SetForTest(s.T(), s.Gyro)
			info := &radish.TaskInfo[*gyro.ExperimentGeneration]{
				TaskMeta: &radishmodels.TaskMeta{ID: 301, Attempts: 1},
				Task:     &gyro.ExperimentGeneration{ExperimentID: experiment.ID, TestCaseVersionID: versions[0]},
			}
			worker := &gyro.ExperimentGenerator{}
			err = worker.Do(ctx, info)
			s.Require().ErrorContains(err, "finalization write failed")
			s.Require().False(worker.Retry(info).Retry)

			// A failed accounting transaction must not discard a committed answer.
			association, err := s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, versions[0])
			s.Require().NoError(err)
			s.Require().Equal(test.persisted, association.GenerationID.Valid)
			if test.persisted {
				s.Require().Equal(status.Succeeded, association.Status)
				generation, err := s.Store.RetrieveGeneration(ctx, association.GenerationID.ULID)
				s.Require().NoError(err)
				s.Require().Equal("mock completion", generation.OutputText.String)
				s.Require().False(generation.Error.Valid)
			} else {
				s.Require().Equal(status.Failed, association.Status)
			}
		})
	}
}

//============================================================================
// Test Suite
//============================================================================

// experimentGenerationSuite provides a migrated SQLite store, test configuration,
// and initialized Coffer for exercising an experiment generation end to end.
type experimentGenerationSuite struct {
	tsuite.DatabaseSuite
	Store    *store.Store
	Cfg      endeavorconfig.Config
	Gyro     *gyro.Gyro
	Mock     *providermock.MockProvider
	Provider *models.Provider
}

// TestExperimentGenerator runs the generation workflow against SQLite only. The
// Horizon provider itself is mocked, so this test requires no network access.
func TestExperimentGenerator(t *testing.T) {
	opts := conftest.SuiteDefaults()
	opts.Providers = []string{conftest.ProviderSQLite}
	conftest.RunSuites(t, opts, func(provider string) suite.TestingSuite {
		s := &experimentGenerationSuite{}
		conftest.ConfigureSuite(t, &s.DatabaseSuite, provider)
		return s
	})
}

// SetupSuite creates the schema-managed application store once for this suite.
func (s *experimentGenerationSuite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()
	s.Cfg = conftest.PrepareTestConfig(s.T(), &s.DatabaseSuite, conftest.TestConfigOptions{})

	// Open the production store wrapper over the suite's migrated SQLite database.
	dsn := s.DSN()
	var err error
	s.Store, err = store.Open((&dsn).String())
	s.Require().NoError(err)

	// Match the suite's single-connection SQLite pool on the application wrapper
	// too. Inference can overlap while SQLite serializes accounting transactions.
	db, err := s.Store.SQLDB()
	s.Require().NoError(err)
	db.SetMaxOpenConns(1)
}

// SetupTest resets fixture data and initializes global dependencies used by Gyro.
func (s *experimentGenerationSuite) SetupTest() {
	s.DatabaseSuite.SetupTest()

	// Seed the task, model, and test-case reference rows used below, then initialize
	// Coffer so Gyro can load the default provider's credential.
	conftest.SetupSuiteData(s.T(), &s.DatabaseSuite, s.Store, s.Cfg, conftest.SuiteDefaults())
	s.Require().NoError(coffer.Init(context.Background(), s.Store, s.Cfg.Coffer))
	var err error
	s.Gyro, err = gyro.NewForTest(s.Store)
	s.Require().NoError(err)
	s.Provider = s.createProvider(s.Context())
	conf := &provider.Config{ID: s.Provider.ID}
	err = s.Store.WithReadOnly(s.Context(), func(tx *store.Txn) error {
		return gyro.ResolveProvider(s.Context(), tx, conf)
	})
	s.Require().NoError(err)
	s.Mock = providermock.New(conf.ID)
	s.Mock.OnGenerate = func(_ context.Context, req *provider.Request) (*provider.Response, error) {
		return &provider.Response{
			Model: req.Model,
			Usage: provider.Usage{InputTokens: 3, OutputTokens: 4, TotalTokens: 7, APICost: 0.25},
			Output: prompts.Prompts{
				{Role: prompts.RoleAssistant, Type: prompts.TypeMessage, Content: "mock completion"},
			},
		}, nil
	}
	_, err = s.Gyro.HorizonForTest().GetOrCreateProvider(*conf, s.Mock)
	s.Require().NoError(err)
}

// TearDownSuite closes the production store before the suite drops its database.
func (s *experimentGenerationSuite) TearDownSuite() {
	if s.Store != nil {
		_ = s.Store.Close()
		s.Store = nil
	}
	s.DatabaseSuite.TearDownSuite()
}

//============================================================================
// Test Helpers
//============================================================================

// createExperimentWithTestCases creates a Ready experiment and associates count test
// case versions.
func (s *experimentGenerationSuite) createExperimentWithTestCases(ctx context.Context, count int) (*models.Experiment, []ulid.ULID) {
	s.Require().Positive(count)

	model := storesuite.NewModel()
	model.APIType = provider.APITypeUnknown
	model.Endpoint.Valid = false
	model.ProviderID = ulid.NullULID{ULID: s.Provider.ID, Valid: true}
	s.Require().NoError(s.Store.CreateModel(ctx, model))
	experiment := storesuite.NewExperiment()
	experiment.ModelID = ulid.NullULID{ULID: model.ID, Valid: true}
	experiment.Status = enum.ExperimentStatusReady
	experiment.Prompts = fields.NullJSONB{
		JSONB: fields.JSONB(`[{"index":0,"role":"user","content":"{{ .context }}","renderer":"go"}]`),
		Valid: true,
	}
	s.Require().NoError(s.Store.CreateExperiment(ctx, experiment))

	// Reuse the fixture's first version, then create later versions on the same
	// test case so the helper supports any requested number of associations.
	versionIDs := make([]ulid.ULID, 0, count)
	for i := 0; i < count; i++ {
		var versionID ulid.ULID
		if i == 0 {
			versionID = storesuite.TestCaseVersionID
		} else {
			version := storesuite.NewTestCaseVersion()
			version.Version = i + 1
			s.Require().NoError(s.Store.CreateTestCaseVersion(ctx, version))
			versionID = version.ID
		}

		s.Require().NoError(s.Store.CreateExperimentTestCase(ctx, &models.ExperimentTestCase{
			ExperimentID:      experiment.ID,
			TestCaseVersionID: versionID,
			Status:            status.Pending,
		}))
		versionIDs = append(versionIDs, versionID)
	}

	return experiment, versionIDs
}

// createProvider stores an OpenAI provider with a Coffer-backed credential.
// Only the inference client is mocked; persisted configuration stays realistic.
func (s *experimentGenerationSuite) createProvider(ctx context.Context) *models.Provider {
	p := storesuite.NewProvider()
	p.ProviderType = provider.ProviderTypeOpenAI
	p.APIType = provider.APITypeOpenAIResponses // Responses is the primary supported API implementation for Endeavor
	p.Endpoint = "https://mock.example/inference"
	p.CatalogURL = "https://mock.example/catalog"
	s.Require().NoError(s.Store.CreateProvider(ctx, p))
	s.Require().NoError(s.Store.SetDefaultProvider(ctx, p.ID))

	secretID, err := credentials.Store(ctx, coffer.ProviderCredentialsNamespace, credentials.APIKey("test-key"))
	s.Require().NoError(err)
	s.Require().NoError(s.Store.CreateProviderCredential(ctx, &models.ProviderCredential{
		ProviderID: p.ID,
		SecretID:   secretID,
		Name:       "Default",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  true,
	}))
	return p
}
