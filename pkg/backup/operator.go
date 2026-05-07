package backup

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/x/rlog"
)

// ============================================================
// Operator CLI
// ============================================================
//
// Flags for endeavor backup / endeavor restore are mapped into the option structs below;
// RunOperatorBackup and RunOperatorRestore load [config.Config] for blobs and resolve the
// effective Postgres DSN (configuration URL plus optional CLI override).

// OperatorBackupOptions carries endeavor backup subcommand flags.
type OperatorBackupOptions struct {
	// DSN, when non-empty after trimming, overrides the database URL from configuration.
	DSN              string
	OutPath          string
	Stdio            bool
	IncludeMedia     bool
	ValidationReport string
	Quiet            bool
	Verbose          bool
}

// OperatorRestoreOptions carries endeavor restore subcommand flags.
type OperatorRestoreOptions struct {
	// DSN, when non-empty after trimming, overrides the database URL from configuration.
	DSN              string
	InPath           string
	Stdio            bool
	Mode             string
	DryRun           bool
	ValidationReport string
	Quiet            bool
	Verbose          bool
}

// RunOperatorBackup runs the endeavor backup subcommand: loads configuration, resolves the Postgres DSN,
// opens the store and optional blob store when copying media, then runs [Backuper.Run]. For file output,
// the [ValidateReport] returned from Run is written to --validation-report when set and/or printed with
// --verbose; stdio backups cannot produce an on-disk validation report path.
func RunOperatorBackup(ctx context.Context, opts OperatorBackupOptions) error {
	// Remove backup tracing from the context to avoid unnecessary tracing during backup.
	ctx = ContextWithoutBackupTracing(ctx)

	// Load the Endeavor configuration from the default location/environment.
	conf, err := config.Get()
	if err != nil {
		return err
	}

	// Determine the effective DSN, honoring CLI override if provided.
	dsn, err := operatorResolvedDSN(conf, opts.DSN, "backup")
	if err != nil {
		return err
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
	var blobIO BlobReader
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
		slog.Bool(AttrIncludeMedia, opts.IncludeMedia),
		slog.Bool("stdio", opts.Stdio),
		slog.String("out", opts.OutPath),
	)

	// Set up the backup executor with configs and helper objects.
	b := Backuper{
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

// RunOperatorRestore runs the endeavor restore subcommand: loads configuration, resolves the Postgres DSN,
// reads the archive from --in or stdin (materialized by [OpenRestoreArchive]), opens the store and optional
// blob store, then runs [Restorer.Run]. Optional --validation-report JSON and --verbose stderr text reuse the
// validation report produced during restore when available.
func RunOperatorRestore(ctx context.Context, opts OperatorRestoreOptions) error {
	// Remove backup tracing from the context for restore operations.
	ctx = ContextWithoutBackupTracing(ctx)

	// Load configuration settings.
	conf, err := config.Get()
	if err != nil {
		return err
	}

	// Resolve the effective Postgres DSN for the restore operation.
	dsn, err := operatorResolvedDSN(conf, opts.DSN, "restore")
	if err != nil {
		return err
	}

	// Initialize telemetry for restore operation.
	if err := telemetry.Setup(ctx); err != nil {
		return err
	}

	// Ensure that exactly one of --in=PATH or --stdio is specified for the restore source.
	if (opts.InPath == "" && !opts.Stdio) || (opts.InPath != "" && opts.Stdio) {
		return fmt.Errorf("specify exactly one of --in=PATH or --stdio")
	}

	// Open the archive for restoring, buffered from stdin if necessary.
	arc, err := OpenRestoreArchive(opts.InPath, opts.Stdio)
	if err != nil {
		return err
	}
	defer arc.Close()

	// Open the target store for restore.
	st, err := store.Open(dsn)
	if err != nil {
		return err
	}
	defer st.Close()

	// Read manifest data from the restore archive.
	mf, err := ReadManifestFromArchive(arc.RA, arc.Size)
	if err != nil {
		return err
	}

	// Open the blob store if configured; warn and continue if missing but only required for media.
	var bs blobs.Store
	if strings.TrimSpace(conf.Blobs.URI) != "" {
		var oerr error
		bs, oerr = blobs.Open(conf.Blobs)
		if oerr != nil {
			if mf.IncludeMedia {
				return fmt.Errorf("blob store required for media restore: %w", oerr)
			}

			rlog.WarnAttrs(ctx, "endeavor blob store unavailable; continuing without blobs (archive is rows-only)",
				slog.Any("err", oerr),
			)
		}
	}
	if bs != nil {
		defer bs.Close()
	}

	// Parse the restore mode as specified in the options.
	mode, err := parseRestoreMode(opts.Mode)
	if err != nil {
		return err
	}

	// Log the start of the restore operation with its parameters.
	rlog.InfoAttrs(ctx, "endeavor restore started",
		slog.String(AttrMode, opts.Mode),
		slog.Bool(AttrDryRun, opts.DryRun),
		slog.Bool("stdio", opts.Stdio),
		slog.String("in", opts.InPath),
		slog.String("source", arc.Source),
	)

	// Initialize the Restorer with the configured options and logger.
	r := Restorer{
		Store:         st,
		Blobs:         bs,
		Mode:          mode,
		DryRun:        opts.DryRun,
		Logger:        StderrProgress(opts.Quiet),
		ArchiveSource: arc.Source,
	}

	// Run the restore operation; rep captures validation results.
	rep, err := r.Run(ctx, arc.RA, arc.Size)

	// Write the validation report to disk if requested.
	if repPath := strings.TrimSpace(opts.ValidationReport); repPath != "" {
		if werr := writeValidateReportJSON(repPath, rep); werr != nil {
			return werr
		}
	}

	// Handle errors from the core restore operation.
	if err != nil {
		rlog.ErrorAttrs(ctx, "endeavor restore failed", slog.Any("err", err))
		return err
	}

	rlog.InfoAttrs(ctx, "endeavor restore finished")

	// Show validation report on stderr if --verbose is set.
	if opts.Verbose && rep != nil {
		_ = rep.WriteText(os.Stderr)
	}

	return nil
}

// operatorResolvedDSN returns the effective Postgres DSN: non-empty cliDSN after trimming wins,
// otherwise conf.DatabaseURL. It returns an error if the result is empty; op is used in that error
// message ("backup" or "restore").
func operatorResolvedDSN(conf config.Config, cliDSN string, op string) (string, error) {
	dsn := conf.DatabaseURL
	if v := strings.TrimSpace(cliDSN); v != "" {
		dsn = v
	}
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return "", fmt.Errorf("%s: missing Postgres DSN", op)
	}
	return dsn, nil
}

// ============================================================
// Operator archive input
// ============================================================

// RestoreArchive is a seekable view of a restore ZIP plus cleanup (e.g. temp file for stdin).
type RestoreArchive struct {
	RA     io.ReaderAt
	Size   int64
	Source string
	close  func()
}

// Close invokes the archive cleanup callback: closes open files and removes temp paths created for stdin input.
func (a *RestoreArchive) Close() {
	if a == nil || a.close == nil {
		return
	}
	a.close()
	a.close = nil
}

// OpenRestoreArchive prepares a seekable ZIP view for restore. When stdio is true, stdin is fully copied
// into a temporary file because [zip.NewReader] requires [io.ReaderAt]; otherwise inPath is opened directly.
func OpenRestoreArchive(inPath string, stdio bool) (arc *RestoreArchive, err error) {
	if stdio {
		tmp, err := os.CreateTemp("", "endeavor-restore-*.zip")
		if err != nil {
			return nil, err
		}

		if _, err = io.Copy(tmp, os.Stdin); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			return nil, err
		}

		if err = tmp.Close(); err != nil {
			os.Remove(tmp.Name())
			return nil, err
		}

		f, err := os.Open(tmp.Name())
		if err != nil {
			os.Remove(tmp.Name())
			return nil, err
		}

		st, err := f.Stat()
		if err != nil {
			f.Close()
			os.Remove(tmp.Name())
			return nil, err
		}

		name := tmp.Name()
		return &RestoreArchive{
			RA:     f,
			Size:   st.Size(),
			Source: "<stdio>",
			close: func() {
				f.Close()
				os.Remove(name)
			},
		}, nil
	}

	f, err := os.Open(inPath)
	if err != nil {
		return nil, err
	}

	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}

	return &RestoreArchive{
		RA:     f,
		Size:   st.Size(),
		Source: inPath,
		close:  func() { f.Close() },
	}, nil
}

