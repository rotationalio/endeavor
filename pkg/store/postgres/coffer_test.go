package postgres_test

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
)

// TestSecretHoldConforms runs [coffer.RunSecretHoldConformsIntegration]
// against the suite's live [go.rtnl.ai/endeavor/pkg/store/postgres.Store] on endeavor_test.
func (s *storeTestSuite) TestSecretHoldConforms() {
	coffer.RunSecretHoldConformsIntegration(s.T(), s.store)
}

// TestRetire_EndToEnd runs [coffer.RunRetireIntegration] against the live store.
func (s *storeTestSuite) TestRetire_EndToEnd() {
	s.clearCofferTables(context.Background())
	coffer.RunRetireIntegration(s.T(), s.store,
		config.CofferKey(conftest.TestCofferDefaultPEMHex),
		config.CofferKey(conftest.TestCofferKey2PEMHex),
	)
}

// clearCofferTables removes coffer rows so retire integration is isolated from
// other suite methods and safe to re-run.
func (s *storeTestSuite) clearCofferTables(ctx context.Context) {
	require := s.Require()
	conn, err := sql.Open("postgres", s.storeDSN)
	require.NoError(err, "could not open test database for coffer cleanup")
	defer conn.Close()

	_, err = conn.ExecContext(ctx, "DELETE FROM coffer_secrets")
	require.NoError(err, "could not clear coffer_secrets")

	_, err = conn.ExecContext(ctx, "DELETE FROM coffer_keys")
	require.NoError(err, "could not clear coffer_keys")
}
