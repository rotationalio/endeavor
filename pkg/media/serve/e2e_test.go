package mediaserve_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	mediaserve "go.rtnl.ai/endeavor/pkg/media/serve"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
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
	if testing.Short() {
		t.Skip("integration test")
	}
	conftest.InstallGlobalConfig(t)
	adminURL := conftest.RequireDatabaseURL(t)

	defer mediaserve.ResetForTest()

	ctx := context.Background()
	gin.SetMode(gin.TestMode)

	// Scratch DB + migrations + shared SQL fixtures (users, etc. for FKs).
	st := newPostgresStoreMediaserveE2E(t, adminURL)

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

// ===========================================================================
// E2E helpers — Postgres scratch store
// ===========================================================================

const (
	// mediaserveE2EDatabase is a dedicated scratch DB so this test does not collide
	// with pkg/store/postgres suite (endeavor_test).
	mediaserveE2EDatabase = "endeavor_test_mediaserve"
)

// newPostgresStoreMediaserveE2E creates a scratch database, applies schema via
// [postgres.Open], loads pkg/store/postgres/testdata SQL, and registers
// t.Cleanup to drop the database and close the store.
// baseDSN is the admin-level URL from [conftest.RequireDatabaseURL] (same as ENDEAVOR_DATABASE_URL).
func newPostgresStoreMediaserveE2E(t *testing.T, baseDSN string) *postgres.Store {
	t.Helper()
	require.NotEmpty(t, baseDSN, "baseDSN must be non-empty")
	url := baseDSN

	// Parse DSN for manipulation.
	parsed, err := dsn.Parse(url)
	require.NoError(t, err)

	// Open admin connection to manage scratch DB.
	admin, err := sql.Open("postgres", parsed.String())
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() }) // Ensure admin connection closes.

	// Drop and create scratch test database.
	_, err = admin.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s;", mediaserveE2EDatabase))
	require.NoError(t, err)
	_, err = admin.Exec(fmt.Sprintf("CREATE DATABASE %s;", mediaserveE2EDatabase))
	require.NoError(t, err)

	// Clone DSN for the scratch test database.
	dsnTest := parsed.Clone()
	dsnTest.Path = mediaserveE2EDatabase

	// Start Postgres store for test DB (applies schema).
	st, err := postgres.Open(dsnTest)
	require.NoError(t, err)

	// Register cleanup: close store and drop scratch DB.
	t.Cleanup(func() {
		_ = st.Close()
		_, _ = admin.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s;", mediaserveE2EDatabase))
	})

	// Open SQL connection directly for fixture setup.
	testDB, err := sql.Open("postgres", dsnTest.String())
	require.NoError(t, err)
	defer testDB.Close()

	// Find all testdata SQL fixtures.
	repoRoot := conftest.ModuleRoot(t)
	pattern := filepath.Join(repoRoot, "pkg", "store", "postgres", "testdata", "*.sql")
	paths, err := filepath.Glob(pattern)
	require.NoError(t, err)
	require.NotEmpty(t, paths, "no testdata SQL under %s", pattern)

	// Load fixtures inside a transaction.
	ctx := context.Background()
	tx, err := testDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()

	// Execute each fixture in the discovered set.
	for _, p := range paths {
		stmt, err := os.ReadFile(p)
		require.NoError(t, err)
		_, err = tx.Exec(string(stmt))
		require.NoError(t, err, "load %s", p)
	}
	require.NoError(t, tx.Commit())

	// Return the initialized postgres.Store for use by tests.
	return st
}
