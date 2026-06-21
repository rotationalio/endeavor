# Storev2 Phase 3: Persisted V1 Methods

## Objective

Phase 3 compares `pkg/store` v1 against `pkg/storev2` and ports only methods that map to persisted storev2 tables and models. Final cleanup and verification are covered by the separate Phase 4 plan.

## Prerequisites

Do not start Phase 3 until Phases 1 and 2 have been completed and reviewed.

Phase 1 should have:

- First-class models for all migration tables.
- Storev2 model tests against SQLite and Postgres.
- Persisted `Score` and `Review` models.
- No persisted `Feedback` model unless a real `feedback` table has been added, which is not expected.

Phase 2 should have:

- `Txn`/`Store` CRUD wrappers for practical persisted models.
- `WhateverStore` backend interfaces embedded in `CompleteStore`.
- `mock.Store` updated to implement `CompleteStore`.
- Focused storev2 tests passing.

## Locked Scope

- Work only under [`pkg/storev2`](../../pkg/storev2), except reading [`pkg/store`](../../pkg/store) as a behavior reference.
- Do not wire storev2 into the rest of Endeavor in this project.
- Do not add app behavior that requires modifying packages outside `pkg/storev2`.
- Port persisted behavior only. If v1 has a method whose concept does not exist in storev2 tables, defer it until storev2 is wired into the app and behavior changes are required.
- Do not add a persisted `FeedbackStore`; storev2 has `scores` and `reviews`, not `feedback`.
- Use real SQLite and Postgres backends for Phase 3 method tests. Do not use mocks for these method behavior tests.
- No Phase 3 method-scope options remain open. Include experiment, generation, review, and score methods only when they map to persisted Phase 1 models and Phase 2 wrappers; defer non-persisted Feedback/Evaluations behavior.

## Code Organization Rules

- Keep new store method code grouped by domain. Do not create a giant v1 compatibility file, and do not scatter closely related methods across many tiny files.
- Prefer extending the Phase 2 domain files when adding scoped list, lookup, or status methods for that domain.
- Split a domain file only when it becomes difficult to scan or mixes unrelated concepts.
- Use section headers for distinct groups inside larger files:

  ```go
  //=============================================================================
  // Scoped Lists
  //=============================================================================
  ```

- Keep method ordering predictable:
  - constants/custom SQL
  - `Txn` methods
  - `Store` wrappers
  - helpers
- Backend-specific Postgres/SQLite overrides should live in matching domain files under [`pkg/storev2/postgres`](../../pkg/storev2/postgres) and [`pkg/storev2/sqlite`](../../pkg/storev2/sqlite), only when generic code is not enough.
- Avoid underscore production filenames unless already established locally. Prefer `integrations.go`, `generations.go`, `cofferkeys.go`, or grouped domain files.
- All new tests must use external test packages:
  - [`pkg/storev2`](../../pkg/storev2): `package store_test`.
  - [`pkg/storev2/postgres`](../../pkg/storev2/postgres), only if direct backend override tests are unavoidable: `package postgres_test`.
  - [`pkg/storev2/sqlite`](../../pkg/storev2/sqlite), only if direct backend override tests are unavoidable: `package sqlite_test`.
- Prefer testing through public `Store` methods. Use `WithTx`/`Txn` in tests only when the transaction-specific behavior is the subject of the test.

## V1 Comparison Findings To Use

The prior comparison found current `storev2` public API only exposes:

- `AgentStore`
- `ProviderStore`
- `ModelStore`
- `LicenseStore`

All other v1 surface area in [`pkg/store/store.go`](../../pkg/store/store.go) was absent at the time of analysis.

V1 methods/files worth using as behavioral references:

