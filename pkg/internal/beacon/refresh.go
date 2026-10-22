package beacon

// Local materialization of the Compass fixture zip after an HTTP fetch from Beacon.

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"

	"go.rtnl.ai/x/rlog"
)

// RefreshCompassFixtures fetches the latest Compass fixture archive from Beacon,
// validates it as a Horizon archive, then atomically replaces zipPath.
func RefreshCompassFixtures(ctx context.Context, client *Client, zipPath string) error {
	_, err := refreshCompassFixtures(ctx, client, zipPath)
	return err
}

// refreshCompassFixtures returns the validated tasks from the installed archive.
func refreshCompassFixtures(ctx context.Context, client *Client, zipPath string) (loaded *TaskArchive, err error) {
	rlog.DebugAttrs(ctx, "beacon: refreshing compass fixtures",
		slog.String("tasks.zip_path", zipPath),
		slog.String("client.endpoint", client.endpoint),
	)

	// Fetch the latest Compass fixtures from Beacon.
	var data []byte
	if data, err = client.FetchCompassFixtures(ctx); err != nil {
		// If nothing new is available, treat as success.
		if errors.Is(err, ErrNotModified) {
			return LoadTaskArchive(zipPath)
		}
		rlog.ErrorAttrs(ctx, "beacon: could not fetch compass fixtures",
			slog.Any("err", err),
			slog.String("tasks.zip_path", zipPath),
			slog.String("client.endpoint", client.endpoint),
		)
		return nil, err
	}

	// Ensure the output directory exists.
	dir := filepath.Dir(zipPath)
	if err = os.MkdirAll(dir, 0755); err != nil {
		rlog.ErrorAttrs(ctx, "beacon: could not create fixture archive directory", slog.Any("err", err), slog.String("tasks.zip_dir", dir))
		return nil, &ArchiveError{Op: "mkdir", Err: err}
	}

	// Create a temporary file for the new archive.
	var tmp *os.File
	if tmp, err = os.CreateTemp(dir, ".compass-*.zip"); err != nil {
		rlog.ErrorAttrs(ctx, "beacon: could not create temporary fixture archive", slog.Any("err", err))
		return nil, &ArchiveError{Op: "temp_create", Err: err}
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	// Write fixture data to the temporary file.
	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		rlog.ErrorAttrs(ctx, "beacon: could not write temporary fixture archive", slog.Any("err", err))
		return nil, &ArchiveError{Op: "temp_write", Err: err}
	}

	// Close the file to flush contents before validation.
	if err = tmp.Close(); err != nil {
		rlog.ErrorAttrs(ctx, "beacon: could not close temporary fixture archive", slog.Any("err", err))
		return nil, &ArchiveError{Op: "temp_close", Err: err}
	}

	// Validate the archive format before replacing the target.
	var ok bool
	if loaded, ok, err = loadTaskArchive(tmpPath); !ok || err != nil {
		rlog.ErrorAttrs(ctx, "beacon: fixture archive validation failed", slog.Any("err", err), slog.String("tasks.zip_path", zipPath))
		if err == nil {
			err = &ArchiveError{Op: "validate", Err: errors.New("archive is empty")}
		}
		return nil, err // already wrapped as ArchiveError
	}

	// Atomically replace the original archive with the new one.
	if err = os.Rename(tmpPath, zipPath); err != nil {
		rlog.ErrorAttrs(ctx, "beacon: could not replace fixture archive", slog.Any("err", err), slog.String("tasks.zip_path", zipPath))
		return nil, &ArchiveError{Op: "replace", Err: err}
	}

	rlog.DebugAttrs(ctx, "beacon: refreshed compass fixtures", slog.String("tasks.zip_path", zipPath))
	return loaded, nil
}
