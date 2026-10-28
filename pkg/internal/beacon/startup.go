package beacon

// Best-effort Beacon fixture download before Horizon routes are registered when the task
// zip is missing, empty, or not a valid Horizon archive.

import (
	"context"
	"log/slog"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/x/rlog"
)

// EnsureTaskArchive fetches the task zip from Beacon when the task loader is
// enabled and the on-disk archive is missing, empty, or fails validation. If
// the fetch or client setup fails but a usable zip is already on disk, it logs
// a warning and returns the existing archive when it is usable.
func EnsureTaskArchive(ctx context.Context) (loaded *TaskArchive, err error) {
	rlog.DebugAttrs(ctx, "beacon startup ensure: starting")

	// Retrieve the current configuration. If fetching config fails, return the error.
	var cfg config.Config
	if cfg, err = config.Get(); err != nil {
		return nil, err
	}

	// Extract configuration values.
	tasks := cfg.Tasks
	zip := tasks.LoaderPath
	conf := tasks.Beacon

	// If the loader is disabled, do nothing. Even if refresh is disabled, we
	// still need to ensure the task archive is present.
	if !tasks.EnableLoader {
		return nil, nil
	}

	// Determine if bootstrapping (fetch) is needed for the zip file.
	var ok bool
	if loaded, ok, err = loadTaskArchive(zip); err != nil {
		rlog.ErrorAttrs(ctx, "beacon startup ensure: task archive path check failed",
			slog.Any("err", err), slog.String("tasks.zip_path", zip))
		return nil, err
	}
	// If we have a good archive, exit early.
	if ok {
		rlog.DebugAttrs(ctx, "beacon startup ensure: task archive found; no refresh needed", slog.String("tasks.zip_path", zip))
		return loaded, nil
	}

	// Without a valid local archive, startup bootstrap needs Beacon URL + basic credentials.
	if !conf.ReadyForFetch() {
		err = ErrStartupMissingBeaconConfig
		rlog.ErrorAttrs(ctx, "beacon startup ensure: cannot bootstrap task archive", slog.Any("err", err), slog.String("tasks.zip_path", zip))
		return nil, err
	}

	// Attempt to construct a Beacon client.
	var client *Client
	if client, err = New(conf); err != nil {
		// If we have a good archive, log a warning but do not fail.
		if loaded, ok, _ = loadTaskArchive(zip); ok {
			rlog.WarnAttrs(ctx, "beacon startup ensure: bad client config; using existing task zip",
				slog.Any("err", err), slog.String("tasks.zip_path", zip))
			return loaded, nil
		}

		// Otherwise, log an error and return.
		rlog.ErrorAttrs(ctx, "beacon startup ensure: bad client config and no valid task zip",
			slog.Any("err", err), slog.String("tasks.zip_path", zip))
		return nil, err
	}

	// Try to refresh (download) the task archive using the client.
	if loaded, err = refreshCompassFixtures(ctx, client, zip); err != nil {
		// If fetch fails but we have a good archive, log a warning but do not fail.
		if loaded, ok, _ = loadTaskArchive(zip); ok {
			rlog.WarnAttrs(ctx, "beacon startup ensure: fetch failed; using existing task zip",
				slog.Any("err", err), slog.String("tasks.zip_path", zip))
			return loaded, nil
		}

		// Otherwise, log an error and return.
		rlog.ErrorAttrs(ctx, "beacon startup ensure: fetch failed and no valid task zip",
			slog.Any("err", err), slog.String("tasks.zip_path", zip))
		return nil, err
	}

	rlog.DebugAttrs(ctx, "beacon startup ensure: task archive downloaded", slog.String("tasks.zip_path", zip))
	return loaded, nil
}
