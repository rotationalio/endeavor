package server_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// TestReleaseLifecycle exercises successful operations and route-refresh
// failures for each release lifecycle handler. For each case, the release
// should be rolled back in the database to the original state, excepting the
// deletion failure test, because we cannot rollback deletions effectively.
func TestReleaseLifecycle(t *testing.T) {
	tests := []struct {
		name string
		run  func(*testing.T, *releaseLifecycleFixture)
	}{
		{
			name: "CreateRelease_success",
			run: func(t *testing.T, f *releaseLifecycleFixture) {
				status, err := f.create(t, false)
				require.NoError(t, err)
				require.Equal(t, http.StatusCreated, status)
				require.NotNil(t, f.release)
				require.True(t, f.release.DeployedOn.Valid)
				require.False(t, f.release.RetiredOn.Valid)
				requireLifecycleRoutes(t, "1.0.0", true)
			},
		},
		{
			name: "CreateRelease_failure",
			run: func(t *testing.T, f *releaseLifecycleFixture) {
				f.failRouteRefresh = true
				_, err := f.create(t, false)
				require.Error(t, err)
				require.NotNil(t, f.release)
				require.False(t, f.release.DeployedOn.Valid)
				require.False(t, f.release.RetiredOn.Valid)
				requireLifecycleRoutes(t, "1.0.0", false)
			},
		},
		{
			name: "CreateTaskRelease_success",
			run: func(t *testing.T, f *releaseLifecycleFixture) {
				status, err := f.create(t, true)
				require.NoError(t, err)
				require.Equal(t, http.StatusCreated, status)
				require.NotNil(t, f.release)
				require.True(t, f.release.DeployedOn.Valid)
				require.False(t, f.release.RetiredOn.Valid)
				requireLifecycleRoutes(t, "1.0.0", true)
			},
		},
		{
			name: "CreateTaskRelease_failure",
			run: func(t *testing.T, f *releaseLifecycleFixture) {
				f.failRouteRefresh = true
				_, err := f.create(t, true)
				require.Error(t, err)
				require.NotNil(t, f.release)
				require.False(t, f.release.DeployedOn.Valid)
				require.False(t, f.release.RetiredOn.Valid)
				requireLifecycleRoutes(t, "1.0.0", false)
			},
		},
		{
			name: "DeployRelease_success",
			run: func(t *testing.T, f *releaseLifecycleFixture) {
				f.seedRelease(false, false)
				status, err := f.releaseAction(http.MethodPost, f.handler.DeployRelease)
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, status)
				require.True(t, f.release.DeployedOn.Valid)
				require.False(t, f.release.RetiredOn.Valid)
				requireLifecycleRoutes(t, "1.0.0", true)
			},
		},
		{
			name: "DeployRelease_failure",
			run: func(t *testing.T, f *releaseLifecycleFixture) {
				f.seedRelease(true, true)
				f.loadRoutes(t)
				f.failRouteRefresh = true
				_, err := f.releaseAction(http.MethodPost, f.handler.DeployRelease)
				require.Error(t, err)
				require.True(t, f.release.DeployedOn.Valid)
				require.True(t, f.release.RetiredOn.Valid)
				requireLifecycleRoutes(t, "1.0.0", false)
			},
		},
		{
			name: "RetireRelease_success",
			run: func(t *testing.T, f *releaseLifecycleFixture) {
				f.seedRelease(true, false)
				f.loadRoutes(t)
				status, err := f.releaseAction(http.MethodPost, f.handler.RetireRelease)
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, status)
				require.True(t, f.release.DeployedOn.Valid)
				require.True(t, f.release.RetiredOn.Valid)
				requireLifecycleRoutes(t, "1.0.0", false)
			},
		},
		{
			name: "RetireRelease_failure",
			run: func(t *testing.T, f *releaseLifecycleFixture) {
				f.seedRelease(true, false)
				f.loadRoutes(t)
				f.failRouteRefresh = true
				_, err := f.releaseAction(http.MethodPost, f.handler.RetireRelease)
				require.Error(t, err)
				require.True(t, f.release.DeployedOn.Valid)
				require.False(t, f.release.RetiredOn.Valid)
				requireLifecycleRoutes(t, "1.0.0", true)
			},
		},
		{
			name: "DeleteRelease_success",
			run: func(t *testing.T, f *releaseLifecycleFixture) {
				f.seedRelease(true, false)
				f.loadRoutes(t)
				status, err := f.releaseAction(http.MethodDelete, f.handler.DeleteRelease)
				require.NoError(t, err)
				require.Equal(t, http.StatusNoContent, status)
				require.Nil(t, f.release)
				requireLifecycleRoutes(t, "1.0.0", false)
			},
		},
		{
			name: "DeleteRelease_failure",
			run: func(t *testing.T, f *releaseLifecycleFixture) {
				f.seedRelease(true, false)
				f.loadRoutes(t)
				f.failRouteRefresh = true
				_, err := f.releaseAction(http.MethodDelete, f.handler.DeleteRelease)
				require.Error(t, err)
				require.Nil(t, f.release)
				requireLifecycleRoutes(t, "1.0.0", true)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.run(t, newReleaseLifecycleFixture(t))
		})
	}
}

