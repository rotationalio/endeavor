package server

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// Route registration must not depend on the optional Compass task loader.
func TestTaskRoutesAlwaysRegistered(t *testing.T) {
	router := gin.New()
	s := &Server{
		router:       router,
		authenticate: func(c *gin.Context) { c.Next() },
	}

	require.NoError(t, s.registerHorizonRoutes())

	routes := map[string]bool{}
	for _, route := range router.Routes() {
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

	c, _ := testExecuteContext(http.MethodGet, "/agent/task", "")
	s := &Server{store: st}
	herr := s.ExecuteRelease(context.Background(), c)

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
		return &models.Task{AgentID: agentID}, nil
	}
	backend.OnRetrieveDefaultEnvironment = func() (*models.Environment, error) {
		environment := &models.Environment{IsDefault: true}
		environment.ID = environmentID
		return environment, nil
	}
	backend.OnLatestRelease = func(sql.NamedArg, ulid.ULID) (*models.Release, error) {
		return nil, tidal.ErrNotFound
	}

	c, _ := testExecuteContext(http.MethodGet, "/agent/task", "")
	herr := (&Server{store: st}).ExecuteRelease(context.Background(), c)

	require.Error(t, herr)
	require.Equal(t, http.StatusNotFound, herr.Status)
}

// Ensures that decodeTaskInput correctly decodes JSON context from a POST request
// or a GET request with URL-encoded JSON context.
func TestDecodeTaskInput(t *testing.T) {
	t.Run("POST JSON context", func(t *testing.T) {
		c, _ := testExecuteContext(http.MethodPost, "/agent/task", `{"answer":42}`)

		input, herr := decodeTaskInput(c)

		require.Nil(t, herr)
		require.Equal(t, float64(42), input.Context["answer"])
	})

	t.Run("GET URL encoded JSON context", func(t *testing.T) {
		c, _ := testExecuteContext(http.MethodGet, "/agent/task?context=%7B%22answer%22%3A42%7D", "")

		input, herr := decodeTaskInput(c)

		require.Nil(t, herr)
		require.Equal(t, float64(42), input.Context["answer"])
	})

	t.Run("invalid JSON", func(t *testing.T) {
		c, _ := testExecuteContext(http.MethodPost, "/agent/task", `{`)

		_, herr := decodeTaskInput(c)

		require.Error(t, herr)
		require.Equal(t, http.StatusBadRequest, herr.Status)
	})
}

// Ensures that writeTaskResult correctly writes text and JSON results to the
// response.
func TestWriteTaskResult(t *testing.T) {
	t.Run("text", func(t *testing.T) {
		c, recorder := testExecuteContext(http.MethodPost, "/agent/task", "")

		require.Nil(t, writeTaskResult(c, &horizon.Result{
			MimeType: media.TextPlain,
			Output:   "hello",
		}))
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, "hello", recorder.Body.String())
	})

	t.Run("JSON", func(t *testing.T) {
		c, recorder := testExecuteContext(http.MethodPost, "/agent/task", "")

		require.Nil(t, writeTaskResult(c, &horizon.Result{
			MimeType: media.ApplicationJSON,
			Output:   map[string]any{"answer": 42},
		}))
		require.Equal(t, http.StatusOK, recorder.Code)
		require.JSONEq(t, `{"answer":42}`, recorder.Body.String())
	})
}

// testExecuteContext executes the given HTTP method and target path with the given
// body, returning a test Gin context and HTTP response recorder.
func testExecuteContext(method, target, body string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = request
	c.Params = gin.Params{{Key: "horizonPath", Value: strings.TrimPrefix(target, "/")}}
	return c, recorder
}
