package conftest

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
	cofferconst "go.rtnl.ai/endeavor/pkg/coffer/const"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/postgres"
	"go.rtnl.ai/endeavor/pkg/storev2/sqlite"
	storev2suite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/x/dsn"
)

// ---------------------------------------------------------------------------
// Public types and options
// ---------------------------------------------------------------------------

// Provider aliases for suite configuration.
const (
	ProviderSQLite   = dsn.SQLite3
	ProviderPostgres = dsn.Postgres
)

// TestSuiteOptions configures how suite-backed tests are initialized.
type TestSuiteOptions struct {
	// Providers selects which backends run. Defaults to SQLite+Postgres.
	Providers []string
	// SkipBaseRefs disables ApplySuiteBaseRefs in SetupSuiteData.
	SkipBaseRefs bool
	// SkipCofferKeySeed disables SeedConfiguredCofferKeys in SetupSuiteData.
	SkipCofferKeySeed bool
}

// ---------------------------------------------------------------------------
// Public suite configuration and execution
// ---------------------------------------------------------------------------

// SuiteDefaults returns TestSuiteOptions configured with all available
// providers (currently SQLite and Postgres).
func SuiteDefaults() TestSuiteOptions {
	return TestSuiteOptions{
		Providers: []string{ProviderSQLite, ProviderPostgres},
	}
}

// ConfigureSuite sets provider, migrations, and teardown defaults on a DatabaseSuite.
//
// Use this inside suite constructors that already own a DatabaseSuite field.
func ConfigureSuite(t *testing.T, s *tsuite.DatabaseSuite, provider string) {
	t.Helper()

	switch provider {
	case dsn.SQLite3:
		m, err := sqlite.LoadMigrations()
		if err != nil {
			t.Fatalf("conftest: load sqlite migrations: %v", err)
		}
		s.Provider = &tsuite.SQLiteProvider{}
		s.Migrations = m
	case dsn.Postgres:
		m, err := postgres.LoadMigrations()
		if err != nil {
			t.Fatalf("conftest: load postgres migrations: %v", err)
		}
		s.Provider = &tsuite.PostgresProvider{}
		s.Migrations = m

		// Fail fast with a clear prerequisite when Postgres is not configured.
		if _, err := s.ResolveDSN(""); err != nil {
			t.Fatal("postgres not configured (set POSTGRES_DATABASE_URL, TEST_DATABASE_URL, TIDAL_DATABASE_URL, DATABASE_URL, or PGHOST)")
		}
	default:
		t.Fatalf("conftest: unsupported provider %q", provider)
	}

	s.Teardown = tsuite.TeardownTruncate
}

// RunSuites runs the same suite factory for each configured provider.
//
// opts.Providers defaults to [ProviderSQLite, ProviderPostgres] when empty.
//
// Example (with just SQLite):
//
//	opts := conftest.SuiteDefaults()
//	opts.Providers = []string{conftest.ProviderSQLite}
//	conftest.RunSuites(t, opts, func(provider string) suite.TestingSuite {
//		s := &mySuite{}
//		conftest.ConfigureSuite(t, &s.DatabaseSuite, provider)
//		return s
//	})
func RunSuites(t *testing.T, opts TestSuiteOptions, makeSuite func(provider string) suite.TestingSuite) {
	t.Helper()
	opts = normalizeSuiteOptions(opts)
	for _, provider := range opts.Providers {
		switch provider {
		case ProviderSQLite, ProviderPostgres:
			// valid provider
		default:
			t.Fatalf("conftest: unsupported provider %q", provider)
		}
		runSuite(t, provider, makeSuite)
	}
}

// ---------------------------------------------------------------------------
// Public data/bootstrap helpers for non-store suites
// ---------------------------------------------------------------------------

// ApplySuiteBaseRefs inserts common storev2 FK rows for the current provider.
//
// Call from SetupTest when your test needs FK parents from base_refs.sql.
func ApplySuiteBaseRefs(t *testing.T, s *tsuite.DatabaseSuite) {
	t.Helper()
	if err := storev2suite.ApplyBaseRefs(s.Context(), s.DB, s.DSN().Provider); err != nil {
		t.Fatalf("conftest: apply base refs: %v", err)
	}
}

// CofferKeyStore is the minimal store surface required to seed coffer_keys.
type CofferKeyStore interface {
	CreateCofferKey(ctx context.Context, row *models.CofferKey) error
}

// SeedConfiguredCofferKeys inserts coffer_keys rows for all configured key namespaces.
//
// This is intended for DB-backed suites that call coffer.Init in the code path under test.
func SeedConfiguredCofferKeys(t *testing.T, st CofferKeyStore, cfg config.CofferConfig) {
	t.Helper()
	if !cfg.Enabled {
		return
	}
	if len(cfg.Keys) == 0 {
		t.Fatal("conftest: coffer enabled but no keys configured")
	}
	for ns, key := range cfg.Keys {
		lck, err := key.Locker()
		if err != nil {
			t.Fatalf("conftest: parse coffer key for namespace %q: %v", ns, err)
		}
		row, err := newCofferKeyRow(ns, lck)
		if err != nil {
			t.Fatalf("conftest: build coffer row for namespace %q: %v", ns, err)
		}
		if err := st.CreateCofferKey(context.Background(), row); err != nil {
			t.Fatalf("conftest: seed coffer key namespace %q: %v", ns, err)
		}
	}
}

// SetupSuiteData applies default fixture setup for non-store integration tests.
//
// This helper is designed for tests outside pkg/storev2 that still need DB-backed setup.
func SetupSuiteData(
	t *testing.T, dbsuite *tsuite.DatabaseSuite, st CofferKeyStore, cfg config.Config, opts TestSuiteOptions,
) {
	t.Helper()
	if !opts.SkipBaseRefs {
		ApplySuiteBaseRefs(t, dbsuite)
	}
	if !opts.SkipCofferKeySeed {
		SeedConfiguredCofferKeys(t, st, cfg.Coffer)
	}
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

func runSuite(t *testing.T, provider string, makeSuite func(provider string) suite.TestingSuite) {
	t.Helper()
	tsuite.Run(t, makeSuite(provider))
}

func normalizeSuiteOptions(opts TestSuiteOptions) TestSuiteOptions {
	if len(opts.Providers) == 0 {
		opts.Providers = SuiteDefaults().Providers
	}
	return opts
}

// -----------------------------------------------------------------------------
// Internal coffer row helpers
// -----------------------------------------------------------------------------

// Creates a new CofferKey row for the given namespace and locker.
func newCofferKeyRow(ns string, lck interface {
	KeyID() []byte
	Edition() string
	Seal(namespace string, plaintext []byte) ([]byte, error)
}) (*models.CofferKey, error) {
	shibboleth, err := lck.Seal(cofferconst.ShibbolethNS, []byte(cofferconst.ShibbolethPlain))
	if err != nil {
		return nil, fmt.Errorf("seal shibboleth: %w", err)
	}
	return &models.CofferKey{
		KeyID:         append([]byte(nil), lck.KeyID()...),
		Namespace:     ns,
		LockerEdition: lck.Edition(),
		Shibboleth:    shibboleth,
		Active:        true,
	}, nil
}
