package server_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	tstore "go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

//=============================================================================
// Horizon Archive
//=============================================================================

// Ensures that the release horizon options endpoint applies the release filters
// correctly.
func TestListReleaseHorizonOptionsAppliesReleaseFilters(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	var received filter.ListFilter
	backend.OnListReleases = func(f filter.ListFilter) (tidal.Cursor[*models.Release], error) {
		received = f
		return tstore.Empty[*models.Release](nil), nil
	}

	query := url.Values{
		"task_id":         []string{ulid.Make().String()},
		"experiment_id":   []string{ulid.Make().String()},
		"environment_id":  []string{ulid.Make().String()},
		"version_min":     []string{"1.2.0"},
		"version_max":     []string{"2.0.0"},
		"created_after":   []string{"2026-01-01T00:00:00Z"},
		"modified_before": []string{"2026-02-01T00:00:00Z"},
		"deployed_after":  []string{"2026-03-01T00:00:00Z"},
		"retired_before":  []string{"2026-04-01T00:00:00Z"},
	}
	req := httptest.NewRequest(http.MethodGet, "/v2/releases/horizon/export?"+query.Encode(), nil)
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	ctx, engine := gin.CreateTestContext(rec)
	engine.HTMLRender = testHTMLRender{}
	ctx.Request = req

	herr := server.NewHandlerTestServer(st, nil).ListReleaseHorizonOptions(context.Background(), ctx)

	require.Nil(t, herr)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, received.Clause(), "task_id IN")
	require.Contains(t, received.Clause(), "experiment_id IN")
	require.Contains(t, received.Clause(), "environment_id IN")
	require.Contains(t, received.Clause(), "version >=")
	require.Contains(t, received.Clause(), "version <=")
	require.Contains(t, received.Clause(), "created >=")
	require.Contains(t, received.Clause(), "modified <=")
	require.Contains(t, received.Clause(), "deployed_on >=")
	require.Contains(t, received.Clause(), "retired_on <=")
}

// Verifies agent filters are resolved through the associated Tasks before
// querying Releases.
func TestListReleaseHorizonOptionsResolvesAgentFiltersThroughTasks(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	agentID := ulid.Make()
	var taskFilter filter.ListFilter
	backend.OnListTasks = func(f filter.ListFilter) (tidal.Cursor[*models.Task], error) {
		taskFilter = f
		return tstore.Empty[*models.Task](nil), nil
	}
	backend.OnListReleases = func(f filter.ListFilter) (tidal.Cursor[*models.Release], error) {
		return tstore.Empty[*models.Release](nil), nil
	}

	query := url.Values{"agent_ids": []string{agentID.String()}}
	req := httptest.NewRequest(http.MethodGet, "/v2/releases/horizon/export?"+query.Encode(), nil)
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	ctx, engine := gin.CreateTestContext(rec)
	engine.HTMLRender = testHTMLRender{}
	ctx.Request = req

	herr := server.NewHandlerTestServer(st, nil).ListReleaseHorizonOptions(context.Background(), ctx)

	require.Nil(t, herr)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, taskFilter.Clause(), "agent_id IN")
}

