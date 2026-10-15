package mediaserve_test

import (
	"bytes"
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/server"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/x/mime"
)

//===========================================================================
// E2E Suite
//===========================================================================

// mediaserveE2ESuite runs mediaserve against a real, migrated database and a
// real (file-backed) blob store so the full mint-and-redeem path is exercised
// without any mocks. Unit-level edge cases (exhaustion, expiry, invalid token,
// stream errors) are covered with mocks in mediaserve_test.go; this suite only
// needs to prove the real store + real blob store round trip works end to end.
type mediaserveE2ESuite struct {
	tsuite.DatabaseSuite

	Store *store.Store
	Blobs blobs.Store
}

// TestMediaserveE2E runs the e2e suite against every configured provider.
func TestMediaserveE2E(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	if testing.Short() {
		t.Skip("integration test")
	}
	conftest.RunSuites(t, conftest.SuiteDefaults(), func(provider string) suite.TestingSuite {
		s := &mediaserveE2ESuite{}
		conftest.ConfigureSuite(t, &s.DatabaseSuite, provider)
		return s
	})
}

// SetupSuite opens a real store and a file-backed blob store against the suite database.
func (s *mediaserveE2ESuite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()

	var err error
	dsnCopy := s.DSN()
	s.Store, err = store.Open((&dsnCopy).String())
	s.Require().NoError(err)

	s.Blobs, err = blobs.Open(blobs.Config{URI: "file://" + s.T().TempDir()})
	s.Require().NoError(err)
}

// TearDownSuite closes the store and blob store opened for the suite.
func (s *mediaserveE2ESuite) TearDownSuite() {
	if s.Blobs != nil {
		_ = s.Blobs.Close()
		s.Blobs = nil
	}
	if s.Store != nil {
		_ = s.Store.Close()
		s.Store = nil
	}
	s.DatabaseSuite.TearDownSuite()
}

// TearDownTest clears package-level mediaserve config so tests do not leak state.
func (s *mediaserveE2ESuite) TearDownTest() {
	mediaserve.ResetForTest()
	s.DatabaseSuite.TearDownTest()
}

//===========================================================================
// E2E tests
//===========================================================================

// TestMediaserve_e2e_issueHTTPDownload runs the full path: store a blob,
// create a Media row, mint a signed URL (path includes the media filename), serve
// it over HTTP with the same database and blob store the handler uses, then prove
// a second GET is rejected.
func (s *mediaserveE2ESuite) TestMediaserve_e2e_issueHTTPDownload() {
	t := s.T()
	ctx := s.Context()
	gin.SetMode(gin.TestMode)

	payload := []byte("mediaserve end-to-end payload")
	uri, err := s.Blobs.Put(ctx, bytes.NewReader(payload))
	require.NoError(t, err)

	sum := sha256.Sum256(payload)
	row := &models.Media{
		Name:        "e2e-download.bin",
		URI:         uri,
		FileSize:    int64(len(payload)),
		Checksum:    sum[:],
		ContentType: mime.DetectType(payload),
	}
	require.NoError(t, s.Store.CreateMedia(ctx, row))
	require.False(t, row.ID.IsZero())

	// Test server must register the same route shape as production (/v2 group + media/secure/:filename).
	engine := gin.New()
	engine.GET("/v2/media/secure/:filename", server.Handler("api.v2.serveSecureMedia", server.ServeSecureMedia))
	ts := httptest.NewServer(engine)
	defer ts.Close()

	// Init origin is the test server base URL so Issue produces URLs this listener serves.
	mediaserve.Init(strings.TrimSuffix(ts.URL, "/"), s.Store, s.Blobs)

	downloadURL, err := mediaserve.Issue(ctx, mediaserve.IssueRequest{
		MediaID: row.ID,
		TTL:     30 * time.Minute,
		MaxUses: 1,
	})
	require.NoError(t, err)
	// Media Name was e2e-download.bin; that string appears in the path before the token query.
	require.Contains(t, downloadURL, "/v2/media/secure/e2e-download.bin?token=")

	// First GET: full stack Gin -> redeem -> blob.Get -> body.
	resp, err := http.Get(downloadURL)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, resp.Header.Get("Content-Type"), "text/plain")

	got, err := readAll(resp)
	require.NoError(t, err)
	require.Equal(t, payload, got)

	// Second GET: single-use grant exhausted -> handler maps to 404.
	resp2, err := http.Get(downloadURL)
	require.NoError(t, err)
	defer resp2.Body.Close()
	require.Equal(t, http.StatusNotFound, resp2.StatusCode)
}

//===========================================================================
// E2E helpers
//===========================================================================

// readAll reads and closes an HTTP response body.
func readAll(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(resp.Body); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
