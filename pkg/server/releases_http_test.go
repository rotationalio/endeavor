package server_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	bmock "go.rtnl.ai/endeavor/pkg/blobs/mock"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"

	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	providermock "go.rtnl.ai/horizon/provider/mock"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/horizon/schema"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
	"go.rtnl.ai/x/semver"
)

//=============================================================================
// Deployed Release HTTP Execution
//=============================================================================

// Verifies deployed releases execute through the mounted handler for supported
// environment and version path segments.
func (s *ServerTestSuite) TestExecuteReleaseHTTP() {
	// -------------------------------------------------------------------------
	// Seed current and older deployed releases in the default environment and
	// staging so latest-release lookup can be distinguished from version lookup.
	// -------------------------------------------------------------------------
	ctx := s.Context()
	t, err := s.DBStore.RetrieveTask(ctx, storesuite.TaskID)
	require.NoError(s.T(), err)
	agent, err := s.DBStore.RetrieveAgent(ctx, storesuite.AgentID)
	require.NoError(s.T(), err)
	defaultEnvironment, err := s.DBStore.RetrieveDefaultEnvironment(ctx)
	require.NoError(s.T(), err)

	staging := &models.Environment{
		Name: "Staging",
		Slug: "staging",
	}
	err = s.DBStore.CreateEnvironment(ctx, staging)
	require.NoError(s.T(), err)

	providerConfig := &provider.Config{
		ID:                ulid.Make(),
		ProviderType:      provider.ProviderTypeOpenAI,
		APIType:           provider.APITypeOpenAIChatCompletions,
		Credentials:       auth.NewAPIKey("test-key"),
		InferenceEndpoint: "https://api.openai.com/v1",
		CatalogEndpoint:   "https://api.openai.com/v1/models",
	}
	providerRow := storesuite.NewProvider()
	providerRow.ID = providerConfig.ID
	providerRow.ProviderType = provider.ProviderTypeOpenAI
	providerRow.APIType = provider.APITypeOpenAIChatCompletions
	require.NoError(s.T(), s.DBStore.CreateProvider(ctx, providerRow))
	providerConfig.ID = providerRow.ID
	for _, slug := range []string{"mock/default-1.0.0", "mock/default-0.9.0", "mock/staging-1.0.0", "mock/staging-0.9.0"} {
		model := storesuite.NewModel()
		model.Slug = slug
		model.ProviderID = ulid.NullULID{ULID: providerConfig.ID, Valid: true}
		model.APIType = provider.APITypeOpenAIChatCompletions
		require.NoError(s.T(), s.DBStore.CreateModel(ctx, model))
	}
	defaultRelease := newHTTPRelease(s.T(), t.ID, defaultEnvironment.ID, semver.MustParse("1.0.0"), "mock/default-1.0.0", providerConfig)
	defaultOlderRelease := newHTTPRelease(s.T(), t.ID, defaultEnvironment.ID, semver.MustParse("0.9.0"), "mock/default-0.9.0", providerConfig)
	stagingRelease := newHTTPRelease(s.T(), t.ID, staging.ID, semver.MustParse("1.0.0"), "mock/staging-1.0.0", providerConfig)
	stagingOlderRelease := newHTTPRelease(s.T(), t.ID, staging.ID, semver.MustParse("0.9.0"), "mock/staging-0.9.0", providerConfig)
	require.NoError(s.T(), s.DBStore.CreateRelease(ctx, defaultRelease))
	require.NoError(s.T(), s.DBStore.CreateRelease(ctx, defaultOlderRelease))
	require.NoError(s.T(), s.DBStore.CreateRelease(ctx, stagingRelease))
	require.NoError(s.T(), s.DBStore.CreateRelease(ctx, stagingOlderRelease))

	// Register a mock inference provider on the same Horizon instance used by the
	// mounted server handler, then hydrate its task routes from the stored snapshots.
	horizon, err := gyro.Horizon()
	require.NoError(s.T(), err)
	mock := providermock.New(providerConfig.ID)
	generateCalls := 0
	var expectedAttachment bool
	var inferenceErr error
	mock.OnGenerate = func(_ context.Context, req *provider.Request) (*provider.Response, error) {
		generateCalls++
		require.Len(s.T(), req.Input, 1)
		require.Equal(s.T(), "pong", req.Input[0].Content)
		if expectedAttachment {
			require.Len(s.T(), req.Attachments, 1)
			require.Equal(s.T(), "input.txt", req.Attachments[0].Filename)
			require.Equal(s.T(), []byte("attachment data"), req.Attachments[0].Data)
		} else {
			require.Empty(s.T(), req.Attachments)
		}
		if inferenceErr != nil {
			return nil, inferenceErr
		}
		return &provider.Response{
			Model:  req.Model,
			Usage:  provider.Usage{InputTokens: 2, OutputTokens: 1, TotalTokens: 3},
			Output: prompts.Prompts{{Role: prompts.RoleAssistant, Type: prompts.TypeMessage, Content: req.Model}},
		}, nil
	}
	_, err = horizon.GetOrCreateProvider(*providerConfig, mock)
	require.NoError(s.T(), err)
	require.NoError(s.T(), server.LoadHorizonRoutesForTest(ctx, s.Srv))

	// -------------------------------------------------------------------------
	// Exercise every combination of optional environment and version segments.
	// GET carries context in the query string; POST carries it in the body.
	// -------------------------------------------------------------------------
	tests := []struct {
		name          string
		method        string
		path          string
		expectedModel string
		multipart     bool
	}{
		{
			name:          "GET implicit default environment latest",
			method:        http.MethodGet,
			path:          fmt.Sprintf("/api/%s/%s?context=pong", agent.Slug, t.Slug),
			expectedModel: "mock/default-1.0.0",
		},
		{
			name:          "GET explicit default environment and version",
			method:        http.MethodGet,
			path:          fmt.Sprintf("/api/%s/%s/%s/0.9.0?context=pong", defaultEnvironment.Slug, agent.Slug, t.Slug),
			expectedModel: "mock/default-0.9.0",
		},
		{
			name:          "GET explicit default environment latest",
			method:        http.MethodGet,
			path:          fmt.Sprintf("/api/%s/%s/%s?context=pong", defaultEnvironment.Slug, agent.Slug, t.Slug),
			expectedModel: "mock/default-1.0.0",
		},
		{
			name:          "GET default environment version",
			method:        http.MethodGet,
			path:          fmt.Sprintf("/api/%s/%s/0.9.0?context=pong", agent.Slug, t.Slug),
			expectedModel: "mock/default-0.9.0",
		},
		{
			name:          "POST default environment latest",
			method:        http.MethodPost,
			path:          fmt.Sprintf("/api/%s/%s", agent.Slug, t.Slug),
			expectedModel: "mock/default-1.0.0",
		},
		{
			name:          "POST default environment version",
			method:        http.MethodPost,
			path:          fmt.Sprintf("/api/%s/%s/0.9.0", agent.Slug, t.Slug),
			expectedModel: "mock/default-0.9.0",
		},
		{
			name:          "POST staging environment latest",
			method:        http.MethodPost,
			path:          fmt.Sprintf("/api/%s/%s/%s", staging.Slug, agent.Slug, t.Slug),
			expectedModel: "mock/staging-1.0.0",
		},
		{
			name:          "POST staging environment and version",
			method:        http.MethodPost,
			path:          fmt.Sprintf("/api/%s/%s/%s/0.9.0", staging.Slug, agent.Slug, t.Slug),
			expectedModel: "mock/staging-0.9.0",
		},
		{
			name:          "POST multipart with attachment",
			method:        http.MethodPost,
			path:          fmt.Sprintf("/api/%s/%s", agent.Slug, t.Slug),
			expectedModel: "mock/default-1.0.0",
			multipart:     true,
		},
	}

	// Send each request through the server's real HTTP handler and verify that
	// release selection and response serialization match the requested route.
	for i, test := range tests {
		s.Run(test.name, func() {
			expectedAttachment = test.multipart
			var rec *httptest.ResponseRecorder
			if test.multipart {
				var body bytes.Buffer
				writer := multipart.NewWriter(&body)
				require.NoError(s.T(), writer.WriteField("context", `{"context":"pong"}`))
				part, err := writer.CreateFormFile("file", "input.txt")
				require.NoError(s.T(), err)
				_, err = part.Write([]byte("attachment data"))
				require.NoError(s.T(), err)
				require.NoError(s.T(), writer.Close())
				rec = s.RequestRaw(test.method, test.path, writer.FormDataContentType(), body.Bytes(), true)
			} else {
				var body any
				if test.method == http.MethodPost {
					body = map[string]any{"context": map[string]any{"context": "pong"}}
				}
				rec = s.Request(test.method, test.path, body)
			}

			require.Equal(s.T(), http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(s.T(), i+1, generateCalls, "mock inference call count")
			require.Equal(s.T(), "application/json", rec.Header().Get("Content-Type"))
			var response task.Output
			s.DecodeJSON(rec, &response)
			require.Equal(s.T(), test.expectedModel, response.Output)
			require.Equal(s.T(), int64(3), response.Usage.TotalTokens)
		})
	}

	// Handler errors must not leak provider diagnostics, and failed inference is
	// still persisted once with its original error for operational diagnosis.
	expectedAttachment = false
	inferenceErr = errors.New("private provider diagnostic")
	rec := s.Request(http.MethodPost, fmt.Sprintf("/api/%s/%s", agent.Slug, t.Slug), map[string]any{"context": map[string]any{"context": "pong"}})
	require.Equal(s.T(), http.StatusInternalServerError, rec.Code)
	require.NotContains(s.T(), rec.Body.String(), inferenceErr.Error())
	require.Equal(s.T(), len(tests)+1, generateCalls)

	// Successful runs and the failed run are attributed to release snapshots,
	// never to their source experiment; the default latest release ran four times.
	generations, err := s.DBStore.ListGenerationsForRelease(ctx, defaultRelease.ID, &filter.Filter{})
	require.NoError(s.T(), err)
	require.Len(s.T(), generations, 5)
	failures := 0
	for _, generation := range generations {
		require.False(s.T(), generation.ExperimentID.Valid)
		require.True(s.T(), generation.Title.Valid)
		require.Equal(s.T(), "http-release-task", generation.Title.String)
		if generation.Error.Valid {
			failures++
			require.Contains(s.T(), generation.Error.String, inferenceErr.Error())
		} else {
			require.Equal(s.T(), "mock/default-1.0.0", generation.OutputText.String)
			require.Equal(s.T(), int64(3), generation.TotalTokens.Int64)
		}
	}
	require.Equal(s.T(), 1, failures)
}

//=============================================================================
// Release Execution Handler Unit Tests
//=============================================================================

// Route registration must not depend on the optional Compass task loader.
func TestTaskRoutesAlwaysRegistered(t *testing.T) {
	s, err := server.NewHorizonRouteTestServer()
	require.NoError(t, err)

	routes := map[string]bool{}
	for _, route := range s.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	require.True(t, routes["GET /api/*horizonPath"])
	require.True(t, routes["POST /api/*horizonPath"])
}

// Ensures that storeMultipartFile correctly parses a multipart file and returns a media object.
func TestStoreMultipartFile(t *testing.T) {
	t.Run("POST file", func(t *testing.T) {
		st, _, err := store.OpenMock("mock:///")
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, st.Close()) })

		fileData := []byte(`{"answer":42}`)

		b := bmock.New()
		b.OnPut = func(ctx context.Context, src io.Reader) (uri string, err error) {
			var data []byte
			if data, err = io.ReadAll(src); err != nil {
				return "", err
			}

			if !bytes.Equal(data, fileData) {
				return "", errors.New("file data mismatch on mock put")
			}

			return "mock:///file.json", nil
		}

		ctx := context.Background()
		s := server.NewHandlerTestServer(st, b)
		files := map[string][]byte{
			"file": fileData,
		}
		c, _, err := testExecuteContext(http.MethodPost, "/agent/task", "", files)
		require.NoError(t, err)

		media, herr := server.StoreMultipartFileForTest(ctx, s, c.Request.MultipartForm.File["file"][0])
		require.Nil(t, herr)
		require.NotEmpty(t, media.URI)
		require.NotEmpty(t, media.Checksum)
		require.Equal(t, int64(len(fileData)), media.FileSize)
		require.Equal(t, mime.TextPlain, media.ContentType)
	})
}

