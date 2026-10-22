package gyro

import (
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/x/rlog"
)

// Finalize saves generation and usage data for the execution.
func (r *Runner) Finalize(ctx context.Context, output *task.Output, execErr error) (err error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.finalize",
		trace.WithAttributes(attribute.String("gyro.execution_kind", string(r.kind))),
	)
	defer func() { spanEnd("runner finalization completed", err) }()

	var finalizationErrors []error
	if r.generation != nil {
		persisted, persistErr := r.gyro.persistGeneration(ctx, r.generation, output, execErr, r.providerID, r.modelID)
		if persisted != nil && !persisted.ID.IsZero() {
			r.persisted = persisted
		}
		var finalErr *finalizationError
		if errors.As(persistErr, &finalErr) {
			teltrace.AddSpanEvent(ctx, "gyro.runner.generation.finalization.failed")
			rlog.ErrorAttrs(ctx, "Gyro generation finalization failed", slog.Any("error", finalErr))
			finalizationErrors = append(finalizationErrors, finalErr)
		}
	} else if output != nil && r.kind == execution.UsageOnly {
		usage := executionUsage(output, execErr)
		providerRef := ""
		if !r.providerID.IsZero() {
			providerRef = r.providerID.String()
		}
		if usageErr := r.gyro.db.RecordUsageDelta(ctx, &usage, providerRef, output.Model.Slug); usageErr != nil {
			teltrace.AddSpanEvent(ctx, "gyro.runner.usage_only.accounting.failed")
			rlog.ErrorAttrs(ctx, "Gyro usage-only accounting failed", slog.Any("error", usageErr))
			finalizationErrors = append(finalizationErrors, fmt.Errorf("record usage-only inference usage: %w", usageErr))
		}
	}

	if usageErr := r.recordMCPUsage(ctx); usageErr != nil {
		teltrace.AddSpanEvent(ctx, "gyro.runner.mcp_usage.accounting.failed")
		rlog.ErrorAttrs(ctx, "Gyro MCP usage accounting failed", slog.Any("error", usageErr))
		finalizationErrors = append(finalizationErrors, usageErr)
	}

	return errors.Join(finalizationErrors...)
}

// recordMCPUsage flushes this run's integration deltas through the usage port.
func (r *Runner) recordMCPUsage(ctx context.Context) error {
	if r.toolSet == nil {
		return nil
	}
	usage := r.toolSet.Usage()
	if len(usage) == 0 {
		return nil
	}
	if r.gyro.mcpTools.Usage == nil {
		return ErrMCPUsageRecorderRequired
	}
	if err := r.gyro.mcpTools.Usage.RecordToolUsage(ctx, usage); err != nil {
		return fmt.Errorf("record MCP tool usage: %w", err)
	}
	return nil
}

// executionUsage converts inference output to an aggregate usage delta.
func executionUsage(output *task.Output, execErr error) (usage models.Usage) {
	if output == nil {
		return usage
	}

	usage.Invocations = output.Usage.Invocations
	if execErr != nil {
		usage.Errors = 1
	}
	if latency := output.Latency(); latency > 0 {
		usage.Latency.Update(latency)
	}
	if output.Usage.InputTokens > 0 {
		usage.InputTokens.Update(output.Usage.InputTokens)
	}
	if output.Usage.OutputTokens > 0 {
		usage.OutputTokens.Update(output.Usage.OutputTokens)
	}
	if output.Usage.TotalTokens > 0 {
		usage.TotalTokens.Update(output.Usage.TotalTokens)
	}
	if output.Usage.APICost > 0 {
		usage.APICost.Update(output.Usage.APICost)
	}
	if output.Usage.EnergyCost > 0 {
		usage.EnergyCost.Update(output.Usage.EnergyCost)
	}
	return usage
}