// StderrProgress builds a [ProgressFn] that prints backup/restore stage lines to stderr, or returns nil
// when quiet is true so no progress lines are emitted.
func StderrProgress(quiet bool) ProgressFn {
	if quiet {
		return nil
	}
	return func(stage, table string, current, total int) {
		fmt.Fprintf(os.Stderr, "[%3d/%3d] %-28s … %s\n", current, total, table, stage)
	}
}

// ============================================================
// Operator helpers
// ============================================================

// parseRestoreMode converts a restore subcommand --mode string (case-insensitive, space-trimmed) into a
// [txn.RestoreMode], or returns an error if the value is not recognized.
func parseRestoreMode(s string) (txn.RestoreMode, error) {
	switch strings.TrimSpace(strings.ToLower(s)) {
	case "require-empty":
		return txn.ModeRequireEmpty, nil
	case "truncate-replace":
		return txn.ModeTruncateReplace, nil
	case "upsert":
		return txn.ModeUpsert, nil
	case "skip-existing":
		return txn.ModeSkipExisting, nil
	default:
		return 0, fmt.Errorf("unknown restore mode %q", s)
	}
}

// writeValidateReportJSON writes rep as indented JSON to path. If rep is nil, it returns nil without creating a file.
func writeValidateReportJSON(path string, rep *ValidateReport) error {
	if rep == nil {
		return nil
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return rep.WriteJSON(f)
}
