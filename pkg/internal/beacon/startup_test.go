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
)

// TestEnsureTaskArchive verifies bootstrap of the task zip from Beacon when refresh is enabled,
// and skips or errors appropriately when refresh is off or the archive already exists.
func TestEnsureTaskArchive(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	t.Cleanup(config.Reset)

	t.Run("BootstrapsWhenRefreshOffButURLAndCredsSet", func(t *testing.T) {
		// Prepare a valid zip file payload corresponding to the "boot-without-refresh" fixture.
		target := filepath.Join(t.TempDir(), "compass.zip")
		payload := readFixtureZip(t, "boot-without-refresh")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(payload)
		}))
		t.Cleanup(srv.Close)

		// Set up Beacon config with the test server's URL and disable periodic refresh.
		conf := testConfig(srv.URL)
		conf.TTL = 0
		installTasksZipBeacon(t, true, target, conf)

		// We should be able to bootstrap the task archive even when refresh is off.
		err := beacon.EnsureTaskArchive(context.Background())
		require.NoError(t, err)
		requireZipContainsTask(t, target, "boot-without-refresh")
	})

	t.Run("ErrorsWhenArchiveMissingAndNoURLOrCreds", func(t *testing.T) {
		// Archive is missing and Beacon config is empty
		target := filepath.Join(t.TempDir(), "missing.zip")
		installTasksZipBeacon(t, true, target, config.BeaconConfig{})

		// Should error, cannot fetch or bootstrap.
		err := beacon.EnsureTaskArchive(context.Background())
		require.Error(t, err)
		require.Contains(t, err.Error(), "cannot bootstrap task archive")
	})

	t.Run("SkipsWhenArchiveExists", func(t *testing.T) {
		// Existing usable zip on disk.
		target := filepath.Join(t.TempDir(), "compass.zip")
		require.NoError(t, writeFixtureZip(target, "local"))

		// HTTP server would fail the test if EnsureTaskArchive fetched from it.
		var hits int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			hits++
			_, _ = w.Write([]byte("unexpected"))
		}))
		t.Cleanup(srv.Close)
		installTasksZipBeacon(t, true, target, testConfig(srv.URL))

		// Reuse local file without hitting the network.
		err := beacon.EnsureTaskArchive(context.Background())
		require.NoError(t, err)

		// No fetch; archive unchanged.
		require.Zero(t, hits, "EnsureTaskArchive should not attempt network fetch when archive exists")
		requireZipContainsTask(t, target, "local")
	})

	t.Run("BootstrapsWhenMissing", func(t *testing.T) {
		// No file yet; server returns a valid compass zip payload.
		target := filepath.Join(t.TempDir(), "compass.zip")
		payload := readFixtureZip(t, "boot-task")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(payload)
		}))
		t.Cleanup(srv.Close)
		installTasksZipBeacon(t, true, target, testConfig(srv.URL))

		// Fetch writes archive containing expected task.
		err := beacon.EnsureTaskArchive(context.Background())
		require.NoError(t, err)
		requireZipContainsTask(t, target, "boot-task")
	})

	t.Run("BootstrapsWhenEmptyFile", func(t *testing.T) {
		// Zero-byte file at archive path (treated as missing); server returns replacement zip.
		target := filepath.Join(t.TempDir(), "compass.zip")
		require.NoError(t, os.WriteFile(target, nil, 0644))
		payload := readFixtureZip(t, "empty-replaced")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(payload)
		}))
		t.Cleanup(srv.Close)
		installTasksZipBeacon(t, true, target, testConfig(srv.URL))

		// Empty file replaced with valid archive.
		err := beacon.EnsureTaskArchive(context.Background())
		require.NoError(t, err)
		requireZipContainsTask(t, target, "empty-replaced")
	})

	t.Run("ErrorWhenFetchInvalidZipAndNoArchive", func(t *testing.T) {
		// No usable archive; server returns non-zip bytes.
		target := filepath.Join(t.TempDir(), "compass.zip")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("not a zip"))
		}))
		t.Cleanup(srv.Close)
		installTasksZipBeacon(t, true, target, testConfig(srv.URL))

		// Expect error and no partial file left behind.
		err := beacon.EnsureTaskArchive(context.Background())
		require.Error(t, err)
		_, err = os.Stat(target)
		require.True(t, os.IsNotExist(err))
	})

	t.Run("SkipsFetchWhenUsableArchivePresentEvenIfBadServer", func(t *testing.T) {
		// Good local archive; server would return garbage if contacted.
		target := filepath.Join(t.TempDir(), "compass.zip")
		require.NoError(t, writeFixtureZip(target, "keep-me"))
		var hits int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			hits++
			_, _ = w.Write([]byte("not a zip"))
		}))
		t.Cleanup(srv.Close)
		installTasksZipBeacon(t, true, target, testConfig(srv.URL))

		// Must not replace local zip with failed fetch body.
		err := beacon.EnsureTaskArchive(context.Background())
		require.NoError(t, err)

		// No HTTP round-trip; original task still present.
		require.Zero(t, hits)
		requireZipContainsTask(t, target, "keep-me")
	})
}

// installTasksZipBeacon sets global config for [beacon.EnsureTaskArchive], which reads
// [config.Get]. Caller must use [config.Reset] (e.g. t.Cleanup) when done.
func installTasksZipBeacon(t *testing.T, enableLoader bool, zip string, beacon config.BeaconConfig) {
	t.Helper()
	conf := conftest.Unmarked()
	conf.Tasks.EnableLoader = enableLoader
	conf.Tasks.LoaderPath = zip
	conf.Tasks.Beacon = beacon
	marked, err := conf.Mark()
	require.NoError(t, err)
	require.NoError(t, config.Set(marked))
}
