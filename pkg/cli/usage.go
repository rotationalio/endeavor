package cli

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
	"go.rtnl.ai/x/stats"
)

// DBFixUsageOptions carries the fix-usage subcommand flags.
type DBFixUsageOptions struct {
	DSN     string
	Verbose bool
}

// RunDBFixUsage resets usage statistics that have invalid values.
func RunDBFixUsage(ctx context.Context, opts DBFixUsageOptions) (err error) {
	var (
		conf    config.Config
		st      *store.Store
		dsn     string
		updated []ulid.ULID
	)

	if conf, err = config.Get(); err != nil {
		return err
	}

	if dsn, err = conf.ResolveDatabaseDSN(opts.DSN); err != nil {
		return fmt.Errorf("fix-usage: %w", err)
	}

	if err = telemetry.Setup(ctx); err != nil {
		return err
	}

	if st, err = store.Open(dsn); err != nil {
		return err
	}
	defer st.Close()

	rlog.InfoAttrs(ctx, "endeavor fix-usage started")

	if err = st.WithTx(ctx, nil, func(tx *store.Txn) error {
		// Retrieve usage rows from the database.
		var (
			cursor tidal.Cursor[*models.Usage]
			usages []*models.Usage
		)
		if cursor, err = tx.ListUsages(filter.New()); err != nil {
			return err
		}
		defer cursor.CloseRows()

		if usages, err = cursor.List(); err != nil {
			return err
		}

		// Reset invalid statistics values.
		for _, usage := range usages {
			if fixed := fixUsage(usage); fixed {
				updated = append(updated, usage.ID)
				if err = tx.UpdateUsage(usage); err != nil {
					return err
				}
			}
		}

		return nil
	}); err != nil {
		rlog.ErrorAttrs(ctx, "endeavor fix-usage failed", slog.Any("error", err))
		return err
	}

	attrs := []slog.Attr{
		slog.Int("updated", len(updated)),
	}
	if opts.Verbose && len(updated) > 0 {
		attrs = append(attrs, slog.Any("usage.ids", updated))
	}
	rlog.InfoAttrs(ctx, "endeavor fix-usage finished", attrs...)
	return nil
}

func fixUsage(usage *models.Usage) (fixed bool) {
	if usage.Latency.Variance() < 0 {
		usage.Latency = stats.Statistics[time.Duration]{}
		fixed = true
	}
	if usage.InputTokens.Variance() < 0 {
		usage.InputTokens = stats.Statistics[int64]{}
		fixed = true
	}
	if usage.OutputTokens.Variance() < 0 {
		usage.OutputTokens = stats.Statistics[int64]{}
		fixed = true
	}
	if usage.TotalTokens.Variance() < 0 {
		usage.TotalTokens = stats.Statistics[int64]{}
		fixed = true
	}
	if usage.APICost.Variance() < 0 {
		usage.APICost = stats.Statistics[float64]{}
		fixed = true
	}
	if usage.EnergyCost.Variance() < 0 {
		usage.EnergyCost = stats.Statistics[float64]{}
		fixed = true
	}
	return fixed
}
