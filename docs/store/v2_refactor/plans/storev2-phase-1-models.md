# Storev2 Phase 1: Models And ModelSuite

## Objective

Implement and verify every `pkg/storev2` model that corresponds to the Postgres migration schema, cross-checking SQLite for compatibility. This phase stops after model work and model tests; do not add `Store`/`Txn` CRUD wrappers yet.

## Locked Decisions

- Treat [`pkg/storev2/postgres/migrations`](../../pkg/storev2/postgres/migrations) as the source of truth.
- Cross-check [`pkg/storev2/sqlite/migrations`](../../pkg/storev2/sqlite/migrations) and keep logical table coverage aligned.
- Every migration table gets a first-class model, including association tables with composite keys.
- Use schema-first persisted models only. If a concept does not exist as a table, do not invent persistence for it in Phase 1.
- `Feedback` is not persisted in storev2 because there is no `feedback` table. Add/finish persisted `Score` and `Review` models instead. Any Feedback/Evaluations API shape is deferred until storev2 is wired into app behavior.
- Fix existing mismatches directly; do not preserve compatibility with in-progress storev2 structs when they conflict with migrations.
- No options remain open for Phase 1. If implementation discovers a genuinely new schema ambiguity, stop and ask before choosing a behavior that changes the persisted model contract.

## Code Organization Rules

- Keep production files cohesive and reasonably sized. Do not create a giant catchall model file, and do not create tiny one-struct files for trivial association rows when they clearly belong with an owning domain.
- One file per model is acceptable when the model has substantial fields, validation, custom scan behavior, or dedicated helpers.
- Group small association models with the domain that owns the relationship:
  - Task relationships belong with task models.
  - Experiment relationships belong with experiment/test-case models.
  - Integration category relationships belong with integration/category models.
  - Media join rows belong with media/generation/test-case models if that keeps the file readable.
- When a file contains multiple models or multiple distinct groups, add Go section headers for internal organization. Use the repo style with matching delimiter lines:

  ```go
  //=============================================================================
  // Task Model
  //=============================================================================
  ```

- Avoid underscore production filenames. Prefer `taskversions.go` or colocating in `tasks.go` over `task_versions.go`, unless there is already a strong local convention for that package.
- Keep generated or mechanical code out of unrelated files. Do not reorder existing files just for aesthetics.
- All new tests must use the external test package for the package under test, for example `package models_test` for [`pkg/storev2/models`](../../pkg/storev2/models). If a test seems to require package-internal access, first try testing through exported behavior or adding a small exported helper only if it belongs in the API; otherwise stop and ask for review before adding an internal-package test.

## Existing Findings To Use

Subagent findings already established the logical table set is the same in Postgres and SQLite:

- Core agentic tables: `providers`, `models`, `licenses`, `agents`, `environments`, `business_aligned_objectives`, `tasks`, `task_versions`, `usage`, `task_environments`, `generations`, `generation_media`, `experiments`, `schemas`, `metrics`, `scores`, `test_cases`, `test_case_versions`, `test_case_attachments`, `task_test_cases`, `experiment_test_cases`, `media`, `users`, `reviews`.
- Integrations and MCP tables: `integrations`, `mcp_prompts`, `mcp_resources`, `mcp_tools`, `experiment_prompts`, `experiment_resources`, `experiment_tools`, `task_version_integrations`, `categories`, `integration_categories`.
- UX/security tables: `comments`, `notifications`, `coffer_keys`, `coffer_secrets`, `grants`.

CRUD conformance already exists for:

- `Provider`, `Model`, `License`, `Integration`, `MCPPrompt`, `MCPResource`, `MCPTool`, `Media`, `Metric`, `Comment`, `Notification`, `User`.

Unit tests exist for some prepare/validate behavior, including:

- `Agent`, `Provider`, `Model`, `License`, `Metric`, `Notification`, `CofferKey`, `CofferSecret`, `Grant`, and helper types.

