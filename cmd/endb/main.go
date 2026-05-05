// Command endb streams Endeavor database backups and restores for operators.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/urfave/cli/v2"
	"go.rtnl.ai/endeavor/pkg/backup"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/x/rlog"
)

// main loads optional .env, registers subcommands, and exits non-zero on CLI errors.
func main() {
	_ = godotenv.Load()

	app := cli.NewApp()
	app.Name = "endb"
	app.Usage = "Endeavor database backup and restore"
	app.Commands = []*cli.Command{newBackupCommand(), newRestoreCommand()}
	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

// newBackupCommand defines flags and wiring for `endb backup`.
func newBackupCommand() *cli.Command {
	flags := []cli.Flag{
		databaseURLFlag(),
		&cli.StringFlag{Name: "out", Usage: "write archive to this file path"},
		&cli.BoolFlag{Name: "stdio", Usage: "write archive to stdout"},
		&cli.BoolFlag{Name: "include-media", Value: false, Usage: "include media blob files in the archive (default false; pass --include-media for a full archive with blob payloads)"},
		&cli.StringFlag{Name: "validation-report", Usage: "write ValidateReport JSON to this path"},
		&cli.BoolFlag{Name: "quiet", Aliases: []string{"q"}, Usage: "only errors and final summary"},
		&cli.BoolFlag{Name: "verbose", Aliases: []string{"v"}, Usage: "extra progress and validation text on stderr"},
	}
	return &cli.Command{
		Name:   "backup",
		Usage:  "Write a .endb.zip archive from the configured database",
		Flags:  flags,
		Action: runBackup,
	}
}

// newRestoreCommand defines flags and wiring for `endb restore`.
func newRestoreCommand() *cli.Command {
	flags := []cli.Flag{
		databaseURLFlag(),
		&cli.StringFlag{Name: "in", Usage: "read archive from this file path"},
		&cli.BoolFlag{Name: "stdio", Usage: "read archive from stdin (buffered to a temp file)"},
		&cli.StringFlag{Name: "mode", Value: "require-empty", Usage: "require-empty|truncate-replace|upsert|skip-existing"},
		&cli.BoolFlag{Name: "dry-run", Usage: "validate and parse only; do not modify the database"},
		&cli.StringFlag{Name: "validation-report", Usage: "write ValidateReport JSON to this path"},
		&cli.BoolFlag{Name: "quiet", Aliases: []string{"q"}, Usage: "only errors and final summary"},
		&cli.BoolFlag{Name: "verbose", Aliases: []string{"v"}, Usage: "extra progress and validation text on stderr"},
	}
	return &cli.Command{
		Name:   "restore",
		Usage:  "Load a .endb.zip archive into the configured database",
		Flags:  flags,
		Action: runRestore,
	}
}

// databaseURLFlag is the shared --database-url / -d flag with env fallbacks.
// The value is used only as a runtime DSN override for database operations; it does not
// change process environment variables seen by [config.Get].
func databaseURLFlag() *cli.StringFlag {
	return &cli.StringFlag{
		Name:    "database-url",
		Aliases: []string{"d"},
		Usage:   "Postgres DSN for this run only (overrides ENDEAVOR_DATABASE_URL from config; may be set via DATABASE_URL or ENDEAVOR_DATABASE_URL)",
		EnvVars: []string{"DATABASE_URL", "ENDEAVOR_DATABASE_URL"},
	}
}

// runBackup opens the store, runs [backup.Backuper], and optionally writes a validation report to disk.
func runBackup(c *cli.Context) error {
	// Config + telemetry (CLI suppresses in-package backup spans but keeps structured logs).
	ctx := backup.ContextWithoutBackupTracing(context.Background())
	conf, err := config.Get()
	if err != nil {
		return err
	}
	if err = telemetry.Setup(ctx); err != nil {
		return err
	}
	dsn := resolveDSN(c, conf)

	// Exactly one output sink: file path or stdout.
	outPath := c.String("out")
	stdio := c.Bool("stdio")
	if (outPath == "" && !stdio) || (outPath != "" && stdio) {
		return fmt.Errorf("specify exactly one of --out=PATH or --stdio")
	}

	// Store is always required; blob store only when copying media bytes into the archive.
	st, err := store.Open(dsn)
	if err != nil {
		return err
	}
	defer st.Close()

	var blobIO backup.BlobReader
	var bs blobs.Store
	if c.Bool("include-media") {
		bs, err = blobs.Open(conf.Blobs)
		if err != nil {
			return err
		}
		defer bs.Close()
		blobIO = bs
	}

	// File backup gets post-write validation on disk; stdio streams directly to w.
	var out *os.File
	if outPath != "" {
		out, err = os.Create(outPath)
		if err != nil {
			return err
		}
		defer out.Close()
	}

	w := io.Writer(os.Stdout)
	if out != nil {
		w = out
	}

	// Run the shared pkg/backup pipeline.
	rlog.InfoAttrs(ctx, "endb backup started",
		slog.Bool(backup.AttrIncludeMedia, c.Bool("include-media")),
		slog.Bool("stdio", stdio),
		slog.String("out", outPath),
	)
	b := backup.Backuper{
		Store:         st,
		Blobs:         blobIO,
		IncludeMedia:  c.Bool("include-media"),
		SourceDSNHint: dsn,
		Logger:        stderrProgress(c),
	}
	err = b.Run(ctx, w)
	if err != nil {
		rlog.ErrorAttrs(ctx, "endb backup failed", slog.Any("err", err))
		return err
	}
	rlog.InfoAttrs(ctx, "endb backup finished")

	// Optional validation artifact or stderr summary (skipped for stdio + report path).
	if repPath := c.String("validation-report"); repPath != "" {
		if stdio {
			rlog.WarnAttrs(ctx, "endb validation report not written for stdio backup", slog.String("path", repPath))
		} else if out != nil {
			if werr := writeValidationReportFile(ctx, repPath, out.Name(), c.Bool("verbose")); werr != nil {
				return werr
			}
		}
	} else if c.Bool("verbose") && out != nil {
		if err := printValidationText(out.Name()); err != nil {
			return err
		}
	}
	return nil
}

// runRestore materializes stdin to a temp file when needed, opens the archive, and runs [backup.Restorer].
func runRestore(c *cli.Context) error {
	// Config + telemetry (same env wiring as backup).
	ctx := backup.ContextWithoutBackupTracing(context.Background())
	conf, err := config.Get()
	if err != nil {
		return err
	}
	if err = telemetry.Setup(ctx); err != nil {
		return err
	}
	dsn := resolveDSN(c, conf)

	// Exactly one input source: file path or stdin.
	inPath := c.String("in")
	stdio := c.Bool("stdio")
	if (inPath == "" && !stdio) || (inPath != "" && stdio) {
		return fmt.Errorf("specify exactly one of --in=PATH or --stdio")
	}

	// Open the archive and materialize stdin to a temp file for --stdio.
	arc, err := openRestoreReader(inPath, stdio)
	if err != nil {
		return err
	}
	defer arc.cleanup()

	// Open the store (required). Blob storage is optional for rows-only archives when the blob
	// URI is unset or [blobs.Open] fails; see block below when ENDEAVOR_BLOBS_URI is configured.
	st, err := store.Open(dsn)
	if err != nil {
		return err
	}
	defer st.Close()

	mf, err := backup.ReadManifestFromArchive(arc.ra, arc.size)
	if err != nil {
		return err
	}

	// Open blob storage when configured; a failed open is fatal only if the archive includes media payloads.
	var bs blobs.Store
	if strings.TrimSpace(conf.Blobs.URI) != "" {
		var oerr error
		bs, oerr = blobs.Open(conf.Blobs)
		if oerr != nil {
			if mf.IncludeMedia {
				return fmt.Errorf("blob store required for media restore: %w", oerr)
			}
			rlog.WarnAttrs(ctx, "endb blob store unavailable; continuing without blobs (archive is rows-only)",
				slog.Any("err", oerr),
			)
		}
	}
	if bs != nil {
		defer bs.Close()
	}

	// CLI mode string → typed restore semantics for pkg/backup.
	mode, err := parseRestoreMode(c.String("mode"))
	if err != nil {
		return err
	}

	rlog.InfoAttrs(ctx, "endb restore started",
		slog.String(backup.AttrMode, c.String("mode")),
		slog.Bool(backup.AttrDryRun, c.Bool("dry-run")),
		slog.Bool("stdio", stdio),
		slog.String("in", inPath),
		slog.String("source", arc.source),
	)
	r := backup.Restorer{
		Store:         st,
		Blobs:         bs,
		Mode:          mode,
		DryRun:        c.Bool("dry-run"),
		Logger:        stderrProgress(c),
		ArchiveSource: arc.source,
	}
	rep, err := r.Run(ctx, arc.ra, arc.size)
	if repPath := c.String("validation-report"); repPath != "" {
		if werr := writeValidateReportJSON(repPath, rep); werr != nil {
			return werr
		}
	}
	if err != nil {
		rlog.ErrorAttrs(ctx, "endb restore failed", slog.Any("err", err))
		return err
	}
	rlog.InfoAttrs(ctx, "endb restore finished")
	if c.Bool("verbose") && rep != nil {
		_ = rep.WriteText(os.Stderr)
	}
	return nil
}

// restoreReader holds a seekable view of an archive plus cleanup (temp file for --stdio).
type restoreReader struct {
	ra      io.ReaderAt
	size    int64
	source  string
	cleanup func()
}

// openRestoreReader returns ReaderAt for --in=PATH or materializes stdin to a temp file for --stdio.
func openRestoreReader(inPath string, stdio bool) (r restoreReader, err error) {
	if stdio {
		// Create a temporary file to hold stdin contents, since zip.NewReader requires io.ReaderAt (not a stream).
		tmp, err := os.CreateTemp("", "endb-restore-*.zip")
		if err != nil {
			return r, err
		}

		// Copy entire stdin into the temporary file.
		if _, err = io.Copy(tmp, os.Stdin); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			return r, err
		}

		// Close the temp file so it can be reopened for reading/seeking.
		if err = tmp.Close(); err != nil {
			os.Remove(tmp.Name())
			return r, err
		}

		// Open the temporary file for reading/seeking.
		f, err := os.Open(tmp.Name())
		if err != nil {
			os.Remove(tmp.Name())
			return r, err
		}

		// Get the file stats (to determine size for zip.NewReader).
		st, err := f.Stat()
		if err != nil {
			f.Close()
			os.Remove(tmp.Name())
			return r, err
		}

		// Prepare the reader
		r.ra = f
		r.size = st.Size()
		r.source = "<stdio>"
		r.cleanup = func() {
			f.Close()
			os.Remove(tmp.Name())
		}

		return r, nil
	}

	// Open the input path for reading.
	f, err := os.Open(inPath)
	if err != nil {
		return r, err
	}

	// Get the file stats (to determine size for zip.NewReader).
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return r, err
	}

	// Prepare the reader
	r.ra = f
	r.size = st.Size()
	r.source = inPath
	r.cleanup = func() { f.Close() }

	return r, nil
}

