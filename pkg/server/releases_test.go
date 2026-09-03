package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	tstore "go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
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

	herr := server.NewHandlerTestServer(st).ListReleaseHorizonOptions(context.Background(), ctx)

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

	herr := server.NewHandlerTestServer(st).ListReleaseHorizonOptions(context.Background(), ctx)

	require.Nil(t, herr)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, taskFilter.Clause(), "agent_id IN")
}

// A test HTML render that always returns "ok"
type testHTMLRender struct{}

func (testHTMLRender) Instance(_ string, _ any) render.Render {
	return render.Data{ContentType: "text/html; charset=utf-8", Data: []byte("ok")}
}
