//go:build legacy_v1

// FIXME: (v2-store) media secure-link unit tests still target legacy mock store callbacks;
// port this suite to canonical store mocks before re-enabling by default.

// Package mediaserve_test holds external tests for package mediaserve.
//
// Unit and handler tests live in this file; Postgres-backed e2e stays in e2e_test.go.
// Tests that call [mediaserve.Init] run sequentially (no [testing.T.Parallel]) and use
// [withMediaserve] or [mediaserve.ResetForTest] so package-level config is not clobbered.
// Tests that never call [mediaserve.Init] may use [testing.T.Parallel].
package mediaserve_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"testing/synctest"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
	"go.rtnl.ai/endeavor/pkg/blobs"
	blobmock "go.rtnl.ai/endeavor/pkg/blobs/mock"
	"go.rtnl.ai/endeavor/pkg/enum"
	eperrors "go.rtnl.ai/endeavor/pkg/errors"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Init and BaseURL
//===========================================================================

// TestInit_baseURL checks that [mediaserve.Init] normalizes the public origin and
// appends [mediaserve.RedeemURLPath] exactly once. [mediaserve.BaseURL] is the prefix only;
// it does not include the per-file segment that [mediaserve.Issue] adds later.
func TestInit_baseURL(t *testing.T) {
	defer mediaserve.ResetForTest()

	tests := []struct {
		name      string
		origin    string
		wantURL   string
		wantPanic bool
	}{
		{
			name:    "with trailing slash",
			origin:  "https://example.com/",
			wantURL: "https://example.com/v1/media/secure",
		},
		{
			name:    "without trailing slash",
			origin:  "https://example.com",
			wantURL: "https://example.com/v1/media/secure",
		},
		{
			name:    "with trailing slash and path",
			origin:  "https://example.com/path/",
			wantURL: "https://example.com/path/v1/media/secure",
		},
		{
			name:    "localhost http",
			origin:  "http://localhost:8080",
			wantURL: "http://localhost:8080/v1/media/secure",
		},
		{
			name:    "ipv4 literal",
			origin:  "https://127.0.0.1",
			wantURL: "https://127.0.0.1/v1/media/secure",
		},
		{
			name:    "ipv4 with port and path",
			origin:  "http://192.168.1.100:9090/some/api/",
			wantURL: "http://192.168.1.100:9090/some/api/v1/media/secure",
		},
		{
			name:    "other tld - .dev",
			origin:  "https://myapp.dev",
			wantURL: "https://myapp.dev/v1/media/secure",
		},
		{
			name:    "other tld - .co.uk",
			origin:  "https://example.co.uk",
			wantURL: "https://example.co.uk/v1/media/secure",
		},
		{
			name:      "empty origin causes panic",
			origin:    "",
			wantURL:   "",
			wantPanic: true,
		},
		{
			name:      "origin with only spaces",
			origin:    "    ",
			wantURL:   "",
			wantPanic: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer mediaserve.ResetForTest()

			// Panic cases: Init must reject empty or whitespace-only origins.
			defer func() {
				if r := recover(); r != nil {
					if !tt.wantPanic {
						t.Errorf("unexpected panic: %v", r)
					}
				} else if tt.wantPanic {
					t.Errorf("expected panic but did not get one")
				}
			}()

			mediaserve.Init(tt.origin, nil, nil)

			// Happy paths: BaseURL is origin + RedeemURLPath with no duplicate slashes.
			if !tt.wantPanic {
				require.Equal(t, tt.wantURL, mediaserve.BaseURL())
			}
		})
	}
}

//===========================================================================
// Issue and Open
//===========================================================================

