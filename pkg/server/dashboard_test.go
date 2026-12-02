package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/ulid"
)

func (s *ServerTestSuite) TestOperationsMetrics() {
	s.T().Skip("TODO: add test coverage for operations metrics endpoint")
}

func (s *ServerTestSuite) TestUsageMetrics() {
	s.T().Skip("TODO: add test coverage for usage metrics endpoint")
}

func (s *ServerTestSuite) TestPerformanceMetrics() {
	s.T().Skip("TODO: add test coverage for performance metrics endpoint")
}

func TestUsageMetricsDateRange(t *testing.T) {
	t.Cleanup(config.Reset)
	require.NoError(t, config.Set(conftest.Config()))
	gin.SetMode(gin.TestMode)

	render, err := web.NewRender(web.Templates())
	require.NoError(t, err)
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })
	backend.OnRetrieveUsage = func(id ulid.ULID) (*models.Usage, error) {
		require.Equal(t, config.GlobalUsageMetricsID, id)
		return &models.Usage{}, nil
	}
	handler := server.NewHandlerTestServer(st, nil).UsageMetrics("workspace/dashboard/components/metrics/usage.html")

	for _, tt := range []struct {
		name, query, want string
	}{
		{"preset", "period=7", `name="period" value="7"`},
		{"ULID filters", "period=7&agent_id=01ARZ3NDEKTSV4RRFFQ69G5FAV&task_id=01ARZ3NDEKTSV4RRFFQ69G5FAW", `name="period" value="7"`},
		{"same-day custom", "start=2026-12-02T00:00:00Z&end=2026-12-02T23:59:59.999999999Z", "2026-12-02T23:59:59.999999999Z"},
		{"legacy timestamps", "start=2026-12-02T10:00:00Z&end=2026-12-02T12:00:00Z", "2026-12-02T12:00:00Z"},
		{"legacy start only", "start=2000-01-01T12:00:00Z", "2000-01-01T12:00:00Z"},
		{"legacy end only", "end=2099-01-01T12:00:00Z", "2099-01-01T12:00:00Z"},
		{"mixed input", "period=7&start=2026-12-02T00:00:00Z", ""},
		{"reversed dates", "start=2026-12-03T00:00:00Z&end=2026-12-02T23:59:59.999999999Z", ""},
		{"invalid timestamp", "start=2026-02-30T00:00:00Z", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, engine := gin.CreateTestContext(rec)
			engine.HTMLRender = render
			c.Request = httptest.NewRequest(http.MethodGet, "/v2/dashboard/usage?"+tt.query, nil)
			c.Request.Header.Set("Accept", "text/html")
			herr := handler(context.Background(), c)
			if tt.want == "" {
				require.NotNil(t, herr)
				return
			}
			require.Nil(t, herr)
			require.Empty(t, c.Errors)
			require.Equal(t, http.StatusOK, rec.Code)
			require.Contains(t, rec.Body.String(), tt.want)
			require.Contains(t, rec.Body.String(), "Start and end times are in UTC.")
		})
	}
}
