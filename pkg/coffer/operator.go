package coffer

// Operator-facing entry points for endeavor coffer subcommands. CLI handlers
// in cmd/endeavor build the option structs below and call the matching
// RunOperator* function, which loads configuration, resolves the Postgres
// DSN, opens the store and keyring, and runs the requested operation.

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/x/rlog"
)

// OperatorRetireKeyOptions carries the endeavor coffer retirekey subcommand flags.
type OperatorRetireKeyOptions struct {
	// DSN, when non-empty after trimming, overrides the database URL from configuration.
	DSN string

	// Generation is the coffer key generation to retire (required).
	Generation int

	// Batch caps the number of rows fetched per re-encryption iteration;
	// when <= 0, [DefaultRetireBatchLimit] is used.
	Batch int

	// DryRun verifies decrypt/re-seal for every row without writing to the
	// database or marking the generation retired.
	DryRun bool

	// SkipConfirm bypasses the interactive metadata-listing + password
	// confirmation step. Intended ONLY for tests; the production CLI
	// always leaves it false so a typo in --generation cannot retire
	// the wrong key without the operator re-supplying its password.
	SkipConfirm bool

	// ConfirmIn / ConfirmOut override the streams used by the
	// confirmation prompt (default [os.Stdin] / [os.Stderr]). Tests set
	// these to a [strings.Reader] / [bytes.Buffer] to drive the flow
	// deterministically; production callers should leave them nil.
	ConfirmIn  io.Reader
	ConfirmOut io.Writer
}

// RunOperatorRetireKey runs the endeavor coffer retirekey subcommand: loads
// configuration, resolves the Postgres DSN, opens the store and keyring,
// then runs [Retire] for opts.Generation. A summary line is written to
// stderr regardless of outcome. Returns an error when retirement could not
// complete; dry-run returns nil on success without flipping retired_at.
func RunOperatorRetireKey(ctx context.Context, opts OperatorRetireKeyOptions) error {
	var (
		conf   config.Config
		dsn    string
		st     store.Store
		kr     *Keyring
		report *RetireReport
		err    error
	)

	if conf, err = config.Get(); err != nil {
		return err
	}

	if dsn, err = conf.ResolvePostgresDSN(opts.DSN); err != nil {
		return fmt.Errorf("coffer retirekey: %w", err)
	}

	if err = telemetry.Setup(ctx); err != nil {
		return err
	}

	if st, err = store.Open(dsn); err != nil {
		return err
	}
	defer st.Close()

	if kr, err = OpenKeyring(ctx, st, conf.Coffer); err != nil {
		return err
	}

	if !opts.SkipConfirm {
		if err = promptRetireConfirmation(ctx, st, conf.Coffer, kr, opts); err != nil {
			return err
		}
	}

	batch := opts.Batch
	if batch <= 0 {
		batch = DefaultRetireBatchLimit
	}

	rlog.InfoAttrs(ctx, "endeavor coffer retirekey started",
		slog.Int("generation", opts.Generation),
		slog.Int("batch", batch),
		slog.Bool("dry_run", opts.DryRun),
	)

	report, err = Retire(ctx, st, kr, opts.Generation, batch, opts.DryRun)
	if report != nil {
		// Summary always goes to stderr so operators see it on both success
		// and failure paths (mirrors backup/restore operator behaviour).
		fmt.Fprintf(os.Stderr, "generation=%d re_encrypted=%d retired=%v failures=%d elapsed=%s\n",
			report.Generation, report.ReEncrypted, report.Retired, len(report.Failures), report.Elapsed)
	}
	if err != nil {
		rlog.ErrorAttrs(ctx, "endeavor coffer retirekey failed",
			slog.Int("generation", opts.Generation),
			slog.Any("err", err),
		)
		return err
	}

	if !opts.DryRun && (report == nil || !report.Retired) {
		// Defensive guard: [Retire] should only return a nil error when the
		// generation was retired (or in dry-run mode); never trust report.
		return fmt.Errorf("%w: generation %d was not retired", ErrRetire, opts.Generation)
	}
	return nil
}

//===========================================================================
// Unexported helpers
//===========================================================================

// promptRetireConfirmation pulls the live coffer key set and asks the
// operator to retype the hex password for the retiring generation before
// any database writes happen. Streams default to [os.Stdin] / [os.Stderr]
// when opts.ConfirmIn / opts.ConfirmOut are nil, matching the rest of the
// operator CLI which writes UI to stderr.
func promptRetireConfirmation(ctx context.Context, st store.CofferStore, cfg config.CofferConfig, kr *Keyring, opts OperatorRetireKeyOptions) error {
	keys, err := st.ListCofferKeys(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRetireListKeys, err)
	}

	out := opts.ConfirmOut
	if out == nil {
		out = os.Stderr
	}
	in := opts.ConfirmIn
	if in == nil {
		in = os.Stdin
	}

	return confirmRetireKey(out, in, keys, cfg, kr.Active().KeyID(), opts.Generation)
}