// TestIssue asserts that [mediaserve.Issue] loads media, persists a grant, and returns a URL
// whose path ends with the derived filename and whose query carries the public verification token.
func TestIssue(t *testing.T) {
	// Prepare context and media ID for issuing a media serve grant.
	ctx := context.Background()
	mediaID := ulid.MakeSecure()

	// Mock store: Issue calls RetrieveMedia before CreateGrant; we capture the grant row for assertions.
	st, err := mock.Open(nil)
	require.NoError(t, err)

	var saved *models.Grant
	st.PatchCallbacks(func(m *mock.Store) {
		// Return a named media row so the issued URL includes hello.txt in the path.
		m.OnRetrieveMedia = func(_ context.Context, id ulid.ULID) (*models.Media, error) {
			require.True(t, id.Equals(mediaID))
			return &models.Media{
				BaseModel:   models.BaseModel{ID: mediaID},
				Name:        "hello.txt",
				ContentType: "text/plain",
			}, nil
		}
		m.OnCreateGrant = func(_ context.Context, g *models.Grant) error {
			saved = g
			return nil
		}
	})

	// Blob store is unused by Issue but required by Init.
	blobs := newBlobMockNoopClose()

	withMediaserve(t, "https://app.test", st, blobs, func() {
		// Mint URL and persist grant.
		url, err := mediaserve.Issue(ctx, mediaserve.IssueRequest{
			MediaID: mediaID,
			TTL:     10 * time.Minute,
			MaxUses: 1,
		})
		require.NoError(t, err)

		// Public URL: origin, /v1/media/secure/, filename from media, then ?token= (opaque token only in query).
		require.True(t, strings.HasPrefix(url, "https://app.test/v1/media/secure/hello.txt?token="))

		// Validate grant has been saved and has correct attributes.
		// Assert persisted grant matches the request and mediaserve kind.
		require.NotNil(t, saved)
		require.False(t, saved.ID.IsZero())
		require.Equal(t, enum.GrantKindMediaServe, saved.ResourceType)
		require.True(t, mediaID.Equals(saved.ResourceID))
		require.Equal(t, 1, saved.MaxUses)
	})
}

// TestOpen_success checks redeem, media metadata, and blob streaming for a happy path.
func TestOpen_success(t *testing.T) {
	ctx := context.Background()
	mediaID := ulid.MakeSecure() // unique ID for the media
	grantID := ulid.MakeSecure() // unique ID for the grant

	// Open a mock.Store; fail the test if mock.Open returns an error.
	st, err := mock.Open(nil)
	require.NoError(t, err)

	// PatchCallbacks lets us stub grant redemption and media retrieval logic for the test.
	// Store: redeem succeeds; media row matches redemption resource id.
	st.PatchCallbacks(func(m *mock.Store) {
		// Simulate successful grant redemption; assert the raw token is not empty.
		m.OnRedeemGrant = func(_ context.Context, raw string) (*models.Redemption, error) {
			require.NotEmpty(t, raw)
			return &models.Redemption{
				GrantID:      grantID,
				ResourceType: enum.GrantKindMediaServe,
				ResourceID:   mediaID,
				UseCount:     1,
				MaxUses:      1,
			}, nil
		}
		// Simulate fetching the media row; only allow fetch by the expected mediaID.
		m.OnRetrieveMedia = func(_ context.Context, id ulid.ULID) (*models.Media, error) {
			require.True(t, id.Equals(mediaID))
			return &models.Media{
				BaseModel:   models.BaseModel{ID: mediaID},
				Name:        "hello.txt",
				URI:         "mem://x",
				ContentType: "text/plain",
			}, nil
		}
	})

	// Set up a blob store mock that does nothing on Close and returns a stream when Get is called.
	blobs := newBlobMockNoopClose()
	// For "mem://x" URI, return a ReadCloser wrapping the string "hello".
	blobs.OnGet = func(_ context.Context, uri string) (io.ReadCloser, error) {
		require.Equal(t, "mem://x", uri)
		return io.NopCloser(strings.NewReader("hello")), nil
	}

	// Use withMediaserve to inject our mocks; exercise mediaserve.Open path.
	withMediaserve(t, "https://app.test", st, blobs, func() {
		res, err := mediaserve.Open(ctx, "dummy-token")
		require.NoError(t, err)

		// Response metadata comes from the Media row.
		// Content-Type should be from Media row.
		require.Equal(t, "text/plain", res.ContentType)
		// FileName should be from Media row.
		require.Equal(t, "hello.txt", res.FileName)

		// Read all file data from the blob stream; must match "hello".
		// Body is streamed from the blob store for media.URI.
		data, err := io.ReadAll(res.ReadCloser)
		require.NoError(t, err)
		require.Equal(t, "hello", string(data))
		require.NoError(t, res.ReadCloser.Close())
	})
}

