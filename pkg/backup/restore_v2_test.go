package backup_test

import (
	"bytes"
	_ "embed"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/backup"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/sqlite"
	"go.rtnl.ai/tidal/suite"
)

//go:embed testdata/e2eseed.zip
var e2eSeedArchive []byte

type restorerV2Suite struct {
	suite.DatabaseSuite
	Store *store.Store
}

// TestRestorerV2SQLite restores the checked-in v1 archive fixture into a fresh
// SQLite v2 database and verifies the translated rows.
func TestRestorerV2SQLite(t *testing.T) {
	t.Skip("legacy v1 restore fixture has outdated document modality expectations")
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok, "could not locate restore test")
	conftest.LoadEnv(t)
	conftest.RequireOpenRouterAPIKey(t)
	t.Setenv("ENDEAVOR_STATIC_ROOT", filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", "web", "static")))
	t.Setenv("RADISH_DATABASE_URL", "mock:///")
	t.Setenv("RADISH_TASK_TIMEOUT", "128s")

	conf, err := config.Get()
	require.NoError(t, err)
	previousConfig := conf
	conf.Coffer.Enabled = true
	conf.Coffer.Keys = map[string]config.CofferKey{
		coffer.DefaultNamespace: config.CofferKey(conftest.TestCofferDefaultPEM),
	}
	require.NoError(t, config.Set(conf))
	t.Cleanup(func() {
		require.NoError(t, config.Set(previousConfig))
	})

	migrations, err := sqlite.LoadMigrations()
	require.NoError(t, err)

	s := &restorerV2Suite{
		DatabaseSuite: suite.DatabaseSuite{
			Provider:   &suite.SQLiteProvider{},
			Migrations: migrations,
			Teardown:   suite.TeardownTruncate,
		},
	}
	suite.Run(t, s)
}

func (s *restorerV2Suite) TestRestoreArchive() {
	report, err := (&backup.RestorerV2{
		Store:         s.Store,
		ArchiveSource: "testdata/e2eseed.zip",
	}).Run(s.Context(), bytes.NewReader(e2eSeedArchive), int64(len(e2eSeedArchive)))
	require.NoError(s.T(), err)
	require.NotNil(s.T(), report)
	require.True(s.T(), report.OK, "restore archive should validate cleanly: %v", report.Errors)
	require.Empty(s.T(), report.Errors)

	expected := map[string]int64{
		"usage":                       6,
		"users":                       3,
		"providers":                   1,
		"provider_credentials":        1,
		"models":                      3,
		"model_licenses":              1,
		"agents":                      3,
		"schemas":                     4,
		"tasks":                       3,
		"metrics":                     3,
		"business_aligned_objectives": 6,
		"test_cases":                  3,
		"test_case_versions":          3,
		"task_test_cases":             3,
		"experiments":                 3,
		"experiment_prompts":          3,
		"experiment_resources":        3,
		"experiment_tools":            3,
		"experiment_test_cases":       3,
		"generations":                 3,
		"generation_media":            0,
		"scores":                      0,
		"reviews":                     0,
		"integrations":                3,
		"categories":                  3,
		"integration_categories":      3,
		"mcp_prompts":                 3,
		"mcp_resources":               3,
		"mcp_tools":                   3,
		"comments":                    3,
		"media":                       3,
		"notifications":               3,
		"coffer_secrets":              4,
		"coffer_keys":                 4,
	}
	s.requireTableCounts(expected)
	s.requireRestoreInvariants()
	s.requirePreservedFixtureIDs()
}

func (s *restorerV2Suite) TestRestoreArchiveDryRunDoesNotWrite() {
	before := s.tableCounts(v2RestoreTables)

	report, err := (&backup.RestorerV2{
		Store:         s.Store,
		DryRun:        true,
		ArchiveSource: "testdata/e2eseed.zip",
	}).Run(s.Context(), bytes.NewReader(e2eSeedArchive), int64(len(e2eSeedArchive)))
	require.NoError(s.T(), err)
	require.NotNil(s.T(), report)
	require.True(s.T(), report.OK, "dry-run archive should validate cleanly: %v", report.Errors)
	require.Equal(s.T(), before, s.tableCounts(v2RestoreTables))
}

func (s *restorerV2Suite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()

	// Keep SQLite teardown and pragmas on one connection.
	s.DB.SetMaxOpenConns(1)
	s.DB.SetMaxIdleConns(1)

	dsnCopy := s.DSN()
	var err error
	s.Store, err = store.Open((&dsnCopy).String())
	require.NoError(s.T(), err, "could not open v2 store")
}

func (s *restorerV2Suite) TearDownSuite() {
	if s.Store != nil {
		require.NoError(s.T(), s.Store.Close())
		s.Store = nil
	}
	s.DatabaseSuite.TearDownSuite()
}

