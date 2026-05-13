package beacon

// Best-effort Beacon fixture download before Horizon routes are registered when the task
// zip is missing, empty, or not a valid Horizon archive.

import (
	"context"
	"log/slog"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/x/rlog"
)

// EnsureTaskArchive fetches the task zip from Beacon when the task loader is enabled,
// Beacon refresh is configured, and the on-disk archive is missing, empty, or fails
// validation. If the fetch or client setup fails but a usable zip is already on disk,
// logs a warning and returns nil.
func EnsureTaskArchive(ctx context.Context) (err error) {
	// Retrieve the current configuration. If fetching config fails, return the error.
	var cfg config.Config
	if cfg, err = config.Get(); err != nil {
		return err
	}

	// Extract configuration values.
	tasks := cfg.Tasks
	zip := tasks.ZIPPath
	conf := tasks.Beacon

	// If the loader is disabled or beacon refresh is disabled, do nothing.
	if !tasks.EnableLoader || !tasks.Beacon.RefreshEnabled() {
		return nil
	}

	// Determine if bootstrapping (fetch) is needed for the zip file.
	var ok bool
	if ok, err = zipOK(zip); err != nil {
		rlog.ErrorAttrs(ctx, "beacon startup ensure: task archive path check failed",
			slog.Any("err", err), slog.String("tasks.zip_path", zip))
		return err
	}
	// If we have a good archive, exit early.
	if ok {
		rlog.InfoAttrs(ctx, "beacon startup ensure: task archive found; no refresh needed", slog.String("tasks.zip_path", zip))
		return nil
	}

	// Attempt to construct a Beacon client.
	var client *Client
	if client, err = New(conf); err != nil {
		// If we have a good archive, log a warning but do not fail.
		if ok, _ = zipOK(zip); ok {
			rlog.WarnAttrs(ctx, "beacon startup ensure: bad client config; using existing task zip",
				slog.Any("err", err), slog.String("tasks.zip_path", zip))
			return nil
		}

		// Otherwise, log an error and return.
		rlog.ErrorAttrs(ctx, "beacon startup ensure: bad client config and no valid task zip",
			slog.Any("err", err), slog.String("tasks.zip_path", zip))
		return err
	}

	// Try to refresh (download) the task archive using the client.
	if err = RefreshCompassFixtures(ctx, client, zip); err != nil {
		// If fetch fails but we have a good archive, log a warning but do not fail.
		if ok, _ = zipOK(zip); ok {
			rlog.WarnAttrs(ctx, "beacon startup ensure: fetch failed; using existing task zip",
				slog.Any("err", err), slog.String("tasks.zip_path", zip))
			return nil
		}

		// Otherwise, log an error and return.
		rlog.ErrorAttrs(ctx, "beacon startup ensure: fetch failed and no valid task zip",
			slog.Any("err", err), slog.String("tasks.zip_path", zip))
		return err
	}

	rlog.InfoAttrs(ctx, "beacon startup ensure: task archive downloaded", slog.String("tasks.zip_path", zip))
	return nil
}
