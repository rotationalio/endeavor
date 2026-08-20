package refresh

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//=============================================================================
// Catalog Lifecycle Events
//=============================================================================

// logTransitions emits lifecycle events only after the catalog transaction commits.
func logTransitions(ctx context.Context, integrationID ulid.ULID, transitions []catalog.Transition) {
	for _, transition := range transitions {
		if transition.Revived {
			logRevived(ctx, integrationID, transition.Kind, transition.ID)
			continue
		}
		logDeprecated(ctx, integrationID, transition.Kind, transition.ID)
	}
}

// logDeprecated records that a selected capability is no longer advertised.
func logDeprecated(ctx context.Context, integrationID ulid.ULID, kind catalog.Kind, id ulid.ULID) {
	rlog.WarnAttrs(ctx, "MCP capability marked deprecated",
		slog.String("integration_id", integrationID.String()),
		slog.String("capability_id", id.String()),
		slog.String("kind", string(kind)),
	)
	teltrace.AddSpanEvent(ctx, "mcp.capability.deprecated",
		attribute.String("integration_id", integrationID.String()),
		attribute.String("capability_id", id.String()),
		attribute.String("kind", string(kind)),
	)
}

// logRevived records that an advertised capability is active again.
func logRevived(ctx context.Context, integrationID ulid.ULID, kind catalog.Kind, id ulid.ULID) {
	rlog.InfoAttrs(ctx, "MCP capability revived",
		slog.String("integration_id", integrationID.String()),
		slog.String("capability_id", id.String()),
		slog.String("kind", string(kind)),
	)
	teltrace.AddSpanEvent(ctx, "mcp.capability.revived",
		attribute.String("integration_id", integrationID.String()),
		attribute.String("capability_id", id.String()),
		attribute.String("kind", string(kind)),
	)
}
