// Package suite provides shared storev2 test fixtures: deterministic IDs, in-memory
// model builders, equality helpers, and SQL reference rows for model and store tests.
//
// Import as suite. Use tsuite for go.rtnl.ai/tidal/suite (database harness, migrations).
//
// Fixture layout:
//
//   - ids.go — stable FK IDs (suite.ProviderID, suite.TaskID, …) matching base_refs.sql
//   - values.go — fixed mock BaseModel/ULID/timestamp values for scan/prepare unit tests
//   - compare.go — shared equality helpers (times, stats, floats, nullable ULIDs)
//   - assert.go — testing.TB helpers such as suite.AssertBaseModelPrepared
//   - fixtures.go and testdata/ — suite.ApplyBaseRefs and suite.ApplyFixture load SQL rows
//   - <model>.go — per-model helpers; for Usage see usage.go, for Agent see agent.go, etc.
//
// Model helpers follow a consistent naming pattern: suite.NewFoo to build a row for
// create tests, suite.UpdateFoo to mutate one for update tests, suite.EqualFoo when
// custom comparison is needed. Some models also export extra helpers (for example
// suite.MustStatsBlob on usage.go). See the relevant file for what is available.
//
// Call suite.ApplyBaseRefs from SetupTest after truncation when tests need FK parents.
// Pass suite.NewFoo, suite.UpdateFoo, and suite.EqualFoo into tsuite.ConformsCRUD, or
// use the same builders in pkg/storev2 store tests.
package suite
