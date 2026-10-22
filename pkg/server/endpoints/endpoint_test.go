package endpoints_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// TestSetBaseURL verifies that SetBaseURL accepts arbitrary scheme/host/path
// combinations and normalizes trailing slashes before storing the base URL.
func TestSetBaseURL(t *testing.T) {
	// A base URL with no path is stored as-is after trimming a trailing slash.
	t.Run("accepts host only", func(t *testing.T) {
		require.NoError(t, endpoints.WithBaseURL("https://example.com", func() error {
			u, err := endpoints.BaseURL()
			require.NoError(t, err)
			require.Equal(t, "https://example.com", u.String())
			return nil
		}))
	})

	// A trailing slash on the configured path is removed from the stored base URL.
	t.Run("accepts api suffix", func(t *testing.T) {
		require.NoError(t, endpoints.WithBaseURL("https://example.com/api/", func() error {
			u, err := endpoints.BaseURL()
			require.NoError(t, err)
			require.Equal(t, "https://example.com/api", u.String())
			return nil
		}))
	})

	// Nested path prefixes are preserved when they are part of the configured base URL.
	t.Run("nested path ending in api", func(t *testing.T) {
		require.NoError(t, endpoints.WithBaseURL("https://example.com/prefix/api", func() error {
			u, err := endpoints.BaseURL()
			require.NoError(t, err)
			require.Equal(t, "https://example.com/prefix/api", u.String())
			return nil
		}))
	})
}

// TestWithBaseURL verifies that WithBaseURL restores the previous base URL after fn
// returns, including when the previous value was unset.
func TestWithBaseURL(t *testing.T) {
	require.NoError(t, endpoints.WithBaseURL("https://example.com/api", func() error {
		u, err := endpoints.BaseURL()
		require.NoError(t, err)
		require.Equal(t, "https://example.com/api", u.String())
		return nil
	}))

	_, err := endpoints.BaseURL()
	require.ErrorIs(t, err, endpoints.ErrNoBaseURL)
}

// TestNew_validation checks that New rejects invalid input before constructing
// an Endpoint.
func TestNew_validation(t *testing.T) {
	require.NoError(t, endpoints.WithBaseURL(testBase, func() error {
		ver := semver.MustParse("1.0.0")
		env := &endpoints.Environment{Name: "production", Default: true}

		// New requires at least one path component.
		t.Run("no components", func(t *testing.T) {
			_, err := endpoints.New(env, &ver)
			require.ErrorIs(t, err, endpoints.ErrNoComponents)
		})

		// Each path component must provide a slug and/or ULID.
		t.Run("empty path component", func(t *testing.T) {
			_, err := endpoints.New(env, &ver, endpoints.PathComponent{})
			require.ErrorIs(t, err, endpoints.ErrEmptyPathComponent)
		})

		// New fails when no base URL is configured.
		t.Run("no base url", func(t *testing.T) {
			require.NoError(t, endpoints.WithBaseURL("", func() error {
				_, err := endpoints.New(env, &ver, endpoints.PathComponent{Slug: "a"})
				require.ErrorIs(t, err, endpoints.ErrNoBaseURL)
				return nil
			}))
		})

		// Components must form at least one complete all-slug or all-ID path.
		t.Run("no complete path", func(t *testing.T) {
			_, err := endpoints.New(
				env,
				&ver,
				endpoints.PathComponent{Slug: "agent-slug"},
				endpoints.PathComponent{ID: ulid.MustParse("01KYMRNCXY7Z6WXK6EVFHWXKSF")},
			)
			require.ErrorIs(t, err, endpoints.ErrNoCompletePath)
		})

		return nil
	}))
}

