package endpoints_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// TestEndpoint_listURLsRouteWithGin verifies every URL from [endpoints.Endpoint.List]
// is accepted by the production-style wildcard POST /api/*horizonPath route and that
// [endpoints.ParseHorizonURL] on the captured path yields the expected [endpoints.HorizonRoute].
func TestEndpoint_listURLsRouteWithGin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	withTestBase(t, func() {
		ver := semver.MustParse("1.0.0")
		agentID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
		taskID := ulid.MustParse("01KYMRNCXY7Z6WXK6EVFHWXKSF")

		tests := []struct {
			name string
			ep   *endpoints.Endpoint
			want map[string]endpoints.HorizonRoute
		}{
			{
				name: "default production with version",
				ep: mustNewHorizon(t, endpoints.HorizonRoute{
					Environment: "production",
					AgentSlug:   "agent-slug",
					AgentID:     agentID,
					TaskSlug:    "task-slug",
					TaskID:      taskID,
					Version:     &ver,
				}),
				want: map[string]endpoints.HorizonRoute{
					"/api/agent-slug/task-slug/1.0.0": {
						AgentSlug: "agent-slug",
						TaskSlug:  "task-slug",
						Version:   &ver,
					},
					"/api/production/agent-slug/task-slug/1.0.0": {
						Environment: "production",
						AgentSlug:   "agent-slug",
						TaskSlug:    "task-slug",
						Version:     &ver,
					},
					"/api/" + agentID.String() + "/" + taskID.String() + "/1.0.0": {
						AgentID: agentID,
						TaskID:  taskID,
						Version: &ver,
					},
					"/api/production/" + agentID.String() + "/" + taskID.String() + "/1.0.0": {
						Environment: "production",
						AgentID:     agentID,
						TaskID:      taskID,
						Version:     &ver,
					},
				},
			},
			{
				name: "staging without version",
				ep: mustNewHorizon(t, endpoints.HorizonRoute{
					Environment: "staging",
					AgentSlug:   "agent-slug",
					AgentID:     agentID,
					TaskSlug:    "task-slug",
					TaskID:      taskID,
				}),
				want: map[string]endpoints.HorizonRoute{
					"/api/staging/agent-slug/task-slug": {
						Environment: "staging",
						AgentSlug:   "agent-slug",
						TaskSlug:    "task-slug",
					},
					"/api/staging/" + agentID.String() + "/" + taskID.String(): {
						Environment: "staging",
						AgentID:     agentID,
						TaskID:      taskID,
					},
				},
			},
			{
				name: "no environment",
				ep: mustNew(t, nil, nil,
					endpoints.PathComponent{Slug: "agent-slug"},
					endpoints.PathComponent{Slug: "task-slug"},
				),
				want: map[string]endpoints.HorizonRoute{
					"/api/agent-slug/task-slug": {
						AgentSlug: "agent-slug",
						TaskSlug:  "task-slug",
					},
				},
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				for _, u := range tc.ep.List() {
					want, ok := tc.want[u.Path]
					require.True(t, ok, "missing expected route for %s", u.String())

					router := newHorizonGinRouter(func(got *endpoints.HorizonRoute) error {
						requireHorizonRoute(t, want, *got)
						return nil
					})

					req := httptest.NewRequest(http.MethodPost, u.Path, nil)
					rec := httptest.NewRecorder()
					router.ServeHTTP(rec, req)

					require.Equal(t, http.StatusOK, rec.Code, "route %s", u.String())
				}
			})
		}
	})
}

func mustNewHorizon(t *testing.T, r endpoints.HorizonRoute) *endpoints.Endpoint {
	t.Helper()
	ep, err := endpoints.NewHorizon(r)
	require.NoError(t, err)
	return ep
}

func mustNew(t *testing.T, env *endpoints.Environment, ver *semver.Version, components ...endpoints.PathComponent) *endpoints.Endpoint {
	t.Helper()
	ep, err := endpoints.New(env, ver, components...)
	require.NoError(t, err)
	return ep
}

func newHorizonGinRouter(check func(*endpoints.HorizonRoute) error) *gin.Engine {
	router := gin.New()
	api := router.Group("/api")
	api.POST("/*horizonPath", func(c *gin.Context) {
		path := strings.Trim(strings.TrimSpace(c.Param("horizonPath")), "/")
		route, err := endpoints.ParseHorizonURL(path)
		if err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		if err := check(route); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		c.Status(http.StatusOK)
	})
	return router
}
