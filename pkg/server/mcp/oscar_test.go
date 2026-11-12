package mcp_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/server/mcp"
	"go.rtnl.ai/gimlet/auth/quarterdeck"
)

func TestAcceptBasicAPIKeyMiddlewareDiscoveryFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Middleware creation requires discovery to succeed before requests are mounted.
	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer authServer.Close()
	setQuarterdeckConfig(t, authServer.URL)

	qd, err := quarterdeck.New(authServer.URL+"/.well-known/openid-configuration", "audience",
		quarterdeck.NoRun(), quarterdeck.NoSync(), quarterdeck.WithClient(authServer.Client()))
	require.NoError(t, err)

	middleware, err := mcp.AcceptBasicAPIKeyMiddleware(qd)
	require.Error(t, err)
	require.Nil(t, middleware)
}

func TestAcceptBasicAPIKeyMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Supply a JWT expiration for the cache; the mock auth handler checks the token.
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString([]byte("test-secret"))
	require.NoError(t, err)

	// Give each case its own Quarterdeck fixture, counters, and empty token cache.
	setup := func(t *testing.T) (*gin.Engine, *atomic.Int32, *atomic.Int32, *atomic.Int32, <-chan struct{}) {
		t.Helper()

		// Emulate Quarterdeck discovery and the API-key token exchange locally.
		var exchanges atomic.Int32
		var discoveries atomic.Int32
		slowExchangeStarted := make(chan struct{})
		authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/.well-known/openid-configuration":
				discoveries.Add(1)
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]string{"issuer": "http://" + r.Host})
			case "/v1/authenticate":
				exchanges.Add(1)
				var credentials struct {
					ClientID     string `json:"client_id"`
					ClientSecret string `json:"client_secret"`
				}
				if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				if credentials.ClientID == "slow" {
					close(slowExchangeStarted)
					<-r.Context().Done()
					return
				}
				if credentials.ClientID != "client" || credentials.ClientSecret != "secret" {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]string{"access_token": accessToken})
			default:
				http.NotFound(w, r)
			}
		}))
		t.Cleanup(authServer.Close)
		setQuarterdeckConfig(t, authServer.URL)

		qd, err := quarterdeck.New(authServer.URL+"/.well-known/openid-configuration", "audience",
			quarterdeck.NoRun(), quarterdeck.NoSync(), quarterdeck.WithClient(authServer.Client()))
		require.NoError(t, err)

		// Admit only the expected token to test both Basic exchange and Bearer fallback.
		var authCalls atomic.Int32
		router := gin.New()
		oscar, err := mcp.AcceptBasicAPIKeyMiddleware(qd)
		require.NoError(t, err)
		router.Use(oscar)
		router.Use(func(c *gin.Context) {
			authCalls.Add(1)
			if c.GetHeader("Authorization") != "Bearer "+accessToken {
				c.AbortWithStatus(http.StatusUnauthorized)
				return
			}
			c.Next()
		})
		router.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })
		router.GET("/mcp", func(c *gin.Context) { c.Status(http.StatusNoContent) })
		return router, &authCalls, &exchanges, &discoveries, slowExchangeStarted
	}

	goodBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte("client:secret"))
	badBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte("wrong:credentials"))

	tests := []struct {
		name              string
		setAuth           string
		tries             int
		wantStatus        int
		wantAuthCalled    bool
		wantAuthExchanges int
	}{
		{
			name:           "missing authorization header",
			tries:          2,
			wantStatus:     http.StatusUnauthorized,
			wantAuthCalled: true,
		},
		{
			name:           "fallback success",
			setAuth:        "Bearer " + accessToken,
			tries:          2,
			wantStatus:     http.StatusNoContent,
			wantAuthCalled: true,
		},
		{
			name:              "cached basic header",
			setAuth:           goodBasic,
			tries:             3,
			wantStatus:        http.StatusNoContent,
			wantAuthCalled:    true,
			wantAuthExchanges: 1,
		},
		{
			name:              "invalid basic credentials",
			setAuth:           badBasic,
			tries:             2,
			wantStatus:        http.StatusUnauthorized,
			wantAuthExchanges: 2,
		},
	}

	// Check each authorization path through the HTTP router.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router, authCalls, exchanges, discoveries, _ := setup(t)

			// Repeat requests against this case's cache.
			for range tt.tries {
				before := authCalls.Load()
				request := httptest.NewRequest(http.MethodGet, "/", nil)
				if tt.setAuth != "" {
					request.Header.Set("Authorization", tt.setAuth)
				}
				response := httptest.NewRecorder()

				router.ServeHTTP(response, request)

				require.Equal(t, tt.wantStatus, response.Code)
				require.Equal(t, tt.wantAuthCalled, authCalls.Load() > before)
			}
			require.EqualValues(t, tt.wantAuthExchanges, exchanges.Load())
			require.EqualValues(t, 1, discoveries.Load())
		})
	}

	t.Run("browser gets local header helper while MCP requests still authenticate", func(t *testing.T) {
		router, authCalls, exchanges, discoveries, _ := setup(t)

		// A browser navigation gets the helper without sending credentials to the server.
		browserRequest := httptest.NewRequest(http.MethodGet, "/mcp", nil)
		browserRequest.Header.Set("Accept", "text/html")
		browserResponse := httptest.NewRecorder()
		router.ServeHTTP(browserResponse, browserRequest)
		require.Equal(t, http.StatusOK, browserResponse.Code)
		require.Contains(t, browserResponse.Body.String(), "does not send or save your credentials")
		require.Contains(t, browserResponse.Body.String(), `"Basic " + btoa(binary)`)
		require.Equal(t, "no-store", browserResponse.Header().Get("Cache-Control"))
		require.Zero(t, authCalls.Load())
		require.Zero(t, exchanges.Load())
		require.EqualValues(t, 1, discoveries.Load())

		// An MCP client that does not accept HTML still goes through authentication.
		mcpRequest := httptest.NewRequest(http.MethodGet, "/mcp", nil)
		mcpRequest.Header.Set("Accept", "application/json")
		mcpRequest.Header.Set("Authorization", "Bearer "+accessToken)
		mcpResponse := httptest.NewRecorder()
		router.ServeHTTP(mcpResponse, mcpRequest)
		require.Equal(t, http.StatusNoContent, mcpResponse.Code)
		require.EqualValues(t, 1, authCalls.Load())
		require.EqualValues(t, 1, discoveries.Load())

		// A wildcard Accept header is not enough to opt into the HTML helper.
		wildcardRequest := httptest.NewRequest(http.MethodGet, "/mcp", nil)
		wildcardRequest.Header.Set("Accept", "*/*")
		wildcardResponse := httptest.NewRecorder()
		router.ServeHTTP(wildcardResponse, wildcardRequest)
		require.Equal(t, http.StatusUnauthorized, wildcardResponse.Code)
		require.EqualValues(t, 2, authCalls.Load())
	})

	t.Run("slow exchange times out without blocking cached requests", func(t *testing.T) {
		router, _, exchanges, discoveries, slowExchangeStarted := setup(t)

		// Prime this case's cache before holding an unrelated exchange open.
		primeRequest := httptest.NewRequest(http.MethodGet, "/", nil)
		primeRequest.Header.Set("Authorization", goodBasic)
		primeResponse := httptest.NewRecorder()
		router.ServeHTTP(primeResponse, primeRequest)
		require.Equal(t, http.StatusNoContent, primeResponse.Code)
		require.EqualValues(t, 1, exchanges.Load())
		require.EqualValues(t, 1, discoveries.Load())

		// Hold a cache miss open at Quarterdeck while another request uses the cache.
		slowRequest := httptest.NewRequest(http.MethodGet, "/", nil)
		slowRequest.SetBasicAuth("slow", "secret")
		slowResponse := httptest.NewRecorder()
		slowDone := make(chan struct{})
		started := time.Now()
		go func() {
			router.ServeHTTP(slowResponse, slowRequest)
			close(slowDone)
		}()
		select {
		case <-slowExchangeStarted:
		case <-time.After(2 * time.Second):
			t.Fatal("slow exchange never started")
		}

		cachedRequest := httptest.NewRequest(http.MethodGet, "/", nil)
		cachedRequest.Header.Set("Authorization", goodBasic)
		cachedResponse := httptest.NewRecorder()
		cachedDone := make(chan struct{})
		go func() {
			router.ServeHTTP(cachedResponse, cachedRequest)
			close(cachedDone)
		}()

		// A cache hit must complete before the unrelated exchange times out.
		select {
		case <-cachedDone:
			require.Equal(t, http.StatusNoContent, cachedResponse.Code)
		case <-time.After(2 * time.Second):
			t.Fatal("cached request blocked behind the exchange")
		}
		select {
		case <-slowDone:
			require.Equal(t, http.StatusUnauthorized, slowResponse.Code)
			require.GreaterOrEqual(t, time.Since(started), 7*time.Second)
			require.EqualValues(t, 1, discoveries.Load())
		case <-time.After(9 * time.Second):
			t.Fatal("exchange did not respect its eight-second timeout")
		}
	})
}

// Configure application discovery to use the test auth server and reset global config afterward.
func setQuarterdeckConfig(t *testing.T, url string) {
	t.Helper()
	conf := conftest.Config()
	conf.Auth.QuarterdeckURL = url
	require.NoError(t, config.Set(conf))
	t.Cleanup(config.Reset)
}