// Startup hydration registers versioned paths and maps unversioned paths to the
// latest active release.
func TestRegisterDeployedReleaseRoutesPublishesLatest(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	// Model two deployed versions and a newer version that must stay unpublished.
	taskID, agentID, environmentID := ulid.Make(), ulid.Make(), ulid.Make()
	makeRelease := func(version string) *models.Release {
		release := &models.Release{
			TaskID:        taskID,
			EnvironmentID: environmentID,
			Version:       semver.MustParse(version),
			Horizon:       fields.JSONB(`{"slug":"task","model":{"slug":"provider/model"}}`),
			DeployedOn:    sql.NullTime{Time: time.Now(), Valid: true},
			Task: &models.Task{
				AgentID: agentID,
				Slug:    "task",
				Agent:   &models.Agent{Slug: "agent"},
			},
			Environment: &models.Environment{Slug: "production"},
		}
		release.ID = ulid.Make()
		return release
	}
	older := makeRelease("1.0.0")
	newer := makeRelease("2.0.0")
	undeployed := makeRelease("3.0.0")
	undeployed.DeployedOn = sql.NullTime{}
	releasesByID := map[ulid.ULID]*models.Release{
		older.ID:      older,
		newer.ID:      newer,
		undeployed.ID: undeployed,
	}

	// The startup helper lists releases, then reloads each listed snapshot by ID.
	backend.OnListReleases = func(filter.ListFilter) (tidal.Cursor[*models.Release], error) {
		return &releaseListCursor{releases: []*models.Release{older, newer, undeployed}}, nil
	}
	backend.OnRetrieveRelease = func(id ulid.ULID) (*models.Release, error) {
		if release, ok := releasesByID[id]; ok {
			return release, nil
		}
		return nil, errors.ErrNotFound
	}

	blobs, err := blobs.Open(blobs.Config{URI: "mock:///"})
	require.NoError(t, err)

	// Initialize the shared handler and restore routes through the same startup path.
	previousEnvironment := endpoints.DefaultHorizonEnv()
	endpoints.SetDefaultHorizonEnv("production")
	t.Cleanup(func() { endpoints.SetDefaultHorizonEnv(previousEnvironment) })
	conftest.InstallDaikon(t, config.MockDaikonConfig(), false, nil)
	require.NoError(t, gyro.Init(st, blobs, gyro.MCPDependencies{}))
	t.Cleanup(gyro.Shutdown)

	handlerServer := server.NewHandlerTestServer(st, nil)
	var routes map[string]*task.Task
	err = endpoints.WithBaseURL("https://example.com/api", func() error {
		var routeErr error
		routes, routeErr = server.DeployedReleaseRoutesForTest(context.Background(), handlerServer)
		if routeErr != nil {
			return routeErr
		}
		return server.LoadHorizonRoutesForTest(context.Background(), handlerServer)
	})
	require.NoError(t, err)

	// Verify versioned routes and latest aliases point at the expected snapshots.
	for route, wantReleaseID := range map[string]ulid.ULID{
		"agent/task/1.0.0":      older.ID,
		"agent/task/2.0.0":      newer.ID,
		"agent/task":            newer.ID,
		"production/agent/task": newer.ID,
		agentID.String() + "/" + taskID.String() + "/1.0.0": older.ID,
		agentID.String() + "/" + taskID.String():            newer.ID,
	} {
		got, ok := routes[route]
		require.True(t, ok, route)
		require.Equal(t, wantReleaseID, got.ID, route)
	}
	require.NotContains(t, routes, "agent/task/3.0.0")

	// Registered paths enter the Runner; the minimal fixtures intentionally lack
	// provider data, while an inactive version must fail route lookup with 404.
	for _, test := range []struct {
		path       string
		wantStatus int
	}{
		{path: "/agent/task/1.0.0", wantStatus: http.StatusInternalServerError},
		{path: "/agent/task/2.0.0", wantStatus: http.StatusInternalServerError},
		{path: "/agent/task", wantStatus: http.StatusInternalServerError},
		{path: "/production/agent/task", wantStatus: http.StatusInternalServerError},
		{path: "/agent/task/3.0.0", wantStatus: http.StatusNotFound},
	} {
		req := httptest.NewRequest(http.MethodGet, test.path, nil)
		rec := httptest.NewRecorder()
		gyro.HandleHTTP(rec, req)
		require.Equal(t, test.wantStatus, rec.Code, test.path)
	}

	// A later startup refresh removes the retired version and moves latest back.
	newer.DeployedOn = sql.NullTime{}
	err = endpoints.WithBaseURL("https://example.com/api", func() error {
		return server.LoadHorizonRoutesForTest(context.Background(), handlerServer)
	})
	require.NoError(t, err)
	for _, test := range []struct {
		path       string
		wantStatus int
	}{
		{path: "/agent/task/1.0.0", wantStatus: http.StatusInternalServerError},
		{path: "/agent/task/2.0.0", wantStatus: http.StatusNotFound},
		{path: "/agent/task", wantStatus: http.StatusInternalServerError},
	} {
		req := httptest.NewRequest(http.MethodGet, test.path, nil)
		rec := httptest.NewRecorder()
		gyro.HandleHTTP(rec, req)
		require.Equal(t, test.wantStatus, rec.Code, test.path)
	}
}

// releaseListCursor iterates over release fixtures for store adapter tests.
type releaseListCursor struct {
	releases []*models.Release
	index    int
}

// Next advances to the next release fixture.
func (c *releaseListCursor) Next() bool {
	if c.index >= len(c.releases) {
		return false
	}
	c.index++
	return true
}

// Model returns the current release fixture.
func (c *releaseListCursor) Model() (*models.Release, error) {
	if c.index == 0 || c.index > len(c.releases) {
		return nil, errors.ErrNotFound
	}
	return c.releases[c.index-1], nil
}

// List returns all release fixtures.
func (c *releaseListCursor) List() ([]*models.Release, error) {
	return c.releases, nil
}

// Close closes the fixture cursor.
func (c *releaseListCursor) Close() error { return nil }

// CloseRows closes the fixture rows.
func (c *releaseListCursor) CloseRows() error { return nil }

// Err returns the fixture cursor error.
func (c *releaseListCursor) Err() error { return nil }
