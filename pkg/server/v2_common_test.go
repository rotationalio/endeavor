package server_test

// Cross-cutting APIv2 route tests (status, auth, pagination).

import (
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
)

//=============================================================================
// Status
//=============================================================================

// TestV2Status verifies the public /v2/status endpoint is reachable without authentication.
func (s *v2APISuite) TestV2Status() {
	s.Run("Unauthenticated", func() {
		rec := s.RequestUnauth(http.MethodGet, "/v2/status", nil)
		s.Equal(http.StatusOK, rec.Code)

		var out api.StatusReply
		s.DecodeJSON(rec, &out)
		s.NotEmpty(out.Status)
		s.NotEmpty(out.Version)
		s.NotEmpty(out.Uptime)
	})

	s.Run("Authenticated", func() {
		rec := s.Request(http.MethodGet, "/v2/status", nil)
		s.Equal(http.StatusOK, rec.Code)

		var out api.StatusReply
		s.DecodeJSON(rec, &out)
		s.NotEmpty(out.Status)
		s.NotEmpty(out.Version)
		s.NotEmpty(out.Uptime)
	})
}

//=============================================================================
// Auth
//=============================================================================

// TestV2Auth verifies first-group list and create routes reject unauthenticated requests.
func (s *v2APISuite) TestV2Auth() {
	routes := []struct {
		name   string
		method string
		path   string
	}{
		// TODO: figure out how to test all authenticated routes here without having to hardcode them
		{"ProvidersList", http.MethodGet, "/v2/providers"},
		{"ProvidersCreate", http.MethodPost, "/v2/providers"},
		{"ModelsList", http.MethodGet, "/v2/models"},
		{"ModelsCreate", http.MethodPost, "/v2/models"},
		{"LicensesList", http.MethodGet, "/v2/licenses"},
		{"LicensesCreate", http.MethodPost, "/v2/licenses"},
	}

	for _, tc := range routes {
		s.Run(tc.name, func() {
			rec := s.RequestUnauth(tc.method, tc.path, map[string]any{})
			s.Equal(http.StatusUnauthorized, rec.Code)
		})
	}
}

//=============================================================================
// List Pagination
//=============================================================================

// TestV2ListPagination verifies list responses echo page_size and offset query parameters.
func (s *v2APISuite) TestV2ListPagination() {
	s.Run("Providers", func() {
		s.createProviderViaAPI()
		s.createProviderViaAPI()

		rec := s.Request(http.MethodGet, "/v2/providers?page_size=1&offset=1", nil)
		s.Equal(http.StatusOK, rec.Code)

		var list api.ProviderList
		s.DecodeJSON(rec, &list)
		s.NotNil(list.Page)
		s.Equal(1, list.Page.PageSize)
		s.Equal(1, list.Page.Offset)
	})

	s.Run("Models", func() {
		provider := s.createProviderViaAPI()
		s.createModelViaAPI(provider.ID)
		s.createModelViaAPI(provider.ID)

		rec := s.Request(http.MethodGet, "/v2/models?page_size=2&offset=0", nil)
		s.Equal(http.StatusOK, rec.Code)

		var list api.ModelList
		s.DecodeJSON(rec, &list)
		s.NotNil(list.Page)
		s.Equal(2, list.Page.PageSize)
		s.Equal(0, list.Page.Offset)
	})

	s.Run("Licenses", func() {
		s.createLicenseViaAPI()
		s.createLicenseViaAPI()

		rec := s.Request(http.MethodGet, "/v2/licenses?page_size=10&offset=3", nil)
		s.Equal(http.StatusOK, rec.Code)

		var list api.LicenseList
		s.DecodeJSON(rec, &list)
		s.NotNil(list.Page)
		s.Equal(10, list.Page.PageSize)
		s.Equal(3, list.Page.Offset)
	})
}