// TestEndpoint_productionHorizonTask exercises the common agent+task shape for a
// default production environment, including canonical SlugURL/IdentifierURL output
// and the four versioned URL variants from List.
func TestEndpoint_productionHorizonTask(t *testing.T) {
	withTestBase(t, func() {
		agentID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
		taskID := ulid.MustParse("01KYMRNCXY7Z6WXK6EVFHWXKSF")
		ver := semver.MustParse("1.0.0")

		ep, err := endpoints.NewHorizon(endpoints.HorizonRoute{
			Environment: "production",
			AgentSlug:   "agent-slug",
			AgentID:     agentID,
			TaskSlug:    "task-slug",
			TaskID:      taskID,
			Version:     &ver,
		})
		require.NoError(t, err)

		require.Equal(t,
			"https://testing.example.com:9001/api/agent-slug/task-slug/1.0.0",
			ep.SlugURL().String(),
		)
		require.Equal(t,
			"https://testing.example.com:9001/api/01ARZ3NDEKTSV4RRFFQ69G5FAV/01KYMRNCXY7Z6WXK6EVFHWXKSF/1.0.0",
			ep.IdentifierURL().String(),
		)

		require.Equal(t, []string{
			"https://testing.example.com:9001/api/agent-slug/task-slug/1.0.0",
			"https://testing.example.com:9001/api/production/agent-slug/task-slug/1.0.0",
			"https://testing.example.com:9001/api/01ARZ3NDEKTSV4RRFFQ69G5FAV/01KYMRNCXY7Z6WXK6EVFHWXKSF/1.0.0",
			"https://testing.example.com:9001/api/production/01ARZ3NDEKTSV4RRFFQ69G5FAV/01KYMRNCXY7Z6WXK6EVFHWXKSF/1.0.0",
		}, listURLStrings(ep))
		require.Equal(t, []string{
			"agent-slug/task-slug/1.0.0",
			"production/agent-slug/task-slug/1.0.0",
			"01ARZ3NDEKTSV4RRFFQ69G5FAV/01KYMRNCXY7Z6WXK6EVFHWXKSF/1.0.0",
			"production/01ARZ3NDEKTSV4RRFFQ69G5FAV/01KYMRNCXY7Z6WXK6EVFHWXKSF/1.0.0",
		}, ep.RoutePaths())
	})
}

// TestEndpoint_noEnvironment verifies that a nil environment omits the environment
// segment from every URL and List does not emit env-prefixed variants.
func TestEndpoint_noEnvironment(t *testing.T) {
	withTestBase(t, func() {
		ver := semver.MustParse("2.0.0")

		ep, err := endpoints.New(
			nil,
			&ver,
			endpoints.PathComponent{Slug: "agent-slug"},
			endpoints.PathComponent{Slug: "task-slug"},
		)
		require.NoError(t, err)

		require.Equal(t,
			"https://testing.example.com:9001/api/agent-slug/task-slug/2.0.0",
			ep.SlugURL().String(),
		)

		epNoVersion, err := endpoints.New(
			nil,
			nil,
			endpoints.PathComponent{Slug: "agent-slug"},
			endpoints.PathComponent{Slug: "task-slug"},
		)
		require.NoError(t, err)

		require.Equal(t,
			"https://testing.example.com:9001/api/agent-slug/task-slug",
			epNoVersion.SlugURL().String(),
		)
		require.Equal(t, []string{
			"https://testing.example.com:9001/api/agent-slug/task-slug",
		}, listURLStrings(epNoVersion))
	})
}

// TestEndpoint_stagingOmitsEnvlessPaths ensures non-default environments always
// include the environment segment and never emit env-less List entries.
func TestEndpoint_stagingOmitsEnvlessPaths(t *testing.T) {
	withTestBase(t, func() {
		ep, err := endpoints.NewHorizon(endpoints.HorizonRoute{
			Environment: "staging",
			AgentSlug:   "agent-slug",
			AgentID:     ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV"),
			TaskSlug:    "task-slug",
			TaskID:      ulid.MustParse("01KYMRNCXY7Z6WXK6EVFHWXKSF"),
		})
		require.NoError(t, err)

		require.Equal(t,
			"https://testing.example.com:9001/api/staging/agent-slug/task-slug",
			ep.SlugURL().String(),
		)

		require.Equal(t, []string{
			"https://testing.example.com:9001/api/staging/agent-slug/task-slug",
			"https://testing.example.com:9001/api/staging/01ARZ3NDEKTSV4RRFFQ69G5FAV/01KYMRNCXY7Z6WXK6EVFHWXKSF",
		}, listURLStrings(ep))
	})
}

