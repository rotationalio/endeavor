package server_test

import (
	"bytes"
	"context"
	"database/sql"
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
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	hmedia "go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

//=============================================================================
// Deployed Release HTTP Execution
//=============================================================================

// TestExecuteReleaseHTTP verifies that deployed releases can be reached through
// the production router for every supported combination of environment and
// version path segments.
func (s *ServerTestSuite) TestExecuteReleaseHTTP() {
	// -------------------------------------------------------------------------
	// Seed current and older deployed releases in the default environment and
	// staging so latest-release lookup can be distinguished from version lookup.
	// -------------------------------------------------------------------------
	ctx := s.Context()
	task, err := s.DBStore.RetrieveTask(ctx, storesuite.TaskID)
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

	defaultRelease := newHTTPRelease(task.ID, defaultEnvironment.ID, semver.MustParse("1.0.0"))
	defaultOlderRelease := newHTTPRelease(task.ID, defaultEnvironment.ID, semver.MustParse("0.9.0"))
	stagingRelease := newHTTPRelease(task.ID, staging.ID, semver.MustParse("1.0.0"))
	stagingOlderRelease := newHTTPRelease(task.ID, staging.ID, semver.MustParse("0.9.0"))
	require.NoError(s.T(), s.DBStore.CreateRelease(ctx, defaultRelease))
	require.NoError(s.T(), s.DBStore.CreateRelease(ctx, defaultOlderRelease))
	require.NoError(s.T(), s.DBStore.CreateRelease(ctx, stagingRelease))
	require.NoError(s.T(), s.DBStore.CreateRelease(ctx, stagingOlderRelease))

	// -------------------------------------------------------------------------
	// Replace Gyro only at the execution boundary. The existing Gyro tests cover
	// inference and persistence; this test focuses on HTTP routing and payloads.
	// -------------------------------------------------------------------------
	server.SetReleaseExecutor(s.Srv, func(ctx context.Context, input *horizon.Input, release *models.Release) (*horizon.Result, error) {
		require.Equal(s.T(), "pong", input.Context["ping"])
		require.NotEmpty(s.T(), gyro.GenerationTitle(ctx), "release generation title should be the request ID")
		return &horizon.Result{
			MimeType: media.ApplicationJSON,
			Output: map[string]any{
				"environment_id": release.EnvironmentID.String(),
				"version":        release.Version.String(),
			},
		}, nil
	})
	s.T().Cleanup(func() { server.SetReleaseExecutor(s.Srv, nil) })

	// -------------------------------------------------------------------------
	// Exercise every combination of optional environment and version segments.
	// GET carries context in the query string; POST carries it in the body.
	// -------------------------------------------------------------------------
	tests := []struct {
		name            string
		method          string
		path            string
		environmentID   string
		expectedVersion string
	}{
		{
			name:            "GET implicit default environment latest",
			method:          http.MethodGet,
			path:            fmt.Sprintf("/api/%s/%s?context=%%7B%%22ping%%22:%%22pong%%22%%7D", agent.Slug, task.Slug),
			environmentID:   defaultEnvironment.ID.String(),
			expectedVersion: "1.0.0",
		},
		{
			name:            "GET explicit default environment and version",
			method:          http.MethodGet,
			path:            fmt.Sprintf("/api/%s/%s/%s/0.9.0?context=%%7B%%22ping%%22:%%22pong%%22%%7D", defaultEnvironment.Slug, agent.Slug, task.Slug),
			environmentID:   defaultEnvironment.ID.String(),
			expectedVersion: "0.9.0",
		},
		{
			name:            "GET explicit default environment latest",
			method:          http.MethodGet,
			path:            fmt.Sprintf("/api/%s/%s/%s?context=%%7B%%22ping%%22:%%22pong%%22%%7D", defaultEnvironment.Slug, agent.Slug, task.Slug),
			environmentID:   defaultEnvironment.ID.String(),
			expectedVersion: "1.0.0",
		},
		{
			name:            "GET default environment version",
			method:          http.MethodGet,
			path:            fmt.Sprintf("/api/%s/%s/0.9.0?context=%%7B%%22ping%%22:%%22pong%%22%%7D", agent.Slug, task.Slug),
			environmentID:   defaultEnvironment.ID.String(),
			expectedVersion: "0.9.0",
		},
		{
			name:            "POST default environment latest",
			method:          http.MethodPost,
			path:            fmt.Sprintf("/api/%s/%s", agent.Slug, task.Slug),
			environmentID:   defaultEnvironment.ID.String(),
			expectedVersion: "1.0.0",
		},
		{
			name:            "POST default environment version",
			method:          http.MethodPost,
			path:            fmt.Sprintf("/api/%s/%s/0.9.0", agent.Slug, task.Slug),
			environmentID:   defaultEnvironment.ID.String(),
			expectedVersion: "0.9.0",
		},
		{
			name:            "POST staging environment latest",
			method:          http.MethodPost,
			path:            fmt.Sprintf("/api/%s/%s/%s", staging.Slug, agent.Slug, task.Slug),
			environmentID:   staging.ID.String(),
			expectedVersion: "1.0.0",
		},
		{
			name:            "POST staging environment and version",
			method:          http.MethodPost,
			path:            fmt.Sprintf("/api/%s/%s/%s/0.9.0", staging.Slug, agent.Slug, task.Slug),
			environmentID:   staging.ID.String(),
			expectedVersion: "0.9.0",
		},
	}

	// Send each request through the server's real HTTP handler and verify that
	// release selection and response serialization match the requested route.
	for _, test := range tests {
		s.Run(test.name, func() {
			var body any
			if test.method == http.MethodPost {
				body = map[string]any{"ping": "pong"}
			}
			rec := s.Request(test.method, test.path, body)

			require.Equal(s.T(), http.StatusOK, rec.Code, rec.Body.String())
			var response map[string]string
			s.DecodeJSON(rec, &response)
			require.Equal(s.T(), test.environmentID, response["environment_id"])
			require.Equal(s.T(), test.expectedVersion, response["version"])
		})
	}
}

func newHTTPRelease(taskID, environmentID ulid.ULID, version semver.Version) *models.Release {
	return &models.Release{
		TaskID:        taskID,
		ExperimentID:  ulid.NullULID{ULID: storesuite.ExperimentID, Valid: true},
		EnvironmentID: environmentID,
		Version:       version,
		DeployedOn:    sql.NullTime{Time: time.Now(), Valid: true},
		Horizon:       fields.JSONB(`{"slug":"http-release-task","version":"1.0.0","modalities":{"input":"text","output":"text","context":"application/json"}}`),
	}
}

//=============================================================================
// Release Execution Handler Unit Tests
//=============================================================================

// Route registration must not depend on the optional Compass task loader.
func TestTaskRoutesAlwaysRegistered(t *testing.T) {
	s := server.NewHorizonRouteTestServer()
	require.NoError(t, server.RegisterHorizonRoutes(s))

	routes := map[string]bool{}
	for _, route := range s.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	require.True(t, routes["GET /api/*horizonPath"])
	require.True(t, routes["POST /api/*horizonPath"])
}

// A missing agent should be translated into the standard API not-found error
// before input decoding or Gyro execution is attempted.
func TestExecuteTaskLookupFailure(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	backend.OnAgentExists = func(sql.NamedArg) (ulid.ULID, error) {
		return ulid.Zero, tidal.ErrNotFound
	}

	c, _, err := testExecuteContext(http.MethodGet, "/agent/task", "", nil)
	require.NoError(t, err)
	herr := server.NewHandlerTestServer(st, nil).ExecuteRelease(context.Background(), c)

	require.Error(t, herr)
	require.Equal(t, http.StatusNotFound, herr.Status)
}

// A valid task path with no deployed release should remain a not-found
// response and must not attempt to decode input or execute Gyro.
func TestExecuteTaskMissingRelease(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	agentID := ulid.Make()
	taskID := ulid.Make()
	environmentID := ulid.Make()
	backend.OnAgentExists = func(sql.NamedArg) (ulid.ULID, error) {
		return agentID, nil
	}
	backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) {
		return taskID, nil
	}
	backend.OnRetrieveTask = func(sql.NamedArg) (*models.Task, error) {
		return &models.Task{
			AgentID: agentID,
			Agent:   &models.Agent{BaseModel: tidal.BaseModel{ID: agentID}},
			Info:    &models.TaskInfo{},
		}, nil
	}
	backend.OnRetrieveDefaultEnvironment = func() (*models.Environment, error) {
		environment := &models.Environment{IsDefault: true}
		environment.ID = environmentID
		return environment, nil
	}
	backend.OnLatestRelease = func(sql.NamedArg, ulid.ULID) (*models.Release, error) {
		return nil, tidal.ErrNotFound
	}

	c, _, err := testExecuteContext(http.MethodGet, "/agent/task", "", nil)
	require.NoError(t, err)
	herr := server.NewHandlerTestServer(st, nil).ExecuteRelease(context.Background(), c)

	require.Error(t, herr)
	require.Equal(t, http.StatusNotFound, herr.Status)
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
		require.Equal(t, hmedia.TextPlain, media.ContentType)
		require.Equal(t, media.Modality, media.ContentType.Modality())
	})
}

// Ensures that writeTaskResult correctly writes text and JSON results to the
// response.
func TestWriteTaskResult(t *testing.T) {
	t.Run("text", func(t *testing.T) {
		c, recorder, err := testExecuteContext(http.MethodPost, "/agent/task", "", nil)
		require.NoError(t, err)

		require.Nil(t, server.WriteTaskResultForTest(c, &horizon.Result{
			MimeType: media.TextPlain,
			Output:   "hello",
		}))
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, "hello", recorder.Body.String())
	})

	t.Run("JSON", func(t *testing.T) {
		c, recorder, err := testExecuteContext(http.MethodPost, "/agent/task", "", nil)
		require.NoError(t, err)

		require.Nil(t, server.WriteTaskResultForTest(c, &horizon.Result{
			MimeType: media.ApplicationJSON,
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