// TestOpen_emptyToken ensures whitespace-only input returns [mediaserve.ErrLinkUnavailable]
// without touching the store ([mediaserve.Open] returns before [mediaserve.mustDeps]).
func TestOpen_emptyToken(t *testing.T) {
	t.Parallel()

	// Whitespace-only token: fast reject before Init/deps; callers see "link unavailable".
	_, err := mediaserve.Open(context.Background(), "  ")
	require.ErrorIs(t, err, mediaserve.ErrLinkUnavailable)
}

//===========================================================================
// HTTP handler (Gin)
//===========================================================================

// TestHandler_nonGET_returns405 verifies non-GET requests get 405 before any redeem work.
func TestHandler_nonGET_returns405(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Handle(http.MethodPost, "/v1/media/secure/:filename", mediaserve.Handler(testTracer()))

	// Filename in the path is irrelevant for this check; any single segment satisfies the route.
	// POST must be rejected before tracing or Open (handler enforces GET-only).
	req := httptest.NewRequest(http.MethodPost, "/v1/media/secure/x.png", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusMethodNotAllowed, w.Code)
}

// TestHandler_missingToken_returns404 verifies a missing token query yields 404.
func TestHandler_missingToken_returns404(t *testing.T) {
	t.Parallel()

	r := newMediaserveGETRouter()

	// GET with a path filename but no query: handler rejects before Open (same 404 shape as bad token).
	req := httptest.NewRequest(http.MethodGet, "/v1/media/secure/x.png", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusNotFound, w.Code)
}

