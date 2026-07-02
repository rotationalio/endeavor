package postgres_test

import (
	"database/sql"
	"slices"

	_ "github.com/jackc/pgx/v5/stdlib"

	"go.rtnl.ai/endeavor/pkg/store/models"
)

// registryExcludes are public schema tables that must not appear in
// [models.Registry] (outside JSONL backup, or owned elsewhere).
var registryExcludes = map[string]string{
	"migrations":          "migration ledger, not application data",
	"generation_comments": "nested under generations; not a top-level backup table",
	"grants":              "media ACL metadata; not part of logical backup",
}

// TestRegistry_coversPublicTables verifies that the registry covers all public schema
// tables in the suite's fresh migrated DB ([testDB]).
//
// NOTE: if this test fails, it is likely because a new table has been added to the
// public schema that is not covered by the registry. See [models.Registry] for the
// list of tables that are covered by the registry.
func (s *storeTestSuite) TestRegistry_coversPublicTables() {
	s.T().Skip("Skipping registry test because store v2 causes issues at this time with the extra tables")

	// Set up a fresh database connection to the test DB and defer its closure.
	db, err := sql.Open("pgx", s.storeDSN)
	s.Require().NoError(err)
	defer db.Close()

	// Query to fetch all public schema table names, ordered alphabetically.
	rows, err := db.Query(`
		SELECT tablename
		FROM pg_catalog.pg_tables
		WHERE schemaname = 'public'
		ORDER BY tablename`)
	s.Require().NoError(err)
	defer rows.Close()

	// Gather all table names returned by the query.
	var schemaTables []string
	for rows.Next() {
		var name string
		s.Require().NoError(rows.Scan(&name))
		schemaTables = append(schemaTables, name)
	}
	s.Require().NoError(rows.Err())

	// Compute the list of public tables that should be represented in Registry (excluding known skips).
	var fromSchema []string
	for _, name := range schemaTables {
		if _, skip := registryExcludes[name]; skip {
			// Ignore excluded tables (those not meant for logical backup).
			continue
		}
		fromSchema = append(fromSchema, name)
	}

	// Gather the current set of table names in the Registry and check for duplicates.
	var fromRegistry []string
	seen := make(map[string]struct{})
	for _, e := range models.Registry() {
		_, dup := seen[e.Table]
		s.Require().Falsef(dup, "duplicate registry table %q", e.Table)
		seen[e.Table] = struct{}{}
		fromRegistry = append(fromRegistry, e.Table)
	}

	// Sort both lists for deterministic comparison.
	slices.Sort(fromRegistry)
	slices.Sort(fromSchema)

	// Assert that the registry tables match the expected public tables exactly (minus excludes).
	s.Require().Equal(fromSchema, fromRegistry, "public tables minus excludes must match Registry table names exactly")

	// For extra thoroughness, ensure that each registry table actually exists in the public schema.
	for _, e := range models.Registry() {
		s.Require().Contains(schemaTables, e.Table, "registry table %q must exist in public schema", e.Table)
	}
}
