package gyro_test

import (
	"context"
	stderrors "errors"
	"io"
	"testing"

	"github.com/stretchr/testify/suite"
	blobmock "go.rtnl.ai/endeavor/pkg/blobs/mock"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/compass"
	endeavorconfig "go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/enum"
	endeavorerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	clientconfig "go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	hmedia "go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/mock"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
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

	// Stage 1: configure and prime the default mock provider before the worker
	// resolves it through Gyro's normal database and Coffer path.
	provider := s.createMockProvider(ctx)
	inference := s.createMockInference(provider)
	inference.OnGenerate = func(_ context.Context, request *horizon.Request) (*horizon.Response, error) {
		s.Require().Equal("fixture-model", request.Model)
		return &horizon.Response{
			Model: "fixture-model",
			Output: []horizon.Output{{
				Role:    horizon.RoleAssistant,
				Content: "mock completion",
			}},
		}, nil
	}

	// Stage 2: create an executable experiment with two associated test cases.
	// The second case ensures the first completion does not end the experiment early.
	experiment, testCaseVersionIDs := s.createExperimentWithTestCases(ctx, 2)

	// Stage 3: run one worker task per associated test case. The test-only helper
	// initializes Gyro without registering a Daikon worker.
	for i, versionID := range testCaseVersionIDs {
		s.Require().NoError(gyro.RunExperimentGeneratorForTest(ctx, s.Store, int64(i+1), 1, gyro.ExperimentGeneration{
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

		// A remaining pending case must keep the experiment active after the first
		// worker succeeds; only the final success can transition it to review.
		if i == 0 {
			experiment, err = s.Store.RetrieveExperiment(ctx, experiment.ID)
			s.Require().NoError(err)
			s.Require().Equal(enum.ExperimentStatusActive, experiment.Status)
		}
	}

	// Stage 4: assert the mock handled every request and all successful test cases
	// moved the experiment into the review phase.
	inference.AssertCalled(s.T(), mock.Generate, len(testCaseVersionIDs))
	experiment, err := s.Store.RetrieveExperiment(ctx, experiment.ID)
	s.Require().NoError(err)
	s.Require().Equal(enum.ExperimentStatusReview, experiment.Status)
}

// TestDuplicateGenerationTaskIsIgnored verifies a duplicate Radish task cannot
// take ownership of a completed test case or invoke the provider a second time.
func (s *experimentGenerationSuite) TestDuplicateGenerationTaskIsIgnored() {
	ctx := s.Context()

	// Stage 1: configure a successful mock provider and create one executable
	// association for two distinct generation task IDs to contend over.
	provider := s.createMockProvider(ctx)
	inference := s.createMockInference(provider)
	inference.OnGenerate = func(context.Context, *horizon.Request) (*horizon.Response, error) {
		return &horizon.Response{
			Model: "fixture-model",
			Output: []horizon.Output{{
				Role:    horizon.RoleAssistant,
				Content: "claimed completion",
			}},
		}, nil
	}

	experiment, testCaseVersionIDs := s.createExperimentWithTestCases(ctx, 1)
	task := gyro.ExperimentGeneration{
		ExperimentID:      experiment.ID,
		TestCaseVersionID: testCaseVersionIDs[0],
	}

	// Stage 2: the first task claims the association and persists its generation.
	s.Require().NoError(gyro.RunExperimentGeneratorForTest(ctx, s.Store, 101, 1, task))
	association, err := s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, testCaseVersionIDs[0])
	s.Require().NoError(err)
	s.Require().Equal(int64(101), association.RadishID.Int64)
	s.Require().True(association.GenerationID.Valid)
	generationID := association.GenerationID.ULID

	// Stage 3: a second task for the same association is a no-op. It must not
	// replace the original owner or create another provider generation.
	s.Require().NoError(gyro.RunExperimentGeneratorForTest(ctx, s.Store, 102, 1, task))
	association, err = s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, testCaseVersionIDs[0])
	s.Require().NoError(err)
	s.Require().Equal(int64(101), association.RadishID.Int64)
	s.Require().Equal(generationID, association.GenerationID.ULID)
	inference.AssertCalled(s.T(), mock.Generate, 1)
}

func (s *experimentGenerationSuite) TestCompassImageGenerationPersistsMedia() {
	ctx := s.Context()
	provider := s.createMockProvider(ctx)
	inference := s.createMockInference(provider)

	const dataURL = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
	inference.OnGenerate = func(_ context.Context, request *horizon.Request) (*horizon.Response, error) {
		s.Require().Equal("fixture-model", request.Model)
		s.Require().Contains(request.Input[len(request.Input)-1].Content, "a warehouse aisle")
		return &horizon.Response{
			Model: "fixture-model",
			Attachments: []*horizon.Attachment{{
				MimeType: hmedia.ImagePNG,
				Filename: "image-0.png",
				URL:      dataURL,
			}},
		}, nil
	}

	blobStore := blobmock.New()
	blobStore.OnPut = func(_ context.Context, src io.Reader) (string, error) {
		data, err := io.ReadAll(src)
		s.Require().NoError(err)
		s.Require().NotEmpty(data)
		return "file://compass-image.png", nil
	}

	imageTask := &horizon.Task{
		Slug: "image-generation",
		Modalities: &horizon.Modalities{
			Input:   modality.Text,
			Output:  modality.Image,
			Context: hmedia.ApplicationJSON,
		},
		Output: &horizon.Schema{Name: "image-generation", MimeType: hmedia.ImagePNG},
		Model:  horizon.Model{Slug: "fixture-model"},
		Prompts: horizon.Prompts{{
			Index:    0,
			Role:     horizon.RoleUser,
			Renderer: render.Go,
			Template: "{{ .prompt }}",
		}},
	}

	err := gyro.RunImageGeneratorForTest(ctx, s.Store, blobStore, imageTask, 1, 1, gyro.CompassImageGeneration{
		TestCaseVersionID: storesuite.TestCaseVersionID,
		Request: compass.GenerateImageRequest{
			Domain: "logistics",
			Name:   "Warehouse photo",
			Prompt: "a warehouse aisle",
		},
	})
	s.Require().NoError(err)

	attachments, err := s.Store.ListTestCaseAttachments(ctx, filter.Where("test_case_version_id", filter.Eq, storesuite.TestCaseVersionID))
	s.Require().NoError(err)
	s.Require().Len(attachments, 1)

	mediaRow, err := s.Store.RetrieveMedia(ctx, attachments[0].MediaID)
	s.Require().NoError(err)
	s.Require().Equal("image-0.png", mediaRow.Name)
	s.Require().Equal("file://compass-image.png", mediaRow.URI)
	s.Require().Equal(hmedia.ImagePNG, mediaRow.ContentType)
	s.Require().Equal("fixture-model", mediaRow.GeneratedBy.String)
	inference.AssertCalled(s.T(), mock.Generate, 1)
}

// TestMockProviderRetryPreservesRunningState verifies a retryable provider error does
// not prematurely mark an experiment test case as failed.
func (s *experimentGenerationSuite) TestMockProviderRetryPreservesRunningState() {
	ctx := s.Context()
	provider := s.createMockProvider(ctx)
	inference := s.createMockInference(provider)
	inference.OnGenerate = func(context.Context, *horizon.Request) (*horizon.Response, error) {
		return nil, stderrors.New("mock provider is temporarily unavailable")
	}

	// Stage 1: execute the first attempt of a one-case experiment. Radish will retry
	// attempts below maxTaskAttempts, so the association must remain running.
	experiment, testCaseVersionIDs := s.createExperimentWithTestCases(ctx, 1)
	err := gyro.RunExperimentGeneratorForTest(ctx, s.Store, 1, 1, gyro.ExperimentGeneration{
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
	ctx := s.Context()
	provider := s.createMockProvider(ctx)
	inference := s.createMockInference(provider)
	inference.OnGenerate = func(context.Context, *horizon.Request) (*horizon.Response, error) {
		return nil, stderrors.New("mock provider rejected generation")
	}

	// Stage 1: execute the final permitted attempt so the worker must finalize the
	// test case and reconcile its parent experiment.
	experiment, testCaseVersionIDs := s.createExperimentWithTestCases(ctx, 1)
	err := gyro.RunExperimentGeneratorForTest(ctx, s.Store, 1, 3, gyro.ExperimentGeneration{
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

	experiment, err = s.Store.RetrieveExperiment(ctx, experiment.ID)
	s.Require().NoError(err)
	s.Require().Equal(enum.ExperimentStatusError, experiment.Status)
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

//============================================================================
// Test Suite
//============================================================================

// experimentGenerationSuite provides a migrated SQLite store, test configuration,
// and initialized Coffer for exercising an experiment generation end to end.
type experimentGenerationSuite struct {
	tsuite.DatabaseSuite
	Store *store.Store
	Cfg   endeavorconfig.Config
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
}

// SetupTest resets fixture data and initializes global dependencies used by Gyro.
func (s *experimentGenerationSuite) SetupTest() {
	s.DatabaseSuite.SetupTest()

	// Seed the task, model, and test-case reference rows used below, then initialize
	// Coffer so Gyro can load the default provider's credential.
	conftest.SetupSuiteData(s.T(), &s.DatabaseSuite, s.Store, s.Cfg, conftest.SuiteDefaults())
	s.Require().NoError(coffer.Init(context.Background(), s.Store, s.Cfg.Coffer))

	// Provider clients and Gyro are package singletons; isolate each test from their
	// cached state so callback configuration cannot leak to another test.
	s.T().Cleanup(func() { client.ResetProviderCacheForTest(s.T()) })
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

	experiment := storesuite.NewExperiment()
	experiment.Status = enum.ExperimentStatusReady
	experiment.Prompts = fields.NullJSONB{
		JSONB: fields.JSONB(`[{"index":0,"role":"user","template":"{{ .context }}","renderer":"go"}]`),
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

// createMockProvider stores a mock provider as the default provider and gives it a
// default Coffer-backed credential, matching the normal Gyro provider lookup path.
func (s *experimentGenerationSuite) createMockProvider(ctx context.Context) *models.Provider {
	provider := storesuite.NewProvider()
	provider.ProviderType = types.ProviderTypeMock
	provider.APIType = types.APITypeMock
	provider.Endpoint = "https://mock.example/inference"
	provider.CatalogURL = "https://mock.example/catalog"
	s.Require().NoError(s.Store.CreateProvider(ctx, provider))
	s.Require().NoError(s.Store.SetDefaultProvider(ctx, provider.ID))

	secretID, err := credentials.Store(ctx, coffer.ProviderCredentialsNamespace, credentials.APIKey("test-key"))
	s.Require().NoError(err)
	s.Require().NoError(s.Store.CreateProviderCredential(ctx, &models.ProviderCredential{
		ProviderID: provider.ID,
		SecretID:   secretID,
		Name:       "Default",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  true,
	}))
	return provider
}

// createMockInference primes the provider cache with the stored provider configuration and
// returns its mock inference backend so the test can define the model response.
func (s *experimentGenerationSuite) createMockInference(provider *models.Provider) *mock.MockInference {
	ctx := s.Context()
	credential, err := s.Store.RetrieveDefaultProviderCredential(ctx, provider.ID)
	s.Require().NoError(err)

	secret, err := credentials.Load(ctx, coffer.ProviderCredentialsNamespace, credential.SecretID)
	s.Require().NoError(err)

	// Gyro constructs this same configuration when it resolves the default provider;
	// matching it here makes both paths share the configured cached mock client.
	p, err := client.NewProvider(clientconfig.Provider{
		ID:                provider.ID,
		APIType:           provider.APIType,
		InferenceEndpoint: provider.Endpoint,
		ProviderType:      provider.ProviderType,
		CatalogEndpoint:   provider.CatalogURL,
		ImagesEndpoint:    provider.ImagesURL,
		Credentials:       secret,
	})
	s.Require().NoError(err)
	return client.MockInferenceForTest(s.T(), p)
}