// Verifies both creation endpoints retain the missing resource's specific error
// message.
func TestReleaseCreateLookupErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail func(*mock.Store)
	}{
		{"task", func(backend *mock.Store) {
			backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) { return ulid.Zero, errors.ErrNotFound }
		}},
		{"experiment", func(backend *mock.Store) {
			backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) { return nil, errors.ErrNotFound }
		}},
		{"environment", func(backend *mock.Store) {
			backend.OnEnvironmentExists = func(sql.NamedArg) (ulid.ULID, error) { return ulid.Zero, errors.ErrNotFound }
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Reuse the lifecycle setup, failing only the selected resource lookup.
			f := newReleaseLifecycleFixture(t)
			tc.fail(f.backend)

			for _, taskScoped := range []bool{false, true} {
				_, err := f.create(t, taskScoped)

				herr, ok := errors.AsType[*errors.HTTPError](err)
				require.True(t, ok)
				require.Equal(t, http.StatusNotFound, herr.Status)
				require.Equal(t, api.Reply{Success: false, Error: tc.name + " not found"}, herr.Reply)
			}
		})
	}
}

// Verifies an invalid stored snapshot remains a deployment failure, not a
// request error.
func TestDeployReleaseInvalidSnapshot(t *testing.T) {
	f := newReleaseLifecycleFixture(t)
	f.seedRelease(false, false)
	f.release.Horizon = fields.JSONB(`{invalid JSON`)

	_, err := f.releaseAction(http.MethodPost, f.handler.DeployRelease)

	herr, ok := errors.AsType[*errors.HTTPError](err)
	require.True(t, ok)
	require.Equal(t, http.StatusInternalServerError, herr.Status)
	require.Equal(t, api.Reply{Success: false, Error: "could not deploy release"}, herr.Reply)
}

// releaseLifecycleFixture provides an isolated mock store and runtime registry
// for one release lifecycle case.
type releaseLifecycleFixture struct {
	backend          *mock.Store
	handler          *server.Server
	taskID           ulid.ULID
	experimentID     ulid.ULID
	environmentID    ulid.ULID
	task             *models.Task
	experiment       *models.Experiment
	environment      *models.Environment
	release          *models.Release
	failRouteRefresh bool
}

// newReleaseLifecycleFixture builds a mock store and initialized runtime for a
// single isolated lifecycle case.
func newReleaseLifecycleFixture(t *testing.T) *releaseLifecycleFixture {
	t.Helper()
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	f := &releaseLifecycleFixture{
		backend:       backend,
		taskID:        ulid.Make(),
		experimentID:  ulid.Make(),
		environmentID: ulid.Make(),
	}
	agent := &models.Agent{Slug: "agent"}
	agent.ID = ulid.Make()
	f.task = &models.Task{AgentID: agent.ID, Slug: "task", Agent: agent}
	f.task.ID = f.taskID
	f.experiment = &models.Experiment{
		Task:  f.task,
		Model: &models.Model{Slug: "provider/model"},
	}
	f.experiment.ID = f.experimentID
	f.environment = &models.Environment{Slug: "production"}
	f.environment.ID = f.environmentID

	backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) { return f.taskID, nil }
	backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) { return f.experiment, nil }
	backend.OnEnvironmentExists = func(sql.NamedArg) (ulid.ULID, error) { return f.environmentID, nil }
	backend.OnCreateRelease = func(release *models.Release) error {
		release.ID = ulid.Make()
		release.Task = f.task
		release.Environment = f.environment
		f.release = release
		return nil
	}
	backend.OnUpdateRelease = func(*models.Release) error { return nil }
	backend.OnDeleteRelease = func(ulid.ULID) (sql.Result, error) {
		f.release = nil
		return nil, nil
	}
	backend.OnListReleases = func(filter.ListFilter) (tidal.Cursor[*models.Release], error) {
		if f.failRouteRefresh {
			return nil, errors.New("forced route refresh failure")
		}
		if f.release == nil {
			return &releaseListCursor{}, nil
		}
		return &releaseListCursor{releases: []*models.Release{f.release}}, nil
	}
	backend.OnRetrieveRelease = func(id ulid.ULID) (*models.Release, error) {
		if f.release != nil && id == f.release.ID {
			return f.release, nil
		}
		return nil, errors.ErrNotFound
	}

	blobs, err := blobs.Open(blobs.Config{URI: "mock:///"})
	require.NoError(t, err)

	previousEnvironment := endpoints.DefaultHorizonEnv()
	endpoints.SetDefaultHorizonEnv("production")
	t.Cleanup(func() { endpoints.SetDefaultHorizonEnv(previousEnvironment) })
	conftest.InstallDaikon(t, config.MockDaikonConfig(), false, nil)
	require.NoError(t, gyro.Init(st, blobs, gyro.MCPDependencies{}))
	t.Cleanup(gyro.Shutdown)
	f.handler = server.NewHandlerTestServer(st, nil)
	return f
}

