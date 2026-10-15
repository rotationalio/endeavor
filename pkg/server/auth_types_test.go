package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
)

// Verify RetrieveAuthTypeCredential returns the expected credential input markup for
// every available auth type.
func TestRetrieveAuthTypeCredentialRendersAuthType(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	handler := newAuthTypesTestServer(t).RetrieveAuthTypeCredential()

	for authType, expected := range authTypeCredentialExpectations {
		t.Run(authType.String(), func(t *testing.T) {
			req, params := authTypeRequest(authType)
			rec, herr := invokeHandler(t, handler, req, params)
			require.Nil(t, herr)
			require.Equal(t, http.StatusOK, rec.Code)

			out := rec.Body.String()
			for _, fragment := range expected {
				require.Contains(t, out, fragment)
			}
		})
	}
}

// Verify RetrieveAuthTypeCredential rejects auth type path values that cannot be parsed.
func TestRetrieveAuthTypeCredentialRejectsInvalidAuthType(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	handler := newAuthTypesTestServer(t).RetrieveAuthTypeCredential()

	req := htmxGetRequest("/v2/auth-types/not-a-valid-auth-type")
	params := gin.Params{{Key: "auth_type", Value: "not-a-valid-auth-type"}}
	_, herr := invokeHandler(t, handler, req, params)
	require.NotNil(t, herr)
	require.Equal(t, http.StatusBadRequest, herr.Status)
}

// Verify RetrieveAuthTypeCredential returns not found for parsed auth types that are not cached.
func TestRetrieveAuthTypeCredentialNotFoundForUnsupportedAuthType(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	handler := newAuthTypesTestServer(t).RetrieveAuthTypeCredential()

	// Don't allow unsupported auth types to be parsed; oauth2 tokens are opaque
	// to the user so they shouldn't input it anywhere.
	for _, authType := range []auth.Type{auth.TypeUnknown, auth.TypeOAuth2Token} {
		t.Run(authType.String(), func(t *testing.T) {
			req, params := authTypeRequest(authType)
			_, herr := invokeHandler(t, handler, req, params)
			require.NotNil(t, herr)
			require.Equal(t, http.StatusNotFound, herr.Status)
		})
	}
}

// Verify ListAuthTypes returns select options for each provider type's supported auth types.
func TestListAuthTypesRendersAuthTypeOptions(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	handler := newAuthTypesTestServer(t).ListAuthTypes()

	for _, providerType := range api.AvailableProviderTypes {
		t.Run(providerType.String(), func(t *testing.T) {
			req := htmxGetRequest("/v2/auth-types/providers/" + providerType.String())
			params := gin.Params{{Key: "provider_type", Value: providerType.String()}}

			rec, herr := invokeHandler(t, handler, req, params)
			require.Nil(t, herr)
			require.Equal(t, http.StatusOK, rec.Code)

			out := rec.Body.String()
			for _, authType := range providerType.SupportedAuthTypes() {
				if authType == auth.TypeUnknown {
					continue
				}

				require.Contains(t, out, `<option value="`+authType.String()+`">`)
			}
		})
	}
}

// Verify ListAuthTypes rejects provider type path values that cannot be parsed.
func TestListAuthTypesRejectsInvalidProviderType(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	handler := newAuthTypesTestServer(t).ListAuthTypes()

	req := htmxGetRequest("/v2/auth-types/providers/not-a-valid-provider-type")
	params := gin.Params{{Key: "provider_type", Value: "not-a-valid-provider-type"}}
	_, herr := invokeHandler(t, handler, req, params)
	require.NotNil(t, herr)
	require.Equal(t, http.StatusBadRequest, herr.Status)
}

// Verify ListAuthTypes returns not found for parsed provider types that are not cached.
func TestListAuthTypesNotFoundForUnsupportedProviderType(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	handler := newAuthTypesTestServer(t).ListAuthTypes()

	req := htmxGetRequest("/v2/auth-types/providers/" + provider.ProviderTypeMock.String())
	params := gin.Params{{Key: "provider_type", Value: provider.ProviderTypeMock.String()}}
	_, herr := invokeHandler(t, handler, req, params)
	require.NotNil(t, herr)
	require.Equal(t, http.StatusNotFound, herr.Status)
}

var authTypeCredentialExpectations = map[auth.Type][]string{
	auth.TypeAPIKey:             {`name="credential.credentials.api_key"`},
	auth.TypeToken:              {`name="credential.credentials.token"`},
	auth.TypeBasic:              {`name="credential.credentials.username"`, `name="credential.credentials.password"`},
	auth.TypeOAuth2Client:       {`name="credential.credentials.client_id"`, `name="credential.credentials.client_secret"`},
	auth.TypeOpenAIOrganization: {`name="credential.credentials.api_key"`, `name="credential.credentials.organization"`, `name="credential.credentials.project"`},
	auth.TypeNone:               {"No Auth Required."},
}

// newAuthTypesTestServer returns a server with only the HTML renderer needed to
// build cached auth type handlers.
func newAuthTypesTestServer(t *testing.T) *Server {
	t.Helper()

	t.Cleanup(config.Reset)
	require.NoError(t, config.Set(conftest.Config()))
	gin.SetMode(gin.TestMode)

	render, err := web.NewRender(web.Templates())
	require.NoError(t, err)

	engine := gin.New()
	engine.HTMLRender = render

	return &Server{router: engine}
}

// invokeHandler executes a server handler against a prepared gin test context.
func invokeHandler(t *testing.T, handler HandlerFunc, req *http.Request, params gin.Params) (*httptest.ResponseRecorder, *errors.HTTPError) {
	t.Helper()

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	ctx.Params = params

	return rec, handler(context.Background(), ctx)
}

// htmxGetRequest builds an HTMX GET request for handler tests.
func htmxGetRequest(path string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("HX-Request", "true")
	return req
}

// authTypeRequest builds a RetrieveAuthTypeCredential request for the given auth type.
func authTypeRequest(authType auth.Type) (*http.Request, gin.Params) {
	req := htmxGetRequest("/v2/auth-types/" + authType.String())
	return req, gin.Params{{Key: "auth_type", Value: authType.String()}}
}
