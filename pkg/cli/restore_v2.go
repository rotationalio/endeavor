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
	storev2 "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/x/rlog"
)

// DBRestoreOptions carries the v2 restore subcommand flags.
type DBRestoreOptions struct {
	DSN              string
	InPath           string
	Stdio            bool
	Mode             string
	DryRun           bool
	ValidationReport string
	Quiet            bool
	Verbose          bool
}

// RunDBRestore restores a legacy v1-format archive into an empty storev2
// database. The archive reader and translator understand both foo.jsonl and
// foo_v1.jsonl member names; no live v1 store is opened.
func RunDBRestore(ctx context.Context, opts DBRestoreOptions) error {
	ctx = backup.ContextWithoutBackupTracing(ctx)

	conf, err := config.Get()
	if err != nil {
		return err
	}
	dsn, err := conf.ResolveDatabaseDSN(opts.DSN)
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	if err := telemetry.Setup(ctx); err != nil {
		return err
	}
	if (opts.InPath == "" && !opts.Stdio) || (opts.InPath != "" && opts.Stdio) {
		return fmt.Errorf("specify exactly one of --in=PATH or --stdio")
	}

	mode := strings.TrimSpace(strings.ToLower(opts.Mode))
	if mode != "" && mode != "require-empty" {
		return fmt.Errorf("v2 restore supports only --mode=require-empty")
	}

	arc, err := OpenRestoreArchive(opts.InPath, opts.Stdio)
	if err != nil {
		return err
	}
	defer arc.Close()

	manifest, err := backup.ReadManifestFromArchive(arc.RA, arc.Size)
	if err != nil {
		return err
	}

	var bs blobs.Store
	if strings.TrimSpace(conf.Blobs.URI) != "" {
		bs, err = blobs.Open(conf.Blobs)
		if err != nil {
			if manifest.IncludeMedia {
				return fmt.Errorf("blob store required for media restore: %w", err)
			}
			rlog.WarnAttrs(ctx, "endeavor blob store unavailable; continuing without blobs",
				slog.Any("error", err),
			)
		}
	}
	if bs != nil {
		defer bs.Close()
	}

	st, err := storev2.Open(dsn)
	if err != nil {
		return err
	}
	defer st.Close()

	rlog.InfoAttrs(ctx, "endeavor restore started",
		slog.String(backup.AttrMode, "require-empty"),
		slog.Bool(backup.AttrDryRun, opts.DryRun),
		slog.String(backup.AttrTargetVersion, "v2"),
		slog.Bool("stdio", opts.Stdio),
		slog.String("in", opts.InPath),
		slog.String("source", arc.Source),
	)

	r := backup.RestorerV2{
		Store:         st,
		Blobs:         bs,
		DryRun:        opts.DryRun,
		Logger:        StderrProgress(opts.Quiet),
		ArchiveSource: arc.Source,
	}
	rep, err := r.Run(ctx, arc.RA, arc.Size)

	if reportPath := strings.TrimSpace(opts.ValidationReport); reportPath != "" {
		if writeErr := writeValidateReportJSON(reportPath, rep); writeErr != nil {
			return writeErr
		}
	}
	if err != nil {
		rlog.ErrorAttrs(ctx, "endeavor restore failed", slog.Any("error", err))
		return err
	}
	if opts.Verbose && rep != nil {
		_ = rep.WriteText(os.Stderr)
	}
	rlog.InfoAttrs(ctx, "endeavor restore finished")
	return nil
}

// RestoreArchive is a seekable view of a restore ZIP plus cleanup.
type RestoreArchive struct {
	RA     io.ReaderAt
	Size   int64
	Source string
	close  func()
}

func (a *RestoreArchive) Close() {
	if a == nil || a.close == nil {
		return
	}
	a.close()
	a.close = nil
}

// OpenRestoreArchive materializes stdin to a temporary file because zip.NewReader
// requires random access.
func OpenRestoreArchive(inPath string, stdio bool) (*RestoreArchive, error) {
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
		name := tmp.Name()
		f, err := os.Open(name)
		if err != nil {
			os.Remove(name)
			return nil, err
		}
		st, err := f.Stat()
		if err != nil {
			f.Close()
			os.Remove(name)
			return nil, err
		}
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

func StderrProgress(quiet bool) backup.ProgressFn {
	if quiet {
		return nil
	}
	return func(stage, table string, current, total int) {
		fmt.Fprintf(os.Stderr, "[%3d/%3d] %-28s … %s\n", current, total, table, stage)
	}
}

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