// seedRelease adds a release fixture with the requested deployment timestamps.
func (f *releaseLifecycleFixture) seedRelease(deployed, retired bool) {
	release := &models.Release{
		TaskID:        f.taskID,
		EnvironmentID: f.environmentID,
		Version:       semver.MustParse("1.0.0"),
		Horizon:       fields.JSONB(`{"slug":"task","model":{"slug":"provider/model"}}`),
		Task:          f.task,
		Environment:   f.environment,
	}
	release.ID = ulid.Make()
	if deployed {
		release.DeployedOn = sql.NullTime{Time: time.Now(), Valid: true}
	}
	if retired {
		release.RetiredOn = sql.NullTime{Time: time.Now(), Valid: true}
	}
	f.release = release
}

// loadRoutes initializes the runtime registry from the fixture's current store state.
func (f *releaseLifecycleFixture) loadRoutes(t *testing.T) {
	t.Helper()
	err := endpoints.WithBaseURL("https://example.com/api", func() error {
		return server.LoadHorizonRoutesForTest(context.Background(), f.handler)
	})
	require.NoError(t, err)
}

// create invokes either the general or task-scoped release creation handler.
func (f *releaseLifecycleFixture) create(t *testing.T, taskScoped bool) (int, error) {
	t.Helper()
	method, path, body := http.MethodPost, "/v2/releases", `{"task_id":"task","experiment_id":"experiment","environments":["production"],"version":"1.0.0"}`
	params := gin.Params(nil)
	if taskScoped {
		path = "/v2/tasks/task/releases"
		body = `{"experiment_id":"experiment","environments":["production"],"version":"1.0.0"}`
		params = gin.Params{{Key: "id", Value: "task"}}
	}
	ctx, rec := lifecycleContext(method, path, body, params)
	ctx.Request.Header.Set("Content-Type", "application/json")
	var handlerErr *errors.HTTPError
	err := endpoints.WithBaseURL("https://example.com/api", func() error {
		if taskScoped {
			handlerErr = f.handler.CreateTaskRelease(context.Background(), ctx)
		} else {
			handlerErr = f.handler.CreateRelease(context.Background(), ctx)
		}
		if handlerErr != nil {
			return handlerErr
		}
		return nil
	})
	return rec.Code, err
}

// releaseAction invokes a release lifecycle handler for the fixture release.
func (f *releaseLifecycleFixture) releaseAction(method string, handler func(context.Context, *gin.Context) *errors.HTTPError) (int, error) {
	if f.release == nil {
		return 0, errors.ErrNotFound
	}
	id := f.release.ID.String()
	ctx, rec := lifecycleContext(method, "/v2/releases/"+id, "", gin.Params{{Key: "id", Value: id}})
	var handlerErr *errors.HTTPError
	err := endpoints.WithBaseURL("https://example.com/api", func() error {
		handlerErr = handler(context.Background(), ctx)
		if handlerErr != nil {
			return handlerErr
		}
		return nil
	})
	return rec.Code, err
}

// lifecycleContext builds a Gin context and recorder for direct handler tests.
func lifecycleContext(method, path, body string, params gin.Params) (*gin.Context, *httptest.ResponseRecorder) {
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(method, path, strings.NewReader(body))
	ctx.Params = params
	return ctx, rec
}

// requireLifecycleRoutes asserts that both versioned and latest aliases match
// the expected registration state.
func requireLifecycleRoutes(t *testing.T, version string, registered bool) {
	t.Helper()
	for _, route := range []string{"agent/task/" + version, "agent/task"} {
		require.Equal(t, registered, gyro.IsRouteRegistered(route), route)
	}
}