// TestHandler_streamError_recordsFailureWhenBlobReadFails exercises the handler path
// where [io.Copy] fails after the response status is already 200.
func TestHandler_streamError_recordsFailureWhenBlobReadFails(t *testing.T) {
	// Setup: create secure ULIDs for media and grant IDs for test.
	mediaID := ulid.MakeSecure()
	grantID := ulid.MakeSecure()

	// Create a mock store and patch redemption & retrieval behaviors.
	st, err := mock.Open(nil)
	require.NoError(t, err)

	st.PatchCallbacks(func(m *mock.Store) {
		// Simulate successful grant redemption.
		m.OnRedeemGrant = func(_ context.Context, raw string) (*models.Redemption, error) {
			return &models.Redemption{
				GrantID:      grantID,
				ResourceType: enum.GrantKindMediaServe,
				ResourceID:   mediaID,
				UseCount:     1,
				MaxUses:      1,
			}, nil
		}
		// Simulate media record lookup for the above media ID.
		m.OnRetrieveMedia = func(_ context.Context, id ulid.ULID) (*models.Media, error) {
			return &models.Media{
				BaseModel:   models.BaseModel{ID: mediaID},
				Name:        "x.bin",
				URI:         "mem://x",
				ContentType: "application/octet-stream",
			}, nil
		}
	})

	// Setup a mock blob store where Get returns a failing reader to induce a stream error.
	// Blob reader fails on Read so io.Copy errors after 200 is already written.
	blobs := newBlobMockNoopClose()
	blobs.OnGet = func(_ context.Context, uri string) (io.ReadCloser, error) {
		return io.NopCloser(errReader{}), nil // errReader triggers io.Copy failure
	}

	// Use withMediaserve helper to install the above mocks for this test run.
	withMediaserve(t, "http://example.com", st, blobs, func() {
		r := newMediaserveGETRouter()

		// Token value is dummy; redeem is mocked. Path filename is arbitrary for this test.
		req := httptest.NewRequest(http.MethodGet, "/v1/media/secure/x.bin?token=tok", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		// Expect HTTP 200 (not 5xx) because error occurs after headers are committed.
		// Status stays 200 because the failure happens mid-body.
		require.Equal(t, http.StatusOK, w.Code)
	})
}

//===========================================================================
// Grant limits and expiry
//===========================================================================

// TestOpen_maxUsesExhaustedAfterN issues a link with MaxUses 3, opens it three
// times successfully, then expects [mediaserve.ErrLinkUnavailable] joined with
// ErrGrantExhausted when the mock refuses a fourth redeem.
func TestOpen_maxUsesExhaustedAfterN(t *testing.T) {
	// Setup context and ULIDs for test grant and media row.
	ctx := context.Background()
	mediaID := ulid.MakeSecure()
	grantID := ulid.MakeSecure()

	// Create a mock store and check for errors.
	st, err := mock.Open(nil)
	require.NoError(t, err)

	// Track how many times the grant has been redeemed, to test fetch limit enforcement.
	var redeemCalls int

	// Patch the mock store callbacks to simulate grant lifecycle and media retrieval.
	st.PatchCallbacks(func(m *mock.Store) {
		// Simulate successful grant creation (no-op, no error).
		m.OnCreateGrant = func(_ context.Context, g *models.Grant) error {
			return nil
		}

		// Count and limit grants redeemed; after 3, simulate exhaustion with error.
		// First three Opens succeed; fourth simulates grant exhaustion from the store.
		m.OnRedeemGrant = func(_ context.Context, raw string) (*models.Redemption, error) {
			require.NotEmpty(t, raw)
			redeemCalls++
			if redeemCalls > 3 {
				// After 3 redemptions, return exhausted error to simulate grant exhaustion.
				return nil, eperrors.ErrGrantExhausted
			}
			// Return a valid redemption otherwise, incrementing UseCount.
			return &models.Redemption{
				GrantID:      grantID,
				ResourceType: enum.GrantKindMediaServe,
				ResourceID:   mediaID,
				UseCount:     redeemCalls,
				MaxUses:      3,
			}, nil
		}

		// Always allow retrieval of the same media row.
		m.OnRetrieveMedia = func(_ context.Context, id ulid.ULID) (*models.Media, error) {
			require.True(t, id.Equals(mediaID))
			return &models.Media{
				BaseModel:   models.BaseModel{ID: mediaID},
				Name:        "chunk.bin",
				URI:         "mem://x",
				ContentType: "application/octet-stream",
			}, nil
		}
	})

	// Initialize a mock blob store that streams "x" for all requests.
	blobs := newBlobMockNoopClose()
	blobs.OnGet = func(_ context.Context, uri string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("x")), nil
	}

	// Use withMediaserve helper to run the scenario with above mocks.
	withMediaserve(t, "https://app.test", st, blobs, func() {
		// Issue reads media Name chunk.bin; minted URL includes that segment before ?token=.
		url, err := mediaserve.Issue(ctx, mediaserve.IssueRequest{
			MediaID: mediaID,
			TTL:     time.Hour,
			MaxUses: 3,
		})
		require.NoError(t, err)
		token := tokenFromIssueURL(t, url)

		// Open the link 3 times; each should succeed.
		// Exhaust MaxUses: three full read cycles should succeed.
		for range 3 {
			res, err := mediaserve.Open(ctx, token)
			require.NoError(t, err)
			_, err = io.ReadAll(res.ReadCloser)
			require.NoError(t, err)
			require.NoError(t, res.ReadCloser.Close())
		}

		// The 4th redemption should fail with ErrLinkUnavailable and underlying exhaustion error.
		// Fourth open: mediaserve maps store exhaustion to ErrLinkUnavailable for clients.
		_, err = mediaserve.Open(ctx, token)
		require.ErrorIs(t, err, mediaserve.ErrLinkUnavailable)
		require.ErrorIs(t, err, eperrors.ErrGrantExhausted)
	})
}