// TestEndpoint_slugOnlyComponents checks slug-only endpoints: SlugURL and List
// work, but IdentifierURL is nil because IDs are not available.
func TestEndpoint_slugOnlyComponents(t *testing.T) {
	withTestBase(t, func() {
		ep, err := endpoints.New(
			&endpoints.Environment{Name: "production", Default: true},
			nil,
			endpoints.PathComponent{Slug: "agent-slug"},
			endpoints.PathComponent{Slug: "task-slug"},
		)
		require.NoError(t, err)

		require.NotNil(t, ep.SlugURL())
		require.Nil(t, ep.IdentifierURL())

		require.Equal(t, []string{
			"https://testing.example.com:9001/api/agent-slug/task-slug",
			"https://testing.example.com:9001/api/production/agent-slug/task-slug",
		}, listURLStrings(ep))
	})
}

// TestEndpoint_idOnlyComponents checks ID-only endpoints: IdentifierURL and List
// work, but SlugURL is nil because slugs are not available.
func TestEndpoint_idOnlyComponents(t *testing.T) {
	withTestBase(t, func() {
		agentID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
		taskID := ulid.MustParse("01KYMRNCXY7Z6WXK6EVFHWXKSF")

		ep, err := endpoints.New(
			&endpoints.Environment{Name: "production", Default: true},
			nil,
			endpoints.PathComponent{ID: agentID},
			endpoints.PathComponent{ID: taskID},
		)
		require.NoError(t, err)

		require.Nil(t, ep.SlugURL())
		require.NotNil(t, ep.IdentifierURL())

		require.Equal(t, []string{
			"https://testing.example.com:9001/api/01ARZ3NDEKTSV4RRFFQ69G5FAV/01KYMRNCXY7Z6WXK6EVFHWXKSF",
			"https://testing.example.com:9001/api/production/01ARZ3NDEKTSV4RRFFQ69G5FAV/01KYMRNCXY7Z6WXK6EVFHWXKSF",
		}, listURLStrings(ep))
	})
}

// TestEndpoint_noMixedSlugAndIDInPath ensures New rejects components that cannot
// form a complete all-slug or all-ID path.
func TestEndpoint_noMixedSlugAndIDInPath(t *testing.T) {
	withTestBase(t, func() {
		_, err := endpoints.New(
			&endpoints.Environment{Name: "staging", Default: false},
			nil,
			endpoints.PathComponent{Slug: "agent-slug"},
			endpoints.PathComponent{ID: ulid.MustParse("01KYMRNCXY7Z6WXK6EVFHWXKSF")},
		)
		require.ErrorIs(t, err, endpoints.ErrNoCompletePath)
	})
}

// TestEndpoint_String verifies String prefers SlugURL and falls back to IdentifierURL.
func TestEndpoint_String(t *testing.T) {
	withTestBase(t, func() {
		ep, err := endpoints.New(
			&endpoints.Environment{Name: "staging", Default: false},
			nil,
			endpoints.PathComponent{Slug: "agent"},
			endpoints.PathComponent{Slug: "task"},
		)
		require.NoError(t, err)
		require.Equal(t, ep.SlugURL().String(), ep.String())

		agentID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
		taskID := ulid.MustParse("01KYMRNCXY7Z6WXK6EVFHWXKSF")
		epID, err := endpoints.New(
			&endpoints.Environment{Name: "staging", Default: false},
			nil,
			endpoints.PathComponent{ID: agentID},
			endpoints.PathComponent{ID: taskID},
		)
		require.NoError(t, err)
		require.Nil(t, epID.SlugURL())
		require.Equal(t, epID.IdentifierURL().String(), epID.String())
	})
}

//===========================================================================
// Test helpers
//===========================================================================

const testBase = "https://testing.example.com:9001/api"

// withTestBase runs fn with the shared test base URL and restores the prior value.
func withTestBase(t *testing.T, fn func()) {
	t.Helper()
	require.NoError(t, endpoints.WithBaseURL(testBase, func() error {
		fn()
		return nil
	}))
}

// listURLStrings returns the string form of every URL from ep.List.
func listURLStrings(ep *endpoints.Endpoint) []string {
	urls := ep.List()
	out := make([]string, len(urls))
	for i, u := range urls {
		out[i] = u.String()
	}
	return out
}
