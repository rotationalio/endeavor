//go:build legacy_backup

// FIXME: (v2-store) retained legacy backup CLI; migrate it to storev2 before re-enabling.

package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"go.rtnl.ai/endeavor/pkg/backup"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/x/rlog"
)

// ============================================================
// Operator CLI
// ============================================================
//
// Flags for the retained endeavor backup command are mapped into the option struct below.

// DBBackupOptions carries endeavor backup subcommand flags.
type DBBackupOptions struct {
	DSN              string
	OutPath          string
	Stdio            bool
	IncludeMedia     bool
	ValidationReport string
	Quiet            bool
	Verbose          bool
}

// RunDBBackup runs the endeavor backup subcommand: loads configuration, resolves the Postgres DSN,
// opens the store and optional blob store when copying media, then runs [Backuper.Run]. For file output,
// the [ValidateReport] returned from Run is written to --validation-report when set and/or printed with
// --verbose; stdio backups cannot produce an on-disk validation report path.
func RunDBBackup(ctx context.Context, opts DBBackupOptions) error {
	// Remove backup tracing from the context to avoid unnecessary tracing during backup.
	ctx = backup.ContextWithoutBackupTracing(ctx)

	// Load the Endeavor configuration from the default location/environment.
	conf, err := config.Get()
	if err != nil {
		return err
	}

	// Determine the effective DSN, honoring CLI override if provided.
	dsn, err := conf.ResolveDatabaseDSN(opts.DSN)
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}

	// Initialize telemetry for the operation.
	if err := telemetry.Setup(ctx); err != nil {
		return err
	}

	// Ensure exactly one output mode is selected: either output file or stdio.
	if (opts.OutPath == "" && !opts.Stdio) || (opts.OutPath != "" && opts.Stdio) {
		return fmt.Errorf("specify exactly one of --out=PATH or --stdio")
	}

	// Open the main store for reading backup data.
	st, err := store.Open(dsn)
	if err != nil {
		return err
	}
	defer st.Close()

	// Prepare blob access only if media should be included.
	var blobIO backup.BlobReader
	var bs blobs.Store
	if opts.IncludeMedia {
		bs, err = blobs.Open(conf.Blobs)
		if err != nil {
			return err
		}
		defer bs.Close()
		blobIO = bs
	}

	// If output path is specified, create the output file, otherwise use stdout.
	var out *os.File
	if opts.OutPath != "" {
		out, err = os.Create(opts.OutPath)
		if err != nil {
			return err
		}
		defer out.Close()
	}

	// Select the appropriate writer for backup output.
	w := io.Writer(os.Stdout)
	if out != nil {
		w = out
	}

	// Log the start of the backup operation with key parameters.
	rlog.InfoAttrs(ctx, "endeavor backup started",
		slog.Bool(backup.AttrIncludeMedia, opts.IncludeMedia),
		slog.Bool("stdio", opts.Stdio),
		slog.String("out", opts.OutPath),
	)

	// Set up the backup executor with configs and helper objects.
	b := backup.Backuper{
		Store:         st,
		Blobs:         blobIO,
		IncludeMedia:  opts.IncludeMedia,
		SourceDSNHint: dsn,
		Logger:        StderrProgress(opts.Quiet),
	}

	// Perform the backup to the designated writer, capturing validation results.
	validateRep, err := b.Run(ctx, w)
	if err != nil {
		rlog.ErrorAttrs(ctx, "endeavor backup failed", slog.Any("err", err))
		return err
	}
	rlog.InfoAttrs(ctx, "endeavor backup finished")

	// Warn if a validation report was requested but stdio mode was chosen.
	if strings.TrimSpace(opts.ValidationReport) != "" && opts.Stdio {
		rlog.WarnAttrs(ctx, "endeavor validation report not written for stdio backup",
			slog.String("path", strings.TrimSpace(opts.ValidationReport)))
	}

	// Write the validation report to disk if requested and file output was used.
	if repPath := strings.TrimSpace(opts.ValidationReport); repPath != "" && out != nil {
		if werr := writeValidateReportJSON(repPath, validateRep); werr != nil {
			return werr
		}
	}

	// Show validation report on stderr if --verbose was requested.
	if opts.Verbose && validateRep != nil {
		_ = validateRep.WriteText(os.Stderr)
	}

	return nil
}
