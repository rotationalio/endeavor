// Package suite provides shared requisition test fixtures and a database-backed
// test harness. Import as rsuite in requisition tests.
//
// Tests live in pkg/requisition (requisition_test); embed [Suite] and call
// [RunWith] from TestRequisitionSQLite / TestRequisitionPostgres entrypoints.
package suite

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/requisition"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/sqlite"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/x/dsn"
)

//=============================================================================
// Suite Lifecycle
//=============================================================================

// Suite runs requisition integration tests against a migrated database.
type Suite struct {
	tsuite.DatabaseSuite
	Store *store.Store
	Blobs blobs.Store
}

// SetupSuite opens the store and blob store against the suite database.
func (s *Suite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()

	if s.DSN().Provider == dsn.SQLite3 {
		s.DB.SetMaxOpenConns(1)
		s.DB.SetMaxIdleConns(1)
	}

	var err error
	dsnCopy := s.DSN()
	s.Store, err = store.Open((&dsnCopy).String())
	require.NoError(s.T(), err, "could not open store")

	root := s.T().TempDir()
	s.Blobs, err = blobs.Open(blobs.Config{URI: "file://" + root})
	require.NoError(s.T(), err, "could not open blob store")
}

// TearDownSuite closes the store and blob store before dropping the suite database.
func (s *Suite) TearDownSuite() {
	if s.Blobs != nil {
		require.NoError(s.T(), s.Blobs.Close())
		s.Blobs = nil
	}
	if s.Store != nil {
		require.NoError(s.T(), s.Store.Close())
		s.Store = nil
	}
	s.DatabaseSuite.TearDownSuite()
}

// SetupTest reloads shared reference rows and requisition fixture data.
func (s *Suite) SetupTest() {
	s.DatabaseSuite.SetupTest()
	require.NoError(s.T(), storesuite.ApplyBaseRefs(s.Context(), s.DB, s.DSN().Provider))
	require.NoError(s.T(), ApplyRequisitionFixture(s.Context(), s.DB, s.DSN().Provider))
	s.seedBlobs()
}

//=============================================================================
// Test Harness
//=============================================================================

// Configure prepares the embedded [Suite] database harness for provider.
func Configure(t *testing.T, s *Suite, provider string, m tsuite.Migrations) {
	t.Helper()
	conftest.LoadEnv(t)

	switch provider {
	case dsn.SQLite3:
		s.Provider = &tsuite.SQLiteProvider{}
	case dsn.Postgres:
		s.Provider = &tsuite.PostgresProvider{}
		_, err := s.ResolveDSN("")
		require.NoError(t, err, "postgres not configured")
	default:
		t.Fatalf("unhandled provider %q", provider)
	}

	s.Migrations = m
	s.Teardown = tsuite.TeardownTruncate
}

// Migrations loads store migrations for provider.
func Migrations(provider string) (tsuite.Migrations, error) {
	switch provider {
	case dsn.SQLite3:
		return sqlite.LoadMigrations()
	case dsn.Postgres:
		return postgres.LoadMigrations()
	default:
		return nil, nil
	}
}

// RunWith configures suite and runs tests. tests must embed [Suite].
func RunWith(t *testing.T, provider string, tests suite.TestingSuite, s *Suite) {
	t.Helper()

	m, err := Migrations(provider)
	require.NoError(t, err)

	Configure(t, s, provider, m)
	tsuite.Run(t, tests)
}

//=============================================================================
// Helpers
//=============================================================================

// Service returns a requisition service wired to the suite store and blobs.
func (s *Suite) Service() *requisition.Service {
	return requisition.Open(s.Store, s.Blobs)
}

func (s *Suite) seedBlobs() {
	ctx := s.Context()
	for _, payload := range [][]byte{[]byte(AttachmentBlobA), []byte(AttachmentBlobB), []byte(AttachmentBlobC)} {
		_, err := s.Blobs.Put(ctx, bytes.NewReader(payload))
		if err != nil && !errors.Is(err, errors.ErrAlreadyExists) {
			require.NoError(s.T(), err)
		}
	}
}