// resolveDSN returns the DSN for opening the store: a CLI override ("--database-url" or "-d") or the
// config's DatabaseURL ("ENDEAVOR_DATABASE_URL" or "DATABASE_URL").
func resolveDSN(c *cli.Context, conf config.Config) string {
	if v := strings.TrimSpace(c.String("database-url")); v != "" {
		return v
	}
	return conf.DatabaseURL
}

// parseRestoreMode maps CLI mode strings to [txn.RestoreMode] values.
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

// stderrProgress returns a simple table/stage printer, or nil when --quiet is set.
func stderrProgress(c *cli.Context) backup.ProgressFn {
	if c.Bool("quiet") {
		return nil
	}
	return func(stage, table string, current, total int) {
		fmt.Fprintf(os.Stderr, "[%3d/%3d] %-28s … %s\n", current, total, table, stage)
	}
}

// writeValidationReportFile validates an on-disk backup path and writes JSON (and optional text) for operators.
func writeValidationReportFile(ctx context.Context, repPath, archivePath string, verbose bool) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}

	// Validate uses ReaderAt over the same path we just backed up to.
	rep, verr := backup.Validate(ctx, f, st.Size(), archivePath)
	if werr := writeValidateReportJSON(repPath, rep); werr != nil {
		return werr
	}
	if verbose && rep != nil {
		_ = rep.WriteText(os.Stderr)
	}
	return verr
}

// printValidationText writes a human-readable validation summary to stderr after a successful file backup.
func printValidationText(archivePath string) (err error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	rep, err := backup.Validate(backup.ContextWithoutBackupTracing(context.Background()), f, st.Size(), archivePath)
	if rep != nil {
		_ = rep.WriteText(os.Stderr)
	}
	return err
}

// writeValidateReportJSON persists rep as indented JSON, or no-ops when rep is nil.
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
