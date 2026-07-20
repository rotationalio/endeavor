//go:build legacy_v1

// FIXME: (v2-store) media secure-link e2e uses legacy store fixtures; migrate to storev2 suite.

package mediaserve_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	mediaserve "go.rtnl.ai/endeavor/pkg/media/serve"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// E2E tests
//===========================================================================

// TestMediaserve_e2e_issueHTTPDownload runs the full path: store a blob,
// create a Media row, mint a signed URL (path includes the media filename), serve
// it over HTTP with the same database and blob store the handler uses, then prove
// a second GET is rejected.
func TestMediaserve_e2e_issueHTTPDownload(t *testing.T) {
	// FIXME: (v2-store) mediaserve runtime still depends on legacy pkg/store interfaces.
	// Re-enable this e2e after mediaserve is migrated to storev2 and this suite is
	// converted to conftest DatabaseSuite helpers
	t.Skip("TODO: migrate mediaserve runtime from pkg/store to storev2 before re-enabling e2e")

	if testing.Short() {
		t.Skip("integration test")
	}
	conftest.LoadEnv(t)
	conftest.InstallConfig(t, "")

	defer mediaserve.ResetForTest()

	ctx := context.Background()
	gin.SetMode(gin.TestMode)

	st, _ := conftest.OpenTestDB(t, "mediaserve", conftest.TestDBOptions{Fixtures: true})

	// File-backed blob store on disk; same instance Issue and Handler will use.
	blobRoot := t.TempDir()
	bs, err := blobs.Open(blobs.Config{URI: "file://" + blobRoot})
	require.NoError(t, err)
	t.Cleanup(func() { _ = bs.Close() })

	payload := []byte("mediaserve end-to-end payload")
	uri, err := bs.Put(ctx, bytes.NewReader(payload))
	require.NoError(t, err)

	// Media row references seeded user from testdata SQL (hex ULID fixture).
	sum := sha256.Sum256(payload)
	userID := mustParseHexULID(t, "0199ce7f000100000000000000000001")
	media := &models.Media{
		Name:      "e2e-download.bin",
		URI:       uri,
		Checksum:  sum[:],
		CreatedBy: ulid.NullULID{ULID: userID, Valid: true},
	}
	media.SetData(payload)
	require.NoError(t, st.CreateMedia(ctx, media))
	require.False(t, media.ID.IsZero())

	// Test server must register the same route shape as production (/v1 group + media/secure/:filename).
	tr := otel.Tracer("go.rtnl.ai/endeavor/mediaserve/e2e")
	engine := gin.New()
	engine.GET("/v1/media/secure/:filename", mediaserve.Handler(tr))
	ts := httptest.NewServer(engine)
	t.Cleanup(ts.Close)

	// Init origin is the test server base URL so Issue produces URLs this listener serves.
	mediaserve.Init(strings.TrimSuffix(ts.URL, "/"), st, bs)

	downloadURL, err := mediaserve.Issue(ctx, mediaserve.IssueRequest{
		MediaID: media.ID,
		TTL:     30 * time.Minute,
		MaxUses: 1,
	})
	require.NoError(t, err)
	// Media Name was e2e-download.bin; that string appears in the path before the token query.
	require.Contains(t, downloadURL, "/v1/media/secure/e2e-download.bin?token=")

	// First GET: full stack Gin → redeem → blob.Get → body.
	resp, err := http.Get(downloadURL)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, resp.Header.Get("Content-Type"), "text/plain")

	got, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, payload, got)

	// Second GET: single-use grant exhausted → handler maps to 404.
	resp2, err := http.Get(downloadURL)
	require.NoError(t, err)
	defer resp2.Body.Close()
	require.Equal(t, http.StatusNotFound, resp2.StatusCode)
}

//===========================================================================
// E2E helpers — fixtures
//===========================================================================

// mustParseHexULID parses a 32-character hex string into a fixed ULID for test fixtures that reference seeded rows.
func mustParseHexULID(t *testing.T, s string) ulid.ULID {
	t.Helper()
	b, err := hex.DecodeString(s)
	require.NoError(t, err)
	return ulid.MustParse(b)
}
