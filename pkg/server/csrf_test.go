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

// Ensures bearer verification is limited to Gimlet's missing-metadata fallback and never permits explicit cross-site writes.
func TestCSRFProtectionUsesBearerFallbackOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	conf := config.CSRFConfig{
		Namespace:       "endeavor",
		ExpectedOrigins: []string{"https://app.example.com"},
	}
	tests := []struct {
		name, method, site, origin, referer, bearer string
		allowed                                     bool
		verifyBearer                                bool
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
			name:         "invalid bearer fallback",
			bearer:       "Bearer invalid",
			verifyBearer: true,
		},
		{
			name:   "malformed bearer",
			bearer: "Bearer",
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
				"Sec-Fetch-Site": test.site,
				"Origin":         test.origin,
				"Referer":        test.referer,
				"Authorization":  test.bearer,
			} {
				if value != "" {
					request.Header.Set(name, value)
				}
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
