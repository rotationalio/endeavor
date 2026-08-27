package api_test

// Unit tests for APIv2 integration types.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Integration Validation
//=============================================================================

// TestIntegrationValidate verifies integration create and update validation rules.
func TestIntegrationValidate(t *testing.T) {
	t.Run("validate calls dto read only checks", func(t *testing.T) {
		integration := &api.Integration{
			DTO:      api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
			Name:     "Example",
			Endpoint: "https://example.com/mcp",
		}
		errtest.RequireValidationFields(t, integration.Validate(http.MethodPost), "id", "created", "modified")
	})

	t.Run("create requires name and endpoint", func(t *testing.T) {
		errtest.RequireValidationFields(t, (&api.Integration{}).Validate(http.MethodPost), "name", "endpoint")
	})

	t.Run("update requires status", func(t *testing.T) {
		integration := &api.Integration{Name: "Example", Endpoint: "https://example.com/mcp"}
		errtest.RequireValidationFields(t, integration.Validate(http.MethodPut), "status")
	})
}

// Editable request validation accepts omitted fields and empty credentials for
// dynamic registration while rejecting credentials without a client ID.
func TestIntegrationRequestValidation(t *testing.T) {
	require.NoError(t, (&api.IntegrationRequest{}).Validate())
	errtest.RequireValidationFields(t, (&api.IntegrationRequest{}).ValidateCreate(), "name", "endpoint")

	endpoint := "http://127.0.0.1:5000/mcp"
	require.NoError(t, (&api.IntegrationRequest{Endpoint: &endpoint}).Validate())

	invalidEndpoint := "not a URL"
	errtest.RequireValidationFields(t,
		(&api.IntegrationRequest{Endpoint: &invalidEndpoint}).Validate(),
		"endpoint",
	)

	gopherEndpoint := "gopher://example.gopher/"
	errtest.RequireValidationFields(t,
		(&api.IntegrationRequest{Endpoint: &gopherEndpoint}).Validate(),
		"endpoint",
	)

	empty := ""
	errtest.RequireValidationFields(t,
		(&api.IntegrationRequest{Name: &empty, Endpoint: &empty}).Validate(),
		"name", "endpoint",
	)
	require.NoError(t, (&api.IntegrationRequest{Credentials: &api.OAuthCredentials{}}).Validate())
	errtest.RequireValidationFields(t,
		(&api.IntegrationRequest{
			Credentials: &api.OAuthCredentials{ClientSecret: "secret"},
		}).Validate(),
		"credentials.clientId",
	)
}

//=============================================================================
// Integration Conversions
//=============================================================================

// TestIntegrationModelRoundTrip verifies conversion of integration metadata and capabilities.
func TestIntegrationModelRoundTrip(t *testing.T) {
	created := fields.TimeNow()
	store := &models.Integration{
		BaseModel:       tidal.BaseModel{ID: ulid.Make(), Created: created, Modified: created},
		Meta:            mustJSONB(t, map[string]any{"team": "platform"}),
		Name:            "Example",
		Endpoint:        nullableString("https://example.com/mcp"),
		ProtocolVersion: nullableString("2025-03-26"),
		Capabilities: &models.Capabilities{
			Completions:  mustJSONB(t, map[string]any{"enabled": true}),
			Experimental: mustJSONB(t, map[string]any{"feature": "x"}),
			Logging:      mustJSONB(t, map[string]any{"enabled": true}),
			Prompts:      &models.PromptCapability{ListChanged: true},
			Resources:    &models.ResourceCapability{ListChanged: true, Subscribe: true},
			Tools:        &models.ToolCapability{ListChanged: true},
		},
		ServerInfo:   mustJSONB(t, map[string]any{"name": "server"}),
		Instructions: nullableString("Use the tools carefully."),
		Status:       types.StatusConnected,
		LastRefresh:  created,
	}

	out, err := api.NewIntegration(store)
	require.NoError(t, err)
	require.Equal(t, store.ID, out.ID)
	encoded, err := json.Marshal(out)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), `"credentials"`)
	require.Contains(t, string(encoded), `"oauthConfigured":false`)
	require.Contains(t, string(encoded), `"lastRefresh"`)
	require.Equal(t, created.Time(), out.LastRefresh)
	require.Equal(t, "platform", out.Meta["team"])
	require.Equal(t, true, out.Capabilities.Prompts.ListChanged)
	require.Equal(t, true, out.Capabilities.Resources.Subscribe)
	require.Equal(t, "server", out.ServerInfo["name"])

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, store.Equal(back))
}

// Applying a partial request changes only explicit editable values and leaves
// discovered and authentication-owned state intact.
func TestIntegrationRequestMergePreservesInternalState(t *testing.T) {
	model := &models.Integration{
		Name:            "Original",
		Endpoint:        nullableString("https://old.example/mcp"),
		ProtocolVersion: nullableString("2025-03-26"),
		Instructions:    nullableString("Keep me"),
		Status:          types.StatusConnected,
		AuthType:        auth.TypeOAuth2Token,
		LastRefresh:     fields.TimeNow(),
	}
	name := "Updated"

	(&api.IntegrationRequest{Name: &name}).Merge(model)

	require.Equal(t, "Updated", model.Name)
	require.Equal(t, "https://old.example/mcp", model.Endpoint.String)
	require.Equal(t, "2025-03-26", model.ProtocolVersion.String)
	require.Equal(t, "Keep me", model.Instructions.String)
	require.Equal(t, types.StatusConnected, model.Status)
	require.Equal(t, auth.TypeOAuth2Token, model.AuthType)
	require.False(t, model.LastRefresh.IsZero())
}

//=============================================================================
// Integration List Wrappers
//=============================================================================

// TestIntegrationListAndDetail verifies integration collection and detail wrappers.
func TestIntegrationListAndDetail(t *testing.T) {
	store := &models.Integration{Name: "Example", Endpoint: nullableString("https://example.com/mcp")}
	store.ID = ulid.Make()
	page := paging.NewPage(&paging.PageQuery{PageSize: 10, Offset: 2})

	list, err := api.NewIntegrationList([]*models.Integration{store}, page)
	require.NoError(t, err)
	require.Equal(t, page, list.Page)
	require.Len(t, list.Integrations, 1)

	detail, err := api.NewIntegrationDetail(store, nil, nil, nil)
	require.NoError(t, err)
	require.Equal(t, store.ID, detail.ID)
	require.Empty(t, detail.Prompts)
	require.Empty(t, detail.Resources)
	require.Empty(t, detail.Tools)
}

//=============================================================================
// Test Helpers
//=============================================================================

func mustJSONB(t *testing.T, value any) fields.NullJSONB {
	t.Helper()

	var out fields.NullJSONB
	require.NoError(t, out.MarshalFrom(value))
	return out
}

func nullableString(value string) (out sql.NullString) {
	return sql.NullString{String: value, Valid: value != ""}
}