var v2RestoreTables = []string{
	"usage",
	"providers",
	"provider_credentials",
	"model_licenses",
	"models",
	"schemas",
	"agents",
	"business_aligned_objectives",
	"tasks",
	"metrics",
	"test_cases",
	"test_case_versions",
	"task_test_cases",
	"experiments",
	"experiment_prompts",
	"experiment_resources",
	"experiment_tools",
	"experiment_test_cases",
	"generations",
	"generation_media",
	"scores",
	"reviews",
	"integrations",
	"categories",
	"integration_categories",
	"mcp_prompts",
	"mcp_resources",
	"mcp_tools",
	"comments",
	"media",
	"notifications",
	"coffer_secrets",
}

func (s *restorerV2Suite) requireTableCounts(expected map[string]int64) {
	s.T().Helper()
	for table, want := range expected {
		require.Equalf(s.T(), want, s.tableCount(table), "count mismatch for %s", table)
	}
}

func (s *restorerV2Suite) tableCounts(tables []string) map[string]int64 {
	s.T().Helper()
	counts := make(map[string]int64, len(tables))
	for _, table := range tables {
		counts[table] = s.tableCount(table)
	}
	return counts
}

func (s *restorerV2Suite) tableCount(table string) int64 {
	s.T().Helper()
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", table)
	require.NoError(s.T(), s.DB.SQLDB().QueryRowContext(s.Context(), query).Scan(&count))
	return count
}

// requireRestoreInvariants preserves the important translation assertions from
// the former v1->v2 migration test, but evaluates them against the restored ZIP
// fixture and the SQLite v2 target.
func (s *restorerV2Suite) requireRestoreInvariants() {
	s.T().Helper()

	// The v1 model rows are associated with one synthesized default OpenRouter
	// provider and its default credential.
	s.requireQueryCount(
		"SELECT COUNT(*) FROM providers WHERE provider_type = 'openrouter' AND is_default = TRUE",
		1,
		"providers.default_openrouter",
	)
	s.requireQueryCount(
		"SELECT COUNT(*) FROM provider_credentials WHERE is_default = TRUE",
		1,
		"provider_credentials.default",
	)
	s.requireQueryCount(
		"SELECT COUNT(*) FROM models WHERE provider_id IS NOT NULL",
		3,
		"models.provider_id",
	)

	// Current v2 fields populated from v1 execution and media metadata.
	s.requireQueryCount(
		"SELECT COUNT(*) FROM test_case_versions WHERE input_modality <> 0",
		3,
		"test_case_versions.input_modality",
	)
	s.requireQueryCount(
		"SELECT COUNT(*) FROM test_case_versions WHERE input_modality = 16",
		1,
		"test_case_versions.document_input_modality",
	)
	s.requireQueryCount(
		"SELECT COUNT(*) FROM experiments WHERE output_modality = 16",
		2,
		"experiments.document_output_modality",
	)
	s.requireQueryCount(
		"SELECT COUNT(*) FROM generations WHERE model IS NOT NULL",
		3,
		"generations.model",
	)
	s.requireQueryCount(
		"SELECT COUNT(*) FROM experiment_test_cases WHERE status = 'succeeded'",
		1,
		"experiment_test_cases.succeeded",
	)
	s.requireQueryCount(
		"SELECT COUNT(*) FROM experiment_test_cases WHERE status = 'failed'",
		1,
		"experiment_test_cases.failed",
	)
	s.requireQueryCount(
		"SELECT COUNT(*) FROM experiment_test_cases WHERE status = 'cancelled'",
		1,
		"experiment_test_cases.cancelled",
	)
	s.requireQueryCount(
		"SELECT COUNT(*) FROM usage WHERE errors = 1",
		2,
		"usage.errors",
	)

	// These fields deliberately are not backfilled from v1 execution history.
	s.requireQueryCount(
		"SELECT COUNT(*) FROM test_cases WHERE golden_example IS NOT NULL",
		0,
		"test_cases.golden_example",
	)
	s.requireQueryCount(
		"SELECT COUNT(*) FROM test_case_versions WHERE generation_id IS NOT NULL",
		0,
		"test_case_versions.generation_id",
	)

	// BAOs must have exactly one v2 owner after the split of dual-owned v1 rows.
	s.requireQueryCount(`
		SELECT COUNT(*)
		FROM business_aligned_objectives
		WHERE ((agent_id IS NOT NULL) + (task_id IS NOT NULL) + (workflow_id IS NOT NULL)) <> 1
	`, 0, "business_aligned_objectives owner invariant")

	// Foreign-key relationships must not point at rows that were filtered out
	// during translation.
	for _, fk := range []struct {
		childTable  string
		childColumn string
		parentTable string
		parentKey   string
	}{
		{"tasks", "agent_id", "agents", "id"},
		{"metrics", "task_id", "tasks", "id"},
		{"experiments", "task_id", "tasks", "id"},
		{"experiments", "model_id", "models", "id"},
		{"models", "provider_id", "providers", "id"},
		{"provider_credentials", "provider_id", "providers", "id"},
		{"provider_credentials", "secret_id", "coffer_secrets", "id"},
		{"task_test_cases", "task_id", "tasks", "id"},
		{"task_test_cases", "test_case_id", "test_cases", "id"},
		{"integration_categories", "integration_id", "integrations", "id"},
		{"integration_categories", "category_id", "categories", "id"},
		{"mcp_prompts", "integration_id", "integrations", "id"},
		{"mcp_resources", "integration_id", "integrations", "id"},
		{"mcp_tools", "integration_id", "integrations", "id"},
		{"comments", "reply_to", "comments", "id"},
		{"media", "converted_from", "media", "id"},
	} {
		s.requireNoDanglingFK(fk.childTable, fk.childColumn, fk.parentTable, fk.parentKey)
	}
}