// newHTTPRelease builds a deployed release with a serialized Horizon task snapshot.
func newHTTPRelease(tb testing.TB, taskID, environmentID ulid.ULID, version semver.Version, modelSlug string, providerConfig *provider.Config) *models.Release {
	tb.Helper()
	snapshot, err := json.Marshal(&task.Task{
		Slug:     "http-release-task",
		Model:    task.Model{Slug: modelSlug},
		Input:    &schema.Input{Modality: modality.Text | modality.Document},
		Output:   &schema.Output{Modality: modality.Text},
		Prompts:  templates.Templates{{Index: 0, Role: prompts.RoleUser, Content: "{{ .context }}", Renderer: render.Go}},
		Provider: providerConfig,
	})
	require.NoError(tb, err)
	return &models.Release{
		TaskID:        taskID,
		ExperimentID:  ulid.NullULID{ULID: storesuite.ExperimentID, Valid: true},
		EnvironmentID: environmentID,
		Version:       version,
		DeployedOn:    sql.NullTime{Time: time.Now(), Valid: true},
		Horizon:       fields.JSONB(snapshot),
	}
}

// testExecuteContext creates a parsed request for testing multipart blob storage.
func testExecuteContext(method, target, body string, files map[string][]byte) (*gin.Context, *httptest.ResponseRecorder, error) {
	var (
		request *http.Request
		err     error
	)

	gin.SetMode(gin.TestMode)
	if len(files) > 0 {
		buffer := &bytes.Buffer{}
		writer := multipart.NewWriter(buffer)
		for name, data := range files {
			var part io.Writer
			if part, err = writer.CreateFormFile(name, name); err != nil {
				return nil, nil, err
			}

			if _, err = io.Copy(part, bytes.NewReader(data)); err != nil {
				return nil, nil, err
			}
		}
		if err = writer.Close(); err != nil {
			return nil, nil, err
		}

		request = httptest.NewRequest(method, target, buffer)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		if err = request.ParseMultipartForm(1024); err != nil {
			return nil, nil, err
		}
	} else if body != "" {
		request = httptest.NewRequest(method, target, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
	}

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = request
	c.Params = gin.Params{{Key: "horizonPath", Value: strings.TrimPrefix(target, "/")}}
	return c, recorder, nil
}
