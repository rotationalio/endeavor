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
	v1postgres "go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	storev2 "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/x/rlog"
)

// Required v1 schema migration level for v2 flows; needs to be 15 in order to
// ensure the v1 tables are renamed before the v2 tables are created.
const minV1MigrationForV2Flows = 15

// ============================================================
// Operator CLI
// ============================================================
//
// Flags for endeavor backup / endeavor restore are mapped into the option structs below;
// RunOperatorBackup and RunOperatorRestore load [config.Config] for blobs and resolve the
// effective Postgres DSN (configuration URL plus optional CLI override).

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

// DBRestoreOptions carries endeavor restore subcommand flags.
type DBRestoreOptions struct {
	DSN              string
	InPath           string
	Stdio            bool
	Mode             string
	ToVersion        string
	DryRun           bool
	ValidationReport string
	Quiet            bool
	Verbose          bool
}

// DBMigrateV1ToV2Options carries endeavor db migrate-v1-to-v2 flags.
type DBMigrateV1ToV2Options struct {
	DSN          string
	IncludeMedia bool
	Quiet        bool
	Verbose      bool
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

// RunDBRestore runs the endeavor restore subcommand: loads configuration, resolves the Postgres DSN,
// reads the archive from --in or stdin (materialized by [OpenRestoreArchive]), opens the store and optional
// blob store, then runs [Restorer.Run]. Optional --validation-report JSON and --verbose stderr text reuse the
// validation report produced during restore when available.
func RunDBRestore(ctx context.Context, opts DBRestoreOptions) error {
	// Remove backup tracing from the context for restore operations.
	ctx = backup.ContextWithoutBackupTracing(ctx)

	// Load configuration settings.
	conf, err := config.Get()
	if err != nil {
		return err
	}

	// Resolve the effective Postgres DSN for the restore operation.
	dsn, err := conf.ResolveDatabaseDSN(opts.DSN)
	if err != nil {
		return fmt.Errorf("restore: %w", err)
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

	// Read manifest data from the restore archive.
	mf, err := backup.ReadManifestFromArchive(arc.RA, arc.Size)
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

	// Parse the restore target version as specified in the options.
	var targetVersion string
	switch strings.TrimSpace(strings.ToLower(opts.ToVersion)) {
	case "", v1TargetVersion:
		targetVersion = v1TargetVersion
	case v2TargetVersion:
		targetVersion = v2TargetVersion
	default:
		return fmt.Errorf("unknown restore target version %q", opts.ToVersion)
	}

	// Parse the restore mode as specified in the options.
	mode, err := parseRestoreMode(opts.Mode)
	if err != nil {
		return err
	}
	if targetVersion == v2TargetVersion && mode != txn.ModeRequireEmpty {
		return fmt.Errorf("restore --to-version=%s supports only --mode=require-empty", v2TargetVersion)
	}

	// Log the start of the restore operation with its parameters.
	rlog.InfoAttrs(ctx, "endeavor restore started",
		slog.String(backup.AttrMode, opts.Mode),
		slog.Bool(backup.AttrDryRun, opts.DryRun),
		slog.String(backup.AttrTargetVersion, targetVersion),
		slog.Bool("stdio", opts.Stdio),
		slog.String("in", opts.InPath),
		slog.String("source", arc.Source),
	)

	var rep *backup.ValidateReport
	switch targetVersion {
	case v1TargetVersion:
		// Open the target v1 store for restore.
		st, openErr := store.Open(dsn)
		if openErr != nil {
			return openErr
		}
		defer st.Close()

		r := backup.Restorer{
			Store:         st,
			Blobs:         bs,
			Mode:          mode,
			DryRun:        opts.DryRun,
			Logger:        StderrProgress(opts.Quiet),
			ArchiveSource: arc.Source,
		}
		rep, err = r.Run(ctx, arc.RA, arc.Size)

	case v2TargetVersion:
		// Open and close the v1 store first so Postgres v1 migrations are
		// applied before v2 restore, then open the v2 store.
		v1Store, openErr := store.Open(dsn)
		if openErr != nil {
			return openErr
		}
		if verifyErr := ensurePostgresV1MigrationLevel(ctx, v1Store, minV1MigrationForV2Flows); verifyErr != nil {
			v1Store.Close()
			return verifyErr
		}
		if closeErr := v1Store.Close(); closeErr != nil {
			return closeErr
		}

		st, openErr := storev2.Open(dsn)
		if openErr != nil {
			return openErr
		}
		defer st.Close()

		r := backup.RestorerV2{
			Store:         st,
			Blobs:         bs,
			DryRun:        opts.DryRun,
			Logger:        StderrProgress(opts.Quiet),
			ArchiveSource: arc.Source,
		}
		rep, err = r.Run(ctx, arc.RA, arc.Size)
	default:
		return fmt.Errorf("unhandled restore target version %q", targetVersion)
	}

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

// RunDBMigrateV1ToV2 creates a temporary v1 backup archive, then restores translated
// rows into v2 from that archive.
func RunDBMigrateV1ToV2(ctx context.Context, opts DBMigrateV1ToV2Options) error {
	tmp, err := os.CreateTemp("", "endeavor-v1-to-v2-*.endb.zip")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()

	if err = tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	defer os.Remove(tmpPath)

	rlog.InfoAttrs(ctx, "endeavor db migrate-v1-to-v2 started",
		slog.Bool(backup.AttrIncludeMedia, opts.IncludeMedia),
		slog.String("archive", tmpPath),
	)

	if err = RunDBBackup(ctx, DBBackupOptions{
		DSN:          opts.DSN,
		OutPath:      tmpPath,
		IncludeMedia: opts.IncludeMedia,
		Quiet:        opts.Quiet,
		Verbose:      opts.Verbose,
	}); err != nil {
		rlog.ErrorAttrs(ctx, "endeavor db migrate-v1-to-v2 backup step failed", slog.Any("err", err))
		return err
	}

	if err = RunDBRestore(ctx, DBRestoreOptions{
		DSN:       opts.DSN,
		InPath:    tmpPath,
		Mode:      "require-empty",
		ToVersion: "v2",
		DryRun:    false,
		Quiet:     opts.Quiet,
		Verbose:   opts.Verbose,
	}); err != nil {
		rlog.ErrorAttrs(ctx, "endeavor db migrate-v1-to-v2 restore step failed", slog.Any("err", err))
		return err
	}

	rlog.InfoAttrs(ctx, "endeavor db migrate-v1-to-v2 finished")
	return nil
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
func StderrProgress(quiet bool) backup.ProgressFn {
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

const (
	v1TargetVersion = "v1"
	v2TargetVersion = "v2"
)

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

// ensurePostgresV1MigrationLevel enforces minimum v1 schema migration level for Postgres-backed flows.
// Non-Postgres stores are ignored.
func ensurePostgresV1MigrationLevel(ctx context.Context, st store.Store, min int) error {
	pg, ok := st.(*v1postgres.Store)
	if !ok || min <= 0 {
		return fmt.Errorf("v1 postgres store and minimum migration level required for migration check")
	}

	maxID, err := pg.MaxMigrationID(ctx)
	if err != nil {
		return fmt.Errorf("v1 migration check failed: %w", err)
	}
	if maxID < min {
		return fmt.Errorf("v1 schema migration too old: require migrations_v1 >= %d, got %d", min, maxID)
	}
	return nil
}

// writeValidateReportJSON writes rep as indented JSON to path. If rep is nil, it returns nil without creating a file.
func writeValidateReportJSON(path string, rep *backup.ValidateReport) error {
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
