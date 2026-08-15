package oauth_test

import (
	"context"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/namespace"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store"
	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/sqlite"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/dsn"
)

// oauthSuite runs the OAuth repository and backend tests against a fully
// migrated database. The same behavior is exercised against SQLite and
// PostgreSQL so their locking implementations can be compared.
type oauthSuite struct {
	tsuite.DatabaseSuite
	store *store.Store
}

const oauthSQLiteWorkerConnections = 8

// The OAuth persistence tests run against SQLite's key-lock backend.
func TestOAuthSQLite(t *testing.T) {
	runOAuthSuite(t, dsn.SQLite3, configureOAuthSQLite)
}

// The OAuth persistence tests run against PostgreSQL's row-locking backend.
func TestOAuthPostgres(t *testing.T) {
	runOAuthSuite(t, dsn.Postgres, configureOAuthPostgres)
}

// SetupSuite opens the migrated production store and initializes Coffer for
// tests that exercise encrypted client, token, and PKCE secret material.
func (s *oauthSuite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()
	if s.DSN().Provider == dsn.SQLite3 {
		// Keep the suite-admin connection pool single-connection for stable
		// migration, truncation, and fixture setup behavior.
		s.DB.SetMaxOpenConns(1)
		s.DB.SetMaxIdleConns(1)
	}

	dsnCopy := s.DSN()
	var err error
	s.store, err = store.Open((&dsnCopy).String())
	require.NoError(s.T(), err)
	if s.DSN().Provider == dsn.SQLite3 {
		db, err := s.store.SQLDB()
		require.NoError(s.T(), err)
		// The production store has its own pool; configure it as well so
		// concurrent workers can obtain independent SQLite connections.
		db.SetMaxOpenConns(oauthSQLiteWorkerConnections)
		db.SetMaxIdleConns(oauthSQLiteWorkerConnections)
	}
	require.NoError(s.T(), coffer.Init(context.Background(), s.store, config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			namespace.Default: config.CofferKey(conftest.TestCofferDefaultPEM),
		},
	}))
}

// TearDownSuite closes the store before the database suite removes its data.
func (s *oauthSuite) TearDownSuite() {
	if s.store != nil {
		require.NoError(s.T(), s.store.Close())
	}
	s.DatabaseSuite.TearDownSuite()
}

// SetupTest restores shared reference rows after each test's truncation.
func (s *oauthSuite) SetupTest() {
	s.DatabaseSuite.SetupTest()
	require.NoError(s.T(), suite.ApplyBaseRefs(s.Context(), s.DB, s.DSN().Provider))
	require.NoError(s.T(), s.store.EnsureEnvironment())
	require.NoError(s.T(), coffer.Init(context.Background(), s.store, config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			namespace.Default: config.CofferKey(conftest.TestCofferDefaultPEM),
		},
	}))
}

// configureOAuthSQLite selects SQLite migrations and teardown behavior.
func configureOAuthSQLite(t *testing.T, s *oauthSuite, migrations tsuite.Migrations) {
	t.Helper()
	s.Provider = &tsuite.SQLiteProvider{}
	s.Migrations = migrations
	s.Teardown = tsuite.TeardownTruncate
}

// configureOAuthPostgres selects PostgreSQL migrations and resolves its test
// database from the standard repository configuration.
func configureOAuthPostgres(t *testing.T, s *oauthSuite, migrations tsuite.Migrations) {
	t.Helper()
	s.Provider = &tsuite.PostgresProvider{}
	s.Migrations = migrations
	s.Teardown = tsuite.TeardownTruncate
	_, err := s.ResolveDSN("")
	require.NoError(t, err)
}

// runOAuthSuite loads provider-specific migrations and executes the shared
// behavioral suite.
func runOAuthSuite(t *testing.T, provider string, configure func(*testing.T, *oauthSuite, tsuite.Migrations)) {
	t.Helper()
	var (
		migrations tsuite.Migrations
		err        error
	)
	switch provider {
	case dsn.SQLite3:
		migrations, err = sqlite.LoadMigrations()
	case dsn.Postgres:
		migrations, err = postgres.LoadMigrations()
	default:
		t.Fatalf("unhandled provider %q", provider)
	}
	require.NoError(t, err)

	s := &oauthSuite{}
	configure(t, s, migrations)
	tsuite.Run(t, s)
}

// mustLoadClientSecret keeps client secret assertions readable while still
// failing at the exact secret lookup that did not behave as expected.
func mustLoadClientSecret(t *testing.T, repository *storeoauth.Repository, ctx context.Context, id ulid.ULID) string {
	t.Helper()
	secret, err := repository.LoadClientSecret(ctx, id)
	require.NoError(t, err)
	return secret
}

// mustLoadVerifier keeps PKCE assertions focused on the value and reports
// verifier lookup failures at the helper call site.
func mustLoadVerifier(t *testing.T, repository *storeoauth.Repository, ctx context.Context, id ulid.ULID) string {
	t.Helper()
	verifier, err := repository.LoadCodeVerifier(ctx, id)
	require.NoError(t, err)
	return verifier
}

// workerJitter gives each stress-test worker a small independent delay. The
// delay changes which worker reaches the lock first without choosing a winner
// in the test itself.
func workerJitter(worker, iteration int) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano() +
		int64(worker*1009+iteration*9176)))
	time.Sleep(time.Duration(rng.Intn(25)) * time.Millisecond)
}
