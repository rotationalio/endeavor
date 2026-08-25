package mcp

import (
	"context"

	"fmt"
	"log/slog"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/oauth"
	store "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//=============================================================================
// Resolver
//=============================================================================

// Loads persisted MCP selections and builds request-local providers.
type CapabilityResolver struct {
	storage store.Storage
	oauth   OAuthHTTPClientFactory
}

var _ CapabilitiesFactory = (*CapabilityResolver)(nil)

// Constructs the capability-resolution service boundary.
func NewResolver(storage store.Storage, oauth OAuthHTTPClientFactory) *CapabilityResolver {
	return &CapabilityResolver{
		storage: storage,
		oauth:   oauth,
	}
}

// Loads the persisted selection and returns a provider containing only active
// tools.
func (r *CapabilityResolver) ResolveProvider(ctx context.Context, scope ProviderScope) (provider capabilities.Provider, err error) {
	scopeAttrs := make([]attribute.KeyValue, 0, 2)
	if scope.ExperimentID.Valid {
		scopeAttrs = append(scopeAttrs, attribute.String("mcp.experiment_id", scope.ExperimentID.ULID.String()))
	}
	if scope.ReleaseID.Valid {
		scopeAttrs = append(scopeAttrs, attribute.String("mcp.release_id", scope.ReleaseID.ULID.String()))
	}
	if scope.Capabilities != nil {
		scopeAttrs = append(scopeAttrs,
			attribute.Int("mcp.task_tool_count", len(scope.Capabilities.Tools)),
			attribute.Int("mcp.task_resource_count", len(scope.Capabilities.Resources)),
			attribute.Int("mcp.task_prompt_count", len(scope.Capabilities.Prompts)),
		)
	}
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.resolve_capabilities", trace.WithAttributes(scopeAttrs...))
	defer func() {
		if err != nil {
			rlog.ErrorAttrs(ctx, "MCP capability resolution failed", slog.Any("error", err))
		}
		end("MCP capabilities resolved", err)
	}()

	// Validate the resolver and require exactly one selection scope.
	if r.storage == nil {
		return nil, fmt.Errorf("mcp: storage is required")
	}

	scopeCount := 0
	if scope.ExperimentID.Valid {
		scopeCount++
	}
	if scope.ReleaseID.Valid {
		scopeCount++
	}
	if scope.Capabilities != nil {
		scopeCount++
	}
	if scopeCount != 1 {
		return nil, fmt.Errorf("mcp: exactly one capability scope is required")
	}

	// Load the persisted integration and tool selection.
	selection, err := r.storage.LoadSelection(ctx, store.ScopeRef{
		ExperimentID: scope.ExperimentID,
		ReleaseID:    scope.ReleaseID,
		Capabilities: scope.Capabilities,
	})
	if err != nil {
		return nil, err
	}

	// Index integrations so selected tools can resolve their endpoint quickly.
	integrations := make(map[ulid.ULID]*models.Integration, len(selection.Integrations))
	for _, integration := range selection.Integrations {
		if integration != nil {
			integrations[integration.ID] = integration
		}
	}

	// Build one client per integration and retain only selected active tools.
	clients := make(map[ulid.ULID]*Client)
	selected := make([]SelectedTool, 0, len(selection.Tools))
	for _, tool := range selection.Tools {
		if tool == nil || tool.IsDeprecated {
			continue
		}

		if tool.IntegrationID.IsZero() {
			return nil, fmt.Errorf("mcp: tool %s has no integration", tool.ID)
		}

		integration := integrations[tool.IntegrationID]
		if integration == nil || !integration.Endpoint.Valid || integration.Endpoint.String == "" {
			return nil, fmt.Errorf("%w: %s", ErrIntegrationNotFound, tool.IntegrationID)
		}

		if _, exists := clients[integration.ID]; !exists {
			httpClient, err := integrationHTTPClient(ctx, integration, r.oauth)
			if err != nil {
				return nil, err
			}

			client, err := NewClient(ctx, ConnectionConfig{
				IntegrationID: integration.ID,
				Endpoint:      integration.Endpoint.String,
			}, httpClient)
			if err != nil {
				return nil, err
			}

			clients[integration.ID] = client
		}

		selected = append(selected, SelectedTool{
			ID:            tool.ID,
			IntegrationID: tool.IntegrationID,
			MCPName:       tool.Name,
			Description:   tool.Description.String,
			InputSchema:   schemaJSON(tool.InputSchema),
			OutputSchema:  schemaJSON(tool.OutputSchema),
		})
	}

	// Return a provider containing the resolved clients and active tools.
	provider = NewToolProvider(clients, selected)

	teltrace.AddSpanEvent(ctx, "mcp.capabilities.resolved",
		attribute.Int("mcp.selected_tool_count", len(selected)),
		attribute.Int("mcp.integration_count", len(clients)),
	)
	return provider, nil
}

//=============================================================================
// OAuth Contracts
//=============================================================================

// OAuthHTTPClientFactory creates an HTTP client backed by an integration's
// durable OAuth grant.
type OAuthHTTPClientFactory interface {
	HTTPClient(context.Context, oauth.Owner, string) (*http.Client, error)
}

// OAuthManager configures registrations and creates clients from durable grants.
type OAuthManager interface {
	OAuthHTTPClientFactory
	Configure(context.Context, oauth.Owner, oauth.ClientConfig) error
	NewProtectedResourceProbe(*http.Client) *oauth.ProtectedResourceProbe
}

//=============================================================================
// Client Construction
//=============================================================================

// integrationHTTPClient returns an OAuth-backed client when the integration has
// a durable grant, and the default anonymous client otherwise.
func integrationHTTPClient(ctx context.Context, integration *models.Integration, oauthFactory OAuthHTTPClientFactory) (*http.Client, error) {
	switch integration.AuthType {
	case auth.TypeOAuth2Client, auth.TypeOAuth2Token:
		if oauthFactory == nil {
			return nil, ErrOAuthUnavailable
		}

		client, err := oauthFactory.HTTPClient(ctx, oauth.Owner{
			Kind: oauth.OwnerKindIntegration,
			ID:   integration.ID,
		}, integration.Endpoint.String)
		if err != nil {
			mapped := mapOAuthError(err)
			errorCode := "oauth_failed"
			switch {
			case errors.Is(mapped, ErrOAuthRequired):
				errorCode = "authorization_required"
			case errors.Is(mapped, ErrRegistrationRequired):
				errorCode = "registration_required"
			}
			rlog.WarnAttrs(ctx, "MCP OAuth HTTP client unavailable",
				slog.String("integration_id", integration.ID.String()),
				slog.String("error_code", errorCode),
			)
			return nil, mapped
		}

		return client, nil
	default:
		return http.DefaultClient, nil
	}
}

//=============================================================================
// Schema Helpers
//=============================================================================

// schemaJSON copies stored JSON so callers cannot change the model-backed value.
func schemaJSON(schema *models.Schema) []byte {
	if schema == nil || !schema.Data.Valid {
		return nil
	}
	return append([]byte(nil), schema.Data.String...)
}
