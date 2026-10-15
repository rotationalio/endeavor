package server_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/archive"
)

// TestReloadTaskRoutesRejectsTaskWithoutModalities verifies malformed task
// definitions are rejected before their routes become available.
func TestReloadTaskRoutesRejectsTaskWithoutModalities(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	conf := conftest.Config()
	require.NoError(t, config.Set(conf))
	t.Cleanup(config.Reset)

	badPath := filepath.Join(t.TempDir(), "missing-modalities.zip")
	out, err := archive.Open(badPath, archive.ModeWrite)
	require.NoError(t, err)
	require.NoError(t, out.Task(&horizon.Task{Slug: "missing-modalities"}))
	require.NoError(t, out.Close())

	s := server.NewTaskRouteTestServer(conf)
	server.SetTaskZIPPath(s, badPath)

	require.ErrorContains(t, server.ReloadTaskRoutes(s), "task modalities are required")
}
