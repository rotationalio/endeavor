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
		ID:           ulid.Make(),
		ProviderType: provider.ProviderTypeMock,
		APIType:      provider.APITypeMock,
		Credentials:  auth.NewNone(),
	}
	providerRow := storesuite.NewProvider()
	providerRow.ID = providerConfig.ID
	providerRow.ProviderType = provider.ProviderTypeMock
	providerRow.APIType = provider.APITypeMock
	require.NoError(s.T(), s.DBStore.CreateProvider(ctx, providerRow))
	providerConfig.ID = providerRow.ID
	for _, slug := range []string{"mock/default-1.0.0", "mock/default-0.9.0", "mock/staging-1.0.0", "mock/staging-0.9.0"} {
		model := storesuite.NewModel()
		model.Slug = slug
		model.ProviderID = ulid.NullULID{ULID: providerConfig.ID, Valid: true}
		model.APIType = provider.APITypeMock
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
	mock.OnGenerate = func(_ context.Context, req *provider.Request) (*provider.Response, error) {
		generateCalls++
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
	}{
		{
			name:          "GET implicit default environment latest",
			method:        http.MethodGet,
			path:          fmt.Sprintf("/api/%s/%s?context=%%7B%%22ping%%22:%%22pong%%22%%7D", agent.Slug, t.Slug),
			expectedModel: "mock/default-1.0.0",
		},
		{
			name:          "GET explicit default environment and version",
			method:        http.MethodGet,
			path:          fmt.Sprintf("/api/%s/%s/%s/0.9.0?context=%%7B%%22ping%%22:%%22pong%%22%%7D", defaultEnvironment.Slug, agent.Slug, t.Slug),
			expectedModel: "mock/default-0.9.0",
		},
		{
			name:          "GET explicit default environment latest",
			method:        http.MethodGet,
			path:          fmt.Sprintf("/api/%s/%s/%s?context=%%7B%%22ping%%22:%%22pong%%22%%7D", defaultEnvironment.Slug, agent.Slug, t.Slug),
			expectedModel: "mock/default-1.0.0",
		},
		{
			name:          "GET default environment version",
			method:        http.MethodGet,
			path:          fmt.Sprintf("/api/%s/%s/0.9.0?context=%%7B%%22ping%%22:%%22pong%%22%%7D", agent.Slug, t.Slug),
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
	}

	// Send each request through the server's real HTTP handler and verify that
	// release selection and response serialization match the requested route.
	for i, test := range tests {
		s.Run(test.name, func() {
			var body any
			if test.method == http.MethodPost {
				body = map[string]any{"ping": "pong"}
			}
			rec := s.Request(test.method, test.path, body)

			require.Equal(s.T(), i+1, generateCalls, "mock inference call count")
			require.Equal(s.T(), http.StatusOK, rec.Code, rec.Body.String())
			var response task.Output
			s.DecodeJSON(rec, &response)
			require.Equal(s.T(), test.expectedModel, response.Output)
		})
	}
}

// newHTTPRelease builds a deployed release with a serialized Horizon task snapshot.
func newHTTPRelease(tb testing.TB, taskID, environmentID ulid.ULID, version semver.Version, modelSlug string, providerConfig *provider.Config) *models.Release {
	tb.Helper()
	snapshot, err := json.Marshal(&task.Task{
		Slug:     "http-release-task",
		Model:    task.Model{Slug: modelSlug},
		Input:    &schema.Input{Modality: modality.Text},
		Output:   &schema.Output{},
		Prompts:  templates.Templates{{Index: 0, Role: prompts.RoleUser, Content: "{{ .context.ping }}", Renderer: render.Go}},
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

// Ensures that writeTaskResult correctly writes text and JSON results to the
// response.
func TestWriteTaskResult(t *testing.T) {
	t.Run("text", func(t *testing.T) {
		c, recorder, err := testExecuteContext(http.MethodPost, "/agent/task", "", nil)
		require.NoError(t, err)

		require.Nil(t, server.WriteTaskResultForTest(c, &task.Output{
			MimeType: mime.TextPlain,
			Output:   "hello",
		}))
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, "hello", recorder.Body.String())
	})

	t.Run("JSON", func(t *testing.T) {
		c, recorder, err := testExecuteContext(http.MethodPost, "/agent/task", "", nil)
		require.NoError(t, err)

		require.Nil(t, server.WriteTaskResultForTest(c, &task.Output{
			MimeType: mime.ApplicationJSON,
			Output:   map[string]any{"answer": 42},
		}))
		require.Equal(t, http.StatusOK, recorder.Code)
		require.JSONEq(t, `{"answer":42}`, recorder.Body.String())
	})
}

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