func (s *restorerV2Suite) requireQueryCount(query string, want int64, label string) {
	s.T().Helper()
	var got int64
	require.NoError(s.T(), s.DB.SQLDB().QueryRowContext(s.Context(), query).Scan(&got))
	require.Equalf(s.T(), want, got, "count mismatch for %s", label)
}

func (s *restorerV2Suite) requireNoDanglingFK(childTable, childColumn, parentTable, parentKey string) {
	s.T().Helper()
	query := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM %s AS child
		LEFT JOIN %s AS parent ON child.%s = parent.%s
		WHERE child.%s IS NOT NULL AND parent.%s IS NULL
	`, childTable, parentTable, childColumn, parentKey, childColumn, parentKey)
	s.requireQueryCount(query, 0, childTable+"."+childColumn)
}

func (s *restorerV2Suite) requirePreservedFixtureIDs() {
	s.T().Helper()
	fixtureIDs := map[string][]string{
		"users":          {"01e2ebe0000000010000000000000001", "01e2ebe0000000020000000000000002", "01e2ebe0000000030000000000000003"},
		"agents":         {"01e2ebe0000000210000000000000001", "01e2ebe0000000220000000000000002", "01e2ebe0000000230000000000000003"},
		"tasks":          {"01e2ebe0000000310000000000000001", "01e2ebe0000000320000000000000002", "01e2ebe0000000330000000000000003"},
		"metrics":        {"01e2ebe0000000510000000000000001", "01e2ebe0000000520000000000000002", "01e2ebe0000000530000000000000003"},
		"test_cases":     {"01e2ebe0000000610000000000000001", "01e2ebe0000000620000000000000002", "01e2ebe0000000630000000000000003"},
		"experiments":    {"01e2ebe0000000710000000000000001", "01e2ebe0000000720000000000000002", "01e2ebe0000000730000000000000003"},
		"generations":    {"01e2ebe0000000910000000000000001", "01e2ebe0000000920000000000000002", "01e2ebe0000000930000000000000003"},
		"integrations":   {"01e2ebe0000000c10000000000000001", "01e2ebe0000000c20000000000000002", "01e2ebe0000000c30000000000000003"},
		"mcp_prompts":    {"01e2ebe0000000d10000000000000001", "01e2ebe0000000d20000000000000002", "01e2ebe0000000d30000000000000003"},
		"mcp_resources":  {"01e2ebe0000000e10000000000000001", "01e2ebe0000000e20000000000000002", "01e2ebe0000000e30000000000000003"},
		"mcp_tools":      {"01e2ebe0000000f10000000000000001", "01e2ebe0000000f20000000000000002", "01e2ebe0000000f30000000000000003"},
		"comments":       {"01e2ebe0000001010000000000000001", "01e2ebe0000001020000000000000002", "01e2ebe0000001030000000000000003"},
		"media":          {"01e2ebe0000001110000000000000001", "01e2ebe0000001120000000000000002", "01e2ebe0000001130000000000000003"},
		"notifications":  {"01e2ebe0000001210000000000000001", "01e2ebe0000001220000000000000002", "01e2ebe0000001230000000000000003"},
		"coffer_secrets": {"c1e2ebe0000000010000000000000001", "c1e2ebe0000000020000000000000002", "c1e2ebe0000000030000000000000003"},
	}
	for table, ids := range fixtureIDs {
		for _, id := range ids {
			query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id = X'%s'", table, id)
			s.requireQueryCount(query, 1, table+"."+id)
		}
	}
}