Known model problems to fix:

- [`pkg/storev2/models/task.go`](../../pkg/storev2/models/task.go): `TaskVersion` currently includes fields that do not match `task_versions`. The migration has `task_id`, `experiment_id`, `usage_id`, `version`, `horizon`, `created`, `modified`; it does not have `state` or embedded usage summary columns.
- [`pkg/storev2/models/experimentation.go`](../../pkg/storev2/models/experimentation.go): `TestCase` is a stub and does not model `test_cases`.
- [`pkg/storev2/models/feedback.go`](../../pkg/storev2/models/feedback.go): `Feedback` represents v1 behavior. Storev2 has `scores` and `reviews`, not a `feedback` table.
- [`pkg/storev2/models/usage.go`](../../pkg/storev2/models/usage.go): `Usage`/`UsageSummary` are helper structs only. Add a persisted `Usage` model for the `usage` table if this name remains appropriate, or split helper and row structs clearly.
- Existing files for `Agent`, `BAO`, `Task`, `CofferKey`, `CofferSecret`, and `Grant` lack modelSuite CRUD/round-trip coverage even if they have unit tests.

## Model Implementation Pattern

Follow existing storev2 `tidal.Model` style:

```go
var _ tidal.Model = (*ModelName)(nil)

func (m *ModelName) Scan(op tidal.Operation, scanner tidal.Scanner) error {
 return scanner.Scan(
  &m.ID,
  // fields in migration column order
 )
}

func (m *ModelName) Fields(op tidal.Operation) []string {
 return modelNameFields[:]
}

func (m *ModelName) Params(op tidal.Operation) []sql.NamedArg {
 switch op {
 case tidal.Update:
  return []sql.NamedArg{
   {Name: "id", Value: m.ID},
   // updatable fields
   {Name: "modified", Value: m.Modified},
  }
 default:
  return []sql.NamedArg{
   {Name: "id", Value: m.ID},
   // create fields
   {Name: "created", Value: m.Created},
   {Name: "modified", Value: m.Modified},
  }
 }
}
```

For each table:

- Fields must match the migration column names and scan order.
- `Params(tidal.Create)` must include all inserted columns.
- `Params(tidal.Update)` must include only intended mutable columns and the lookup key.
- `Prepare` should set IDs, timestamps, slugs, and local defaults.
- `Validate` should cover `NOT NULL`, obvious length constraints, required foreign-key IDs, and local invariants.
- Do not validate by querying related tables in models; model validation should stay local.

## Concrete Model Tasks

1. Audit the already-covered models and correct any column/type mismatches against migrations:
   - `Provider`, `Model`, `License`, `Agent`, `BAO`, `Task`, `TaskVersion`, `Metric`, `Media`, `User`, `Integration`, `MCPPrompt`, `MCPResource`, `MCPTool`, `Comment`, `Notification`, `CofferKey`, `CofferSecret`, `Grant`.
2. Add or finish persisted models for:
   - `Usage`
   - `Environment`
   - `Experiment`
   - `Schema`
   - `Generation`
   - `Review`
   - `Score`
   - `TestCase`
   - `TestCaseVersion`
   - `Category`
3. Add first-class association models for composite-key tables:
   - `TaskEnvironment`
   - `GenerationMedia`
   - `TestCaseAttachment`
   - `TaskTestCase`
   - `ExperimentTestCase`
   - `ExperimentPrompt`
   - `ExperimentResource`
   - `ExperimentTool`
   - `TaskVersionIntegration`
   - `IntegrationCategory`
