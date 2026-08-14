package endpoints_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

var (
	testAgentID = ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	testTaskID  = ulid.MustParse("01KYMRNCXY7Z6WXK6EVFHWXKSF")
)

// TestParseHorizonURL verifies ParseHorizonURL extracts environment, agent, task, and
// version fields from supported URL and path shapes.
func TestParseHorizonURL(t *testing.T) {
	withTestBase(t, func() {
		tests := []struct {
			name           string
			url            string
			want           endpoints.HorizonRoute
			wantDefaultEnv *bool
		}{
			{
				name: "agent and task slugs without environment or version",
				url:  "https://testing.example.com:9001/api/agent-slug/task-slug",
				want: endpoints.HorizonRoute{
					AgentSlug: "agent-slug",
					TaskSlug:  "task-slug",
				},
			},
			{
				name: "absolute path with environment before agent and task",
				url:  "/api/staging/agent-slug/task-slug",
				want: endpoints.HorizonRoute{
					Environment: "staging",
					AgentSlug:   "agent-slug",
					TaskSlug:    "task-slug",
				},
				wantDefaultEnv: new(false),
			},
			{
				name: "relative path with version suffix",
				url:  "agent-slug/task-slug/1.0.0",
				want: endpoints.HorizonRoute{
					AgentSlug: "agent-slug",
					TaskSlug:  "task-slug",
					Version:   versionPtr("1.0.0"),
				},
			},
			{
				name: "production environment with ULID identifiers and version",
				url: "https://testing.example.com:9001/api/production/" +
					testAgentID.String() + "/" + testTaskID.String() + "/2.1.0",
				want: endpoints.HorizonRoute{
					Environment: "production",
					AgentID:     testAgentID,
					TaskID:      testTaskID,
					Version:     versionPtr("2.1.0"),
				},
				wantDefaultEnv: new(true),
			},
			{
				name: "ULID identifiers without environment or version",
				url:  testAgentID.String() + "/" + testTaskID.String(),
				want: endpoints.HorizonRoute{
					AgentID: testAgentID,
					TaskID:  testTaskID,
				},
			},
			{
				name: "default production environment with slug identifiers and version",
				url:  "https://testing.example.com:9001/api/production/agent-slug/task-slug/3.4.5",
				want: endpoints.HorizonRoute{
					Environment: "production",
					AgentSlug:   "agent-slug",
					TaskSlug:    "task-slug",
					Version:     versionPtr("3.4.5"),
				},
				wantDefaultEnv: new(true),
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				got, err := endpoints.ParseHorizonURL(tc.url)
				require.NoError(t, err)
				requireHorizonRoute(t, tc.want, *got)
				if tc.wantDefaultEnv != nil {
					cfg := got.EnvironmentConfig()
					require.NotNil(t, cfg)
					require.Equal(t, *tc.wantDefaultEnv, cfg.Default)
				}
			})
		}
	})
}

// TestParseHorizonURL_errors verifies malformed inputs return an error.
func TestParseHorizonURL_errors(t *testing.T) {
	withTestBase(t, func() {
		tests := []struct {
			name    string
			url     string
			wantErr error
		}{
			{
				name: "empty input",
				url:  "",
			},
			{
				name:    "single path segment",
				url:     "only-one-segment",
				wantErr: endpoints.ErrInvalidHorizonPath,
			},
			{
				name:    "base path only",
				url:     "https://testing.example.com:9001/api",
				wantErr: endpoints.ErrInvalidHorizonPath,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				_, err := endpoints.ParseHorizonURL(tc.url)
				require.Error(t, err)
				if tc.wantErr != nil {
					require.ErrorIs(t, err, tc.wantErr)
				}
			})
		}
	})
}

// TestSetDefaultHorizonEnv verifies the configured default environment affects
// EnvironmentConfig and endpoint URL generation.
func TestSetDefaultHorizonEnv(t *testing.T) {
	defer endpoints.SetDefaultHorizonEnv("production")

	endpoints.SetDefaultHorizonEnv("qa")
	require.Equal(t, "qa", endpoints.DefaultHorizonEnv())
	withTestBase(t, func() {
		route := endpoints.HorizonRoute{
			Environment: "qa",
			AgentSlug:   "agent-slug",
			TaskSlug:    "task-slug",
		}

		cfg := route.EnvironmentConfig()
		require.NotNil(t, cfg)
		require.True(t, cfg.Default)

		ep, err := endpoints.NewHorizon(route)
		require.NoError(t, err)
		require.Equal(t,
			"https://testing.example.com:9001/api/agent-slug/task-slug",
			ep.SlugURL().String(),
		)
		require.Equal(t, []string{
			"https://testing.example.com:9001/api/agent-slug/task-slug",
			"https://testing.example.com:9001/api/qa/agent-slug/task-slug",
		}, listURLStrings(ep))
	})
}

// TestHorizonRouteURL verifies URL returns the canonical latest and versioned
// Horizon paths for default and non-default environments.
func TestHorizonRouteURL(t *testing.T) {
	withTestBase(t, func() {
		ver := semver.MustParse("1.2.3")

		require.Equal(t,
			"https://testing.example.com:9001/api/agent-slug/task-slug",
			endpoints.HorizonRoute{
				Environment: "production",
				AgentSlug:   "agent-slug",
				TaskSlug:    "task-slug",
			}.URL(),
		)
		require.Equal(t,
			"https://testing.example.com:9001/api/staging/agent-slug/task-slug/1.2.3",
			endpoints.HorizonRoute{
				Environment: "staging",
				AgentSlug:   "agent-slug",
				TaskSlug:    "task-slug",
				Version:     &ver,
			}.URL(),
		)
	})

	require.Empty(t, endpoints.HorizonRoute{AgentSlug: "agent-slug", TaskSlug: "task-slug"}.URL())
}

// TestParseHorizonURL_roundTrip verifies ParseHorizonURL can rebuild an endpoint from
// a URL produced by NewHorizon.
func TestParseHorizonURL_roundTrip(t *testing.T) {
	withTestBase(t, func() {
		ver := semver.MustParse("1.0.0")

		ep, err := endpoints.NewHorizon(endpoints.HorizonRoute{
			Environment: "production",
			AgentSlug:   "agent-slug",
			AgentID:     testAgentID,
			TaskSlug:    "task-slug",
			TaskID:      testTaskID,
			Version:     &ver,
		})
		require.NoError(t, err)

		want := endpoints.HorizonRoute{
			AgentSlug: "agent-slug",
			TaskSlug:  "task-slug",
			Version:   &ver,
		}

		got, err := endpoints.ParseHorizonURL(ep.SlugURL().String())
		require.NoError(t, err)
		requireHorizonRoute(t, want, *got)

		ep2, err := endpoints.NewHorizon(*got)
		require.NoError(t, err)
		require.Equal(t, ep.SlugURL().String(), ep2.SlugURL().String())
	})
}

func requireHorizonRoute(t *testing.T, want, got endpoints.HorizonRoute) {
	t.Helper()

	require.Equal(t, want.Environment, got.Environment)
	require.Equal(t, want.AgentSlug, got.AgentSlug)
	require.Equal(t, want.AgentID, got.AgentID)
	require.Equal(t, want.TaskSlug, got.TaskSlug)
	require.Equal(t, want.TaskID, got.TaskID)

	if want.Version == nil {
		require.Nil(t, got.Version)
		return
	}
	require.NotNil(t, got.Version)
	require.Equal(t, want.Version.String(), got.Version.String())
}

func versionPtr(raw string) *semver.Version {
	v := semver.MustParse(raw)
	return &v
}
