package postgres_test

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/coffer"
)

// TestSecretHoldConforms runs [coffer.RunSecretHoldConformsIntegration]
// against the suite's live [go.rtnl.ai/endeavor/pkg/store/postgres.Store] on endeavor_test.
func (s *storeTestSuite) TestSecretHoldConforms() {
	coffer.RunSecretHoldConformsIntegration(s.T(), s.store)
}

// TestRetireKey_EndToEnd runs [coffer.RunRetireKeyIntegration] against the
// suite's live [go.rtnl.ai/endeavor/pkg/store/postgres.Store] on endeavor_test.
func (s *storeTestSuite) TestRetireKey_EndToEnd() {
	s.clearCofferTables(context.Background())
	coffer.RunRetireKeyIntegration(s.T(), s.store)
}

// clearCofferTables removes coffer rows so retire integration is isolated from
// other suite methods and safe to re-run.
func (s *storeTestSuite) clearCofferTables(ctx context.Context) {
	require := s.Require()
	dsn := s.dsn.Clone()
	dsn.Path = testDB

	conn, err := sql.Open("postgres", dsn.String())
	require.NoError(err, "could not open test database for coffer cleanup")
	defer conn.Close()

	_, err = conn.ExecContext(ctx, "DELETE FROM coffer_secrets")
	require.NoError(err, "could not clear coffer_secrets")

	_, err = conn.ExecContext(ctx, "DELETE FROM coffer_keys")
	require.NoError(err, "could not clear coffer_keys")
}