// TestOpen_grantExpiredAfterTTL runs inside [testing/synctest] so [time.Now] and
// [time.Sleep] advance a fake clock: after sleeping past the grant TTL, [mediaserve.Open]
// must classify ErrGrantExpired as [mediaserve.ErrLinkUnavailable].
func TestOpen_grantExpiredAfterTTL(t *testing.T) {
	// synctest advances fake time so we do not wall-clock sleep for minutes.
	synctest.Test(t, func(t *testing.T) {
		defer mediaserve.ResetForTest()

		ctx := context.Background()
		mediaID := ulid.MakeSecure()
		grantID := ulid.MakeSecure()

		// Open a mock store to simulate backend storage.
		st, err := mock.Open(nil)
		require.NoError(t, err)

		var savedExpires time.Time

		// Patch the store callbacks so we can simulate expiration.
		st.PatchCallbacks(func(m *mock.Store) {
			// Save the grant expiration for later time comparison.
			m.OnCreateGrant = func(_ context.Context, g *models.Grant) error {
				savedExpires = g.ExpiresAt
				return nil
			}

			// On redemption, error with ErrGrantExpired if TTL is past.
			// Before wall clock passes ExpiresAt, redeem succeeds; after, store returns expired.
			m.OnRedeemGrant = func(_ context.Context, raw string) (*models.Redemption, error) {
				require.NotEmpty(t, raw)
				if time.Now().UTC().After(savedExpires) {
					return nil, eperrors.ErrGrantExpired
				}
				return &models.Redemption{
					GrantID:      grantID,
					ResourceType: enum.GrantKindMediaServe,
					ResourceID:   mediaID,
					UseCount:     0,
					MaxUses:      1,
				}, nil
			}

			// Always return a dummy media row.
			m.OnRetrieveMedia = func(_ context.Context, id ulid.ULID) (*models.Media, error) {
				return &models.Media{
					BaseModel:   models.BaseModel{ID: mediaID},
					Name:        "late.bin",
					URI:         "mem://x",
					ContentType: "application/octet-stream",
				}, nil
			}
		})

		// Mock blob store for retrieving fake data.
		blobs := newBlobMockNoopClose()
		blobs.OnGet = func(_ context.Context, uri string) (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader("x")), nil
		}

		mediaserve.Init("https://app.test", st, blobs)

		// Issue uses RetrieveMedia; minted URL path ends with late.bin from the stub row.
		url, err := mediaserve.Issue(ctx, mediaserve.IssueRequest{
			MediaID: mediaID,
			TTL:     time.Minute,
			MaxUses: 1,
		})
		require.NoError(t, err)
		token := tokenFromIssueURL(t, url)

		// Advance time past the expiration.
		// Jump past TTL so the mock redeem path returns ErrGrantExpired.
		time.Sleep(1*time.Minute + 1*time.Nanosecond)

		// Grant should now be expired and error correctly.
		_, err = mediaserve.Open(ctx, token)
		require.ErrorIs(t, err, mediaserve.ErrLinkUnavailable)
		require.ErrorIs(t, err, eperrors.ErrGrantExpired)
	})
}

//===========================================================================
// Test helpers
//===========================================================================

// testTracer returns a noop OpenTelemetry tracer for handler tests.
func testTracer() trace.Tracer {
	return noop.NewTracerProvider().Tracer("mediaserve/mediaserve_test")
}

// errReader fails [io.Reader.Read] so the handler's [io.Copy] hits a stream error (simulated blob read failure mid-body).
type errReader struct{}

func (errReader) Read(p []byte) (int, error) {
	return 0, errors.New("simulated blob read failure")
}

// newBlobMockNoopClose returns a blob mock with OnClose wired to no-op; tests set OnGet as needed.
func newBlobMockNoopClose() *blobmock.Store {
	b := blobmock.New()
	b.OnClose = func() error { return nil }
	return b
}

// newMediaserveGETRouter registers GET /v1/media/secure/:filename with [mediaserve.Handler],
// matching production routing under the /v1 group.
func newMediaserveGETRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/v1/media/secure/:filename", mediaserve.Handler(testTracer()))
	return r
}

// withMediaserve runs fn after [mediaserve.Init] and clears package config with [mediaserve.ResetForTest]
// when fn returns (so parallel tests do not leak global mediaserve state).
func withMediaserve(t *testing.T, origin string, st store.Store, blobStore blobs.Store, fn func()) {
	t.Helper()

	defer mediaserve.ResetForTest()
	mediaserve.Init(origin, st, blobStore)

	fn()
}

// tokenFromIssueURL returns the token query value from an Issue-produced URL (decoded;
// Issue uses query escaping when building the link).
func tokenFromIssueURL(t *testing.T, downloadURL string) string {
	t.Helper()

	u, err := url.Parse(downloadURL)
	require.NoError(t, err)

	return u.Query().Get("token")
}
