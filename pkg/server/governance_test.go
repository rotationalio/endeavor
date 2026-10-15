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
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/web"
)

// governancePolicyTypeFormExpectations maps each available policy type to HTML
// fragments expected in its form partial.
var governancePolicyTypeFormExpectations = map[enum.PolicyType][]string{
	enum.PolicyTypeLicense: {
		"Restrict models by license includes and excludes.",
		"Includes",
		`placeholder="MIT, Apache-2.0"`,
		"Excludes",
		`placeholder="proprietary, commercial"`,
	},
	enum.PolicyTypeModel: {
		"Restrict models by size, context, and cost constraints.",
		"Model size (billions of parameters)",
		`placeholder="e.g. 7"`,
		"Context size (tokens)",
		`placeholder="e.g. 8192"`,
		"Token cost per million ($)",
		`placeholder="e.g. 0.5"`,
		`placeholder="e.g. 5.0"`,
	},
}

// TestListGovernancePolicyTypesRendersPolicyTypeOptions verifies the cached HTMX
// handler returns a select element with an option for each supported policy type.
func TestListGovernancePolicyTypesRendersPolicyTypeOptions(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	handler := newGovernanceTestServer(t).ListGovernancePolicyTypes()

	rec, herr := invokeGovernanceHandler(t, handler, governanceHTMXGetRequest("/v2/models/governance/types"), nil)
	require.Nil(t, herr)
	require.Equal(t, http.StatusOK, rec.Code)

	out := rec.Body.String()
	for _, policyType := range api.AvailablePolicyTypes {
		require.Contains(t, out, `<option value="`+policyType.String()+`">`+policyType.DisplayName()+`</option>`)
	}
}

// TestRetrieveGovernancePolicyTypeFormRendersPolicyType verifies each available
// policy type form partial includes its description and constraint fields.
func TestRetrieveGovernancePolicyTypeFormRendersPolicyType(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	handler := newGovernanceTestServer(t).RetrieveGovernancePolicyTypeForm()

	for _, policyType := range api.AvailablePolicyTypes {
		t.Run(policyType.String(), func(t *testing.T) {
			req, params := governancePolicyTypeRequest(policyType)
			rec, herr := invokeGovernanceHandler(t, handler, req, params)
			require.Nil(t, herr)
			require.Equal(t, http.StatusOK, rec.Code)

			out := rec.Body.String()
			for _, fragment := range governancePolicyTypeFormExpectations[policyType] {
				require.Contains(t, out, fragment)
			}
		})
	}
}

// TestRetrieveGovernancePolicyTypeFormErrors verifies invalid and unsupported policy
// type path values return the expected HTTP error status.
func TestRetrieveGovernancePolicyTypeFormErrors(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	handler := newGovernanceTestServer(t).RetrieveGovernancePolicyTypeForm()

	tests := []struct {
		typeParam  string
		wantStatus int
	}{
		{typeParam: "not-a-valid-policy-type", wantStatus: http.StatusBadRequest},
		{typeParam: enum.PolicyTypeUnknown.String(), wantStatus: http.StatusNotFound},
	}

	for _, tc := range tests {
		req := governanceHTMXGetRequest("/v2/models/governance/types/" + tc.typeParam)
		params := gin.Params{{Key: "type", Value: tc.typeParam}}
		_, herr := invokeGovernanceHandler(t, handler, req, params)
		require.NotNil(t, herr)
		require.Equal(t, tc.wantStatus, herr.Status)
	}
}

// newGovernanceTestServer returns a server with only the HTML renderer needed to
// exercise cached governance HTMX handlers without a database or auth middleware.
func newGovernanceTestServer(t *testing.T) *Server {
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

// invokeGovernanceHandler executes a handler against a prepared gin test context.
// params supplies route parameters that gin would normally parse from the URL.
func invokeGovernanceHandler(t *testing.T, handler HandlerFunc, req *http.Request, params gin.Params) (*httptest.ResponseRecorder, *errors.HTTPError) {
	t.Helper()

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	ctx.Params = params

	return rec, handler(context.Background(), ctx)
}

// governanceHTMXGetRequest builds a GET request with the HX-Request header set,
// which is required by htmx.Only middleware on governance UI routes.
func governanceHTMXGetRequest(path string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("HX-Request", "true")
	return req
}

// governancePolicyTypeRequest builds a RetrieveGovernancePolicyTypeForm request
// for the given policy type.
func governancePolicyTypeRequest(policyType enum.PolicyType) (*http.Request, gin.Params) {
	req := governanceHTMXGetRequest("/v2/models/governance/types/" + policyType.String())
	return req, gin.Params{{Key: "type", Value: policyType.String()}}
}
