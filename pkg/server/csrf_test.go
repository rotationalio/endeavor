package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/gimlet/auth"
	csrf "go.rtnl.ai/gimlet/csrf/secfetch"
)

// Ensures only verified bearer credentials pass the missing-metadata fallback,
// while cookies, untrusted origins, and explicit cross-site writes remain rejected.
func TestCSRFProtectionUsesBearerFallbackOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	conf := config.CSRFConfig{
		Namespace:       "endeavor",
		ExpectedOrigins: []string{"https://app.example.com"},
	}
	tests := []struct {
		name, method, site, origin, referer, bearer, access string
		refresh                                             bool
		allowed                                             bool
		verifyBearer                                        bool
	}{
		{
			name:    "safe GET",
			method:  http.MethodGet,
			site:    "cross-site",
			allowed: true,
		},
		{
			name:    "same origin",
			site:    "same-origin",
			bearer:  "Bearer verified",
			allowed: true,
		},
		{
			name:    "trusted same site",
			site:    "same-site",
			origin:  "https://app.example.com",
			allowed: true,
		},
		{
			name:    "trusted origin fallback",
			origin:  "https://app.example.com",
			allowed: true,
		},
		{
			name:    "trusted referer fallback",
			referer: "https://app.example.com/path",
			allowed: true,
		},
		{
			name:         "verified bearer fallback",
			bearer:       "Bearer verified",
			allowed:      true,
			verifyBearer: true,
		},
		{
			name:   "bearer cannot override cross site",
			site:   "cross-site",
			bearer: "Bearer verified",
		},
		{
			name:   "bearer cannot override none",
			site:   "none",
			bearer: "Bearer verified",
		},
		{
			name:   "bearer cannot override unknown site",
			site:   "future-site",
			bearer: "Bearer verified",
		},
		{
			name:   "bearer cannot override untrusted sibling",
			site:   "same-site",
			origin: "https://other.example.com",
			bearer: "Bearer verified",
		},
		{
			name:   "bearer cannot override untrusted origin",
			origin: "https://evil.example",
			bearer: "Bearer verified",
		},
		{
			name:    "bearer cannot override untrusted referer",
			referer: "https://evil.example/path",
			bearer:  "Bearer verified",
		},
		{
			name:    "trusted referer cannot override untrusted origin",
			origin:  "https://evil.example",
			referer: "https://app.example.com/path",
			bearer:  "Bearer verified",
		},
		{
			name:   "unknown site rejects untrusted origin before fallback",
			site:   "future-site",
			origin: "https://evil.example",
			bearer: "Bearer verified",
		},
		{
			name:    "malformed referer is rejected before fallback",
			referer: "not a URL",
			bearer:  "Bearer verified",
		},
		{
			name:         "failed bearer fallback rejects request",
			bearer:       "Bearer invalid",
			verifyBearer: true,
		},
		{
			name:   "malformed bearer",
			bearer: "Bearer",
		},
		{
			name:   "access auth cookie cannot use fallback",
			access: "verified",
		},
		{
			name:    "access and refresh auth cookies cannot use fallback",
			access:  "verified",
			refresh: true,
		},
		{
			name:    "refresh auth cookie alone cannot use fallback",
			refresh: true,
		},
		{
			name:         "refresh cookie cannot rescue invalid bearer",
			bearer:       "Bearer invalid",
			refresh:      true,
			verifyBearer: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			verifier := &csrfTestVerifier{}
			router := gin.New()
			router.Use(csrfProtection(conf, verifier))
			method := test.method
			if method == "" {
				method = http.MethodPost
			}
			router.Handle(method, "/action", func(c *gin.Context) { c.Status(http.StatusNoContent) })

			request := httptest.NewRequest(method, "https://auth.example.com/action", nil)
			for name, value := range map[string]string{
				csrf.HeaderSecFetchSite: test.site,
				csrf.HeaderOrigin:       test.origin,
				csrf.HeaderReferer:      test.referer,
				"Authorization":         test.bearer,
			} {
				if value != "" {
					request.Header.Set(name, value)
				}
			}
			if test.access != "" {
				request.AddCookie(&http.Cookie{Name: auth.AccessTokenCookie, Value: test.access})
			}
			if test.refresh {
				request.AddCookie(&http.Cookie{Name: auth.RefreshTokenCookie, Value: "refresh"})
			}

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
			require.Equal(t, test.verifyBearer, verifier.calls > 0, "bearer verification must only run during fallback")
			require.Empty(t, recorder.Result().Cookies())
			if test.allowed {
				require.Equal(t, http.StatusNoContent, recorder.Code)
				require.Empty(t, recorder.Header().Get(conf.ErrorHeader()))
			} else {
				require.Equal(t, http.StatusForbidden, recorder.Code)
				require.Equal(t, csrf.ErrorRequestRejected, recorder.Header().Get(conf.ErrorHeader()))
			}
		})
	}
}

type csrfTestVerifier struct {
	calls int
}

// Verify accepts only the test token used to exercise Gimlet's metadata fallback.
func (v *csrfTestVerifier) Verify(token string) (*auth.Claims, error) {
	v.calls++
	if token != "verified" {
		return nil, errors.New("invalid test token")
	}
	return &auth.Claims{}, nil
}
