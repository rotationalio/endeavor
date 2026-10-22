package server_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/gyro"

	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/archive"
	"go.rtnl.ai/horizon/task"
)

// Ensures GET and POST Horizon requests require authentication before dispatch.
func TestHorizonRoutesRequireAuthentication(t *testing.T) {
	t.Cleanup(config.Reset)
	gin.SetMode(gin.TestMode)

	authServer := authtest.New(t)
	conf := conftest.Config()
	conf.Mode = gin.TestMode
	conf.Auth.QuarterdeckURL = authServer.URL().String()
	conf.Auth.Audience = authtest.Audience
	conf.Blobs.URI = "file://" + t.TempDir()
	conf.Coffer.Enabled = false
	conf.Coffer.Keys = nil
	require.NoError(t, config.Set(conf))

	st, _, err := store.OpenMock("mock:///horizon-route-auth")
	require.NoError(t, err)
	serverUnderTest := server.NewForTest(t, server.WithStore(st))
	t.Cleanup(func() {
		serverUnderTest.StopTasksTestMode()
		_ = serverUnderTest.Shutdown()
	})
	require.NoError(t, serverUnderTest.SyncAuth())

	claims := &auth.Claims{}
	claims.SetSubjectID(auth.SubjectUser, ulid.Make())
	token, err := authServer.CreateAccessToken(claims)
	require.NoError(t, err)

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			unauthenticated := httptest.NewRequest(method, "/api/agent/task", strings.NewReader("{}"))
			unauthenticated.Header.Set("Content-Type", "application/json")
			unauthenticated.Header.Set("Sec-Fetch-Site", "same-origin")
			unauthenticatedResponse := httptest.NewRecorder()
			serverUnderTest.HTTPHandler().ServeHTTP(unauthenticatedResponse, unauthenticated)
			require.Equal(t, http.StatusUnauthorized, unauthenticatedResponse.Code)

			authenticated := httptest.NewRequest(method, "/api/agent/task", strings.NewReader("{}"))
			authenticated.Header.Set("Content-Type", "application/json")
			authenticated.Header.Set("Sec-Fetch-Site", "same-origin")
			authenticated.Header.Set("Authorization", "Bearer "+token)
			authenticatedResponse := httptest.NewRecorder()
			serverUnderTest.HTTPHandler().ServeHTTP(authenticatedResponse, authenticated)
			require.Equal(t, http.StatusNotFound, authenticatedResponse.Code)
		})
	}

	releaseID := ulid.Make()
	require.NoError(t, gyro.ReplaceReleaseTasks(map[string]*task.Task{
		"weather/city-summary/1.0.3": {ID: releaseID, Slug: "city-summary"},
	}))
	unauthenticatedIndex := httptest.NewRequest(http.MethodGet, "/api", nil)
	unauthenticatedIndexResponse := httptest.NewRecorder()
	serverUnderTest.HTTPHandler().ServeHTTP(unauthenticatedIndexResponse, unauthenticatedIndex)
	require.Equal(t, http.StatusUnauthorized, unauthenticatedIndexResponse.Code)

	authenticatedIndex := httptest.NewRequest(http.MethodGet, "/api", nil)
	authenticatedIndex.Header.Set("Sec-Fetch-Site", "same-origin")
	authenticatedIndex.Header.Set("Authorization", "Bearer "+token)
	authenticatedIndexResponse := httptest.NewRecorder()
	serverUnderTest.HTTPHandler().ServeHTTP(authenticatedIndexResponse, authenticatedIndex)
	require.Equal(t, http.StatusOK, authenticatedIndexResponse.Code)
	require.Contains(t, authenticatedIndexResponse.Body.String(), "weather/city-summary/1.0.3")
	require.Contains(t, authenticatedIndexResponse.Body.String(), releaseID.String())
}

// Verifies malformed task archives are rejected before their routes become
// available.
func TestReloadTaskRoutesRejectsTaskWithoutModel(t *testing.T) {
	conf := conftest.Config()
	conf.Tasks.EnableLoader = true
	require.NoError(t, config.Set(conf))
	t.Cleanup(config.Reset)

	badPath := filepath.Join(t.TempDir(), "missing-modalities.zip")
	out, err := archive.Open(badPath, archive.ModeWrite)
	require.NoError(t, err)
	require.NoError(t, out.Task(&horizon.Task{Slug: "missing-modalities"}))
	require.NoError(t, out.Close())

	s := server.NewTaskRouteTestServer(conf)
	server.SetTaskZIPPath(s, badPath)

	require.ErrorContains(t, server.ReloadTaskRoutes(s), "task model slug is required")
}
