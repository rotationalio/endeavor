package refresh

import (
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	store "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

var tracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/mcp/refresh")

// Refresher synchronizes one integration's persisted capabilities.
type Refresher interface {
	Refresh(context.Context, ulid.ULID) error
}

// Returns the current catalog for one persisted integration.
type DiscoverCatalog func(context.Context, *models.Integration) (*catalog.Snapshot, error)

// Maps a refresh error to the integration status to persist.
type StatusMapper func(error) types.Status

// Service synchronizes remote MCP capabilities into the persistence cache.
type Service struct {
	storage  store.Storage
	discover DiscoverCatalog
	status   StatusMapper
}

var _ Refresher = (*Service)(nil)

// New constructs a capability refresh service.
func New(storage store.Storage, discover DiscoverCatalog, status StatusMapper) *Service {
	return &Service{storage: storage, discover: discover, status: status}
}

// Refresh discovers capabilities and reconciles them with the persisted
// integration snapshot, ensuring that errors are persisted as integration status.
func (r *Service) Refresh(ctx context.Context, integrationID ulid.ULID) (err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.integration.refresh", trace.WithAttributes(
		attribute.String("mcp.integration_id", integrationID.String()),
	))
	defer func() {
		if err != nil && r.storage != nil && r.status != nil {
			if statusErr := r.storage.SetIntegrationStatus(ctx, integrationID, r.status(err)); statusErr != nil {
				rlog.WarnAttrs(ctx, "MCP integration status update failed",
					slog.String("integration_id", integrationID.String()),
					slog.String("error", statusErr.Error()),
				)
			}
		}
		end("MCP integration capabilities refreshed", err)
	}()

	if r.storage == nil {
		return fmt.Errorf("mcp refresh: storage is required")
	}
	if r.discover == nil {
		return fmt.Errorf("mcp refresh: catalog discovery is required")
	}

	integration, err := r.storage.RetrieveIntegration(ctx, integrationID)
	if err != nil {
		return err
	}
	if integration == nil || !integration.Endpoint.Valid || integration.Endpoint.String == "" {
		return fmt.Errorf("mcp refresh: integration %s not found", integrationID)
	}

	discovered, err := r.discover(ctx, integration)
	if err != nil {
		status := types.StatusUnknown
		if r.status != nil {
			status = r.status(err)
		}
		if status == types.StatusAuthRequired || status == types.StatusRegRequired {
			message := "MCP refresh paused until authorization"
			if status == types.StatusRegRequired {
				message = "MCP refresh paused until OAuth client registration"
			}
			if statusErr := r.storage.SetIntegrationStatus(ctx, integrationID, status); statusErr != nil {
				rlog.WarnAttrs(ctx, "MCP integration status update failed",
					slog.Any("error", statusErr),
					slog.String("integration_id", integrationID.String()),
				)
			}
			rlog.WarnAttrs(ctx, message,
				slog.String("integration_id", integrationID.String()),
			)
			return nil
		}
		return err
	}
	if discovered == nil {
		return fmt.Errorf("mcp refresh: client returned no catalog")
	}

	stored, err := r.storage.LoadCatalog(ctx, integrationID)
	if err != nil {
		return err
	}

	plan, err := catalog.BuildPlan(stored, *discovered)
	if err != nil {
		return err
	}

	if err := r.storage.ApplyCatalog(ctx, integrationID, plan); err != nil {
		return err
	}

	logTransitions(ctx, integrationID, plan.Transitions)
	return nil
}