- [`pkg/store/postgres/media_test.go`](../../pkg/store/postgres/media_test.go): media CRUD and list filters.
- [`pkg/store/postgres/grants_test.go`](../../pkg/store/postgres/grants_test.go): concurrent single-use `RedeemGrant`.
- [`pkg/store/postgres/coffer_test.go`](../../pkg/store/postgres/coffer_test.go): coffer conformance/key retirement behavior.
- [`pkg/store/postgres/agents_test.go`](../../pkg/store/postgres/agents_test.go): slug behavior if relevant.
- [`pkg/store/postgres/tasks_test.go`](../../pkg/store/postgres/tasks_test.go): slug behavior if relevant.
- [`pkg/store/postgres/experiments_test.go`](../../pkg/store/postgres/experiments_test.go): experiment capability behavior only if Phase 1/2 model/API support is complete and persisted.
- [`pkg/store/postgres/generations_test.go`](../../pkg/store/postgres/generations_test.go): generation retrieval behavior only if Phase 1/2 generation API support is complete and persisted.

V1 areas to defer unless storev2 already has persisted models and a clear Phase 1/2 API:

- Dashboard summary materialization.
- Setup banner counts.
- Run/run-task APIs.
- Legacy `LLMStore` as-is; v2 splits this into provider/model/license concepts.
- Compass bulk creator helpers.
- Feedback aggregation APIs that depend on the missing v2 `feedback` table.
- ENDB/registry/snapshot/iteration tooling.

## Phase 3: Method Porting

### Goal

Port v1-inspired methods that are clearly backed by storev2 persisted tables and are useful without app-wide wiring.

### Implementation Pattern

Use storev2 patterns, not v1 transaction architecture:

- Add `Txn` methods first.
- Add `Store` wrappers that call `WithTx` or `WithReadOnly`.
- Use backend-specific overrides only where generic `tidal.CRUD` or `filter.ListFilter` cannot express the query.
- Keep query methods in storev2 style even if v1 names differ.
- Use the v1 tests as behavioral cases, not as code to copy directly.

### Prioritized Method Categories

Implement these when Phase 1/2 models and CRUD wrappers exist.

#### Exists And Lookup Methods

Add stable identity lookups where there is a slug or composite uniqueness constraint:

- `AgentExists` already exists; review and fix if Phase 1 model changes require it.
- `TaskExists` by `ulid.ULID` or slug.
- `ExperimentExists` by `ulid.ULID` or slug.
- Optional model/provider/license slug lookups only if needed by existing storev2 conventions and tests.

Use explicit behavior:

- Missing ID/slug returns the repo's standard missing/invalid error.
- Not found returns the repo's standard not found error.
- Ambiguous unsupported identifier type returns the repo's standard invalid type/unknown identifier error.

#### Scoped List Methods

Add scoped list methods where the table relationship is persisted:

- Tasks by agent: `tasks.agent_id`.
- Metrics by task: `metrics.task_id`.
- Experiments by task: `experiments.task_id`.
- Generations by experiment: `generations.experiment_id`.
- Generations by task version: `generations.task_version_id`.
- Comments by object: `comments.object_type`, `comments.object_id`.
- Notifications by recipient: `notifications.recipient_id`.
- MCP prompts/resources/tools by integration: `integration_id`.
- Media filtered by `content_type` and/or `created_by`.
- Reviews by experiment/user where useful.
- Scores by review, reviewer, generation, metric, or experiment through joins only if the join is straightforward and persisted.

Prefer backend-specific SQL for scoped lists if `filter.ListFilter` would make callers awkward or unsafe.

#### Coffer Methods

Port the persisted coffer behavior from v1 because it encodes important database semantics:

- `CreateCofferKey`
- `ListCofferKeys`
- `RetrieveCofferKey`
- `CreateSecret`
- `RetrieveSecret`
- `ReplaceSecret`
- `DeleteSecret`
- `CompareAndSwapSecret`
- `ListSecrets`
- `CountSecrets`

Preserve namespace-aware secret behavior if Phase 1/2 kept `namespace + id` as the logical key.

#### Grant Methods

Port grant behavior that is backed by the `grants` table:

- `CreateGrant`
- `RedeemGrant`

`RedeemGrant` must handle:

- Expiration.
- `max_uses`.
- `use_count`.
- Single-use deletion or equivalent final-use behavior.
- Concurrency/locking on Postgres.
- SQLite-compatible behavior, with tests adjusted for SQLite's locking model where necessary.

Use [`pkg/store/postgres/grants_test.go`](../../pkg/store/postgres/grants_test.go) as the behavioral reference.

#### Integration Status Methods