4. Organize model files by cohesion using the locked grouping rules above. Use these defaults unless a file becomes too large:
   - `task.go` or `tasks.go`: `Task`, `TaskVersion`, `TaskEnvironment`, `TaskTestCase`, and `TaskVersionIntegration`, split only if the file becomes hard to scan.
   - `experimentation.go`: `Experiment`, `TestCase`, `TestCaseVersion`, `ExperimentTestCase`, `ExperimentPrompt`, `ExperimentResource`, and `ExperimentTool`.
   - `media.go`: `Media`, `GenerationMedia`, and `TestCaseAttachment` if this remains readable; otherwise split generation/test-case join rows into their owning domain files.
   - `integrations.go`: `Integration`, `Category`, and `IntegrationCategory`, with section headers for integration fields versus category fields.
   - `feedback.go`: do not make this a persisted model file. Replace it with `scores.go`/`reviews.go` for persisted `Score` and `Review`, and keep only non-persisted helper types if another storev2 test already requires them.
5. For `Score`, use the `scores` table shape:
   - Composite primary key: `reviewer_id`, `generation_id`, `metric_id`.
   - Columns: `reviewer_id`, `generation_id`, `metric_id`, `review_id`, `score`, `created`, `modified`.
   - This replaces persisted v1 feedback rows for Phase 1 purposes.
6. For `Review`, use the `reviews` table shape:
   - Columns: `id`, `experiment_id`, `user_id`, `status`, `created`, `modified`.
   - The migration comment says percent complete and next case are calculated from `scores` and `experiment_test_cases`, not stored.
7. For `Usage`, model the persisted aggregate row:
   - Columns: `id`, `invocations`, `latency`, `input_tokens`, `output_tokens`, `total_tokens`, `api_cost`, `energy_cost`, `created`, `modified`.
   - Confirm the correct Go field/scanner types for `go.rtnl.ai/x/stats` values and DB `BYTEA`/`BLOB`.

## ModelSuite Test Requirements

Use [`pkg/storev2/models/models_test.go`](../../pkg/storev2/models/models_test.go) as the shared suite. It already runs SQLite and Postgres migrations:

```go
func TestModelsSQLite(t *testing.T) {
 runModelSuite(t, dsn.SQLite3, configureSQLite)
}

func TestModelsPostgres(t *testing.T) {
 runModelSuite(t, dsn.Postgres, configurePostgres)
}
```

For each persisted model:

- Add a `TestXCRUDConformance` method on `modelSuite`.
- Use `tsuite.ConformsCRUD` with `CRUDShape`, `CRUDScan`, and `CRUDRoundTrip` when possible.
- For FK-heavy models, seed minimal dependencies in the conformance setup.
- Put all new test files in `package models_test`, not `package models`.
- For composite primary-key association models, use CRUD conformance only if `tidal` supports the key shape cleanly. Otherwise write explicit modelSuite tests that prove:
  - `Fields` matches the migration columns.
  - `Params` contains expected named args.
  - `Scan` works.
  - A real SQLite/Postgres migrated DB can insert, retrieve/list, update if mutable, and delete the row.

Minimum new or expanded test files:

- `bao_test.go`
- `task_test.go`
- `taskversion_test.go`
- `usage_test.go`
- `environment_test.go`
- `experiment_test.go`
- `schema_test.go`
- `generation_test.go`
- `review_test.go`
- `score_test.go`
- `testcase_test.go`
- `category_test.go`
- Association model tests, grouped by file with their owning model area.

## Verification

Run only storev2 model tests in this phase:

```shell
POSTGRES_DATABASE_URL="postgres://rotational:theeaglefliesatdawn@localhost:5432/postgres?sslmode=disable" go test ./pkg/storev2/models
```

Also run the same package without the env if useful to confirm SQLite behavior remains local:

```shell
go test ./pkg/storev2/models
```

If Postgres is unavailable, report the skip/failure clearly; do not start Docker or compose.

## Stop Point

Stop after Phase 1. Summarize:

- Which models were added or corrected.
- Which association tables required custom tests instead of standard CRUD conformance.
- Any migration/schema mismatches found between Postgres and SQLite.
- Exact test command results.

Do not start Phase 2 until the user reviews and approves.
