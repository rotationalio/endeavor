package beacon_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/internal/beacon"
	"go.rtnl.ai/horizon/archive"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/schema"
	"go.rtnl.ai/horizon/task"
)

// TestRefreshCompassFixtures verifies that fixture refresh replaces only with a valid zip.
func TestRefreshCompassFixtures(t *testing.T) {
	t.Cleanup(config.Reset)
	require.NoError(t, config.Set(conftest.Config()))

	t.Run("ValidZipReplacesTarget", func(t *testing.T) {
		// Prepare a temp file to act as the compass archive.
		target := filepath.Join(t.TempDir(), "compass.zip")
		require.NoError(t, writeFixtureZip(target, "old-task"))

		// Prepare a "new-task" zip payload to be served by our test server.
		newZip := readFixtureZip(t, "new-task")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(newZip)
		}))
		t.Cleanup(srv.Close)

		// Instantiate a Beacon client that points at the test server.
		client, err := beacon.NewWithHTTPClient(testConfig(srv.URL), srv.Client())
		require.NoError(t, err)

		// Attempt to refresh the fixtures, which should replace 'old-task' with 'new-task'.
		require.NoError(t, beacon.RefreshCompassFixtures(context.Background(), client, target))

		// Verify that the zip at 'target' now contains 'new-task'.
		requireZipContainsTask(t, target, "new-task")
	})

	t.Run("InvalidZipLeavesTarget", func(t *testing.T) {
		// Create an initial good zip file
		target := filepath.Join(t.TempDir(), "compass.zip")
		require.NoError(t, writeFixtureZip(target, "old-task"))

		// Start test server that returns invalid zip data
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("not a zip"))
		}))
		t.Cleanup(srv.Close)

		// Attempt refresh, expect it to fail
		client, err := beacon.NewWithHTTPClient(testConfig(srv.URL), srv.Client())
		require.NoError(t, err)
		require.Error(t, beacon.RefreshCompassFixtures(context.Background(), client, target))

		// The original zip should remain unchanged
		requireZipContainsTask(t, target, "old-task")
	})
}

// readFixtureZip creates a fixture zip and returns its bytes.
func readFixtureZip(t *testing.T, slug string) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fixture.zip")
	require.NoError(t, writeFixtureZip(path, slug))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return data
}

// writeFixtureZip writes a minimal Horizon task archive to path.
func writeFixtureZip(path, slug string) error {
	out, err := archive.Open(path, archive.ModeWrite)
	if err != nil {
		return err
	}

	if err = out.Task(&task.Task{
		Slug:   slug,
		Model:  task.Model{Slug: "provider/model"},
		Output: &schema.Output{},
		Prompts: templates.Templates{
			&templates.Template{Role: prompts.RoleUser, Content: "Run task."},
		},
	}); err != nil {
		_ = out.Close()
		return err
	}

	return out.Close()
}

// requireZipContainsTask asserts that path contains a Horizon task with slug.
func requireZipContainsTask(t *testing.T, path, slug string) {
	t.Helper()

	zip, err := archive.Open(path, archive.ModeRead)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, zip.Close()) })

	for task := range zip.Tasks() {
		if task.Slug == slug {
			require.NoError(t, zip.Err())
			return
		}
	}
	require.Failf(t, "missing task in zip", "expected task slug %q", slug)
}