Port only persisted status helpers:

- `UpdateIntegrationStatus`
- `AtomicUpdateIntegrationStatus`

The atomic method must prove the expected-current-status check works and does not update rows in the wrong state.

#### Reviews And Scores

Port review and score behavior only around persisted v2 tables:

- `LookupReview(experimentID, userID)`.
- `UpdateReviewCounts` only if it can be computed from `scores` and `experiment_test_cases` without adding stored columns that do not exist.
- Score create/update/delete/list helpers that match the `scores` table.

Do not port v1 `CreateFeedback`, `UpdateFeedback`, `DeleteFeedback`, `GenerationFeedback`, `ListFeedback`, `ListEvaluations`, or `ListEvaluationsSummary` as persisted feedback methods. Those require app/API behavior design over v2 `scores` and should be deferred until the store is wired into the app.

#### Experiments And Generations

Because the user chose broader persisted coverage, include experiment and generation methods if Phase 1/2 produced complete persisted models:

- `ListExperiments` scoped to task.
- `CreateExperiment`.
- `RetrieveExperiment`.
- `UpdateExperiment`.
- `DeleteExperiment`.
- Experiment capability association methods only if they map directly to `experiment_prompts`, `experiment_resources`, and `experiment_tools`.
- `ListGenerations` scoped to experiment or task version.
- `CreateGeneration`.
- `RetrieveGeneration`.
- `UpdateGeneration`.
- `DeleteGeneration`.

Do not add run/run-task compatibility methods. Storev2 has different persisted concepts for execution state.

### Real Backend Test Suite

Add backend behavior tests under [`pkg/storev2`](../../pkg/storev2).

The suite should:

- Run against SQLite and Postgres.
- Use storev2 migrations.
- Open actual storev2 backends, not mocks.
- Use the provided Postgres test URL:

```shell
POSTGRES_DATABASE_URL="postgres://rotational:theeaglefliesatdawn@localhost:5432/postgres?sslmode=disable"
```

Suggested structure:

- A shared suite modeled after [`pkg/storev2/models/models_test.go`](../../pkg/storev2/models/models_test.go), but exercising public `Store` and `Txn` methods.
- Helpers to seed minimal dependency rows for FK-heavy tests.
- Table-specific cleanup through the suite teardown/migration provider instead of ad hoc global cleanup when possible.
- Keep helpers in external test files. Do not switch to internal package tests to access unexported helpers.

Test expectations:

- Tests call public `Store` methods for normal behavior.
- Tests may call `WithTx` and `Txn` methods when transaction semantics are important.
- Tests should run the same cases for SQLite and Postgres unless a DB-specific locking behavior requires separate assertions.
- Use v1 tests as case inventory, but rewrite in storev2 style.

Minimum test cases:

- Scoped list methods return only rows in scope.
- Exists/lookup methods handle ULID, slug, not found, and invalid identifiers.
- Media list filters match v1 behavior for content type and created-by.
- Coffer secret CAS succeeds with matching old cipher and fails with stale old cipher.
- Coffer key list/retrieve behavior matches persisted rows.
- `RedeemGrant` handles expiration, max uses, and concurrent single-use redemption.
- `AtomicUpdateIntegrationStatus` updates only when current status matches expectation.
- Review lookup works for experiment/user.
- Score CRUD/composite-key retrieval works.
- Experiment/generation CRUD and scoped list behavior works if those methods are included.

### Phase 3 Verification

Run:

```shell
POSTGRES_DATABASE_URL="postgres://rotational:theeaglefliesatdawn@localhost:5432/postgres?sslmode=disable" go test ./pkg/storev2/...
```

If failures are isolated, rerun narrower packages while debugging. Do not run all Endeavor tests.

### Phase 3 Stop Point

Stop after Phase 3. Summarize:

- Which v1-inspired methods were ported.
- Which methods were intentionally deferred because storev2 lacks persisted backing or app behavior is not wired yet.
- Which tests were ported from v1 behavior.
- SQLite/Postgres test results.

Do not start Phase 4 until the user reviews and approves. Use [`storev2-phase-4-verification.md`](storev2-phase-4-verification.md) for the final verification plan.
