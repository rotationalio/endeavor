# Storev2 Planning Recap

## What Was Requested

The goal was to create a practical implementation plan to finish `pkg/storev2` most of the way, without wiring it into the rest of Endeavor yet. The work needed to be split into review-gated phases so each phase could stop for user review before the next one started.

The requested phases were:

1. Finish storev2 models against the Postgres migration schema, cross-check SQLite, and expand modelSuite CRUD coverage.
2. Add CRUD backend wrappers using the current `Store`/`Txn` patterns, including backend interfaces, `CompleteStore`, and mock support.
3. Compare `pkg/store` v1 against `pkg/storev2` and port only methods that clearly fit the v2 persisted schema and patterns.
4. Run focused storev2 verification only, using the provided Postgres database URL.

## How We Planned It

We first inspected the existing storev2 structure, migrations, model tests, CRUD wrapper examples, mock backend, and selected v1 store files. Three read-only subagents explored the main areas in parallel:

- Model coverage versus Postgres/SQLite migrations.
- Current storev2 backend/interface/mock patterns.
- V1 store API methods that do or do not map cleanly to storev2.

From that analysis, we identified that storev2 already had some model and CRUD coverage, but many migration-backed tables were missing complete models, modelSuite tests, public store wrappers, or v1-equivalent behavior.

## Decisions Locked

The plan was narrowed through user preference questions and follow-up clarification:

- Every migration table should get a first-class storev2 model, including association tables with composite keys.
- Postgres migrations are the source of truth, with SQLite cross-checked for logical compatibility.
- Storev2 should be schema-first: persisted models should match actual tables, not old v1 concepts.
- Because storev2 has `scores` and `reviews` but no `feedback` table, `Score` and `Review` are persisted now; Feedback/Evaluations-style API behavior is deferred until storev2 is wired into the app.
- Phase 2 should add CRUD wrappers for every practical Phase 1 persisted model.
- Phase 3 may include experiment, generation, review, and score methods if they are backed by real v2 tables and Phase 1/2 models.
- Tests should use external test packages such as `models_test`, `store_test`, and `mock_test`.
- New code should be organized into cohesive domain files with section headers where files contain multiple related models or method groups.

## What Was Produced

Four local plan files were created under `.cursor/plans`:

- `storev2-phase-1-models.md`
- `storev2-phase-2-crud-backends.md`
- `storev2-phases-3-4-methods-and-verification.md`
- `storev2-phase-4-verification.md`

The Phase 3 file originally included Phase 4, then Phase 4 was split into its own short verification plan.

## Plan Shape

Phase 1 focuses on models and modelSuite tests only. It tells the implementer to reconcile every table in the migrations, fix known mismatches like `TaskVersion`, replace persisted feedback assumptions with `Score`/`Review`, and test models against SQLite and Postgres.

Phase 2 focuses on CRUD plumbing. It tells the implementer to add `Txn` and `Store` methods, model-specific backend interfaces, `CompleteStore` embeddings, and mock callbacks/read-only coverage following the existing storev2 pattern.

Phase 3 focuses on persisted v1 behavior. It tells the implementer to port only methods that map cleanly to storev2 tables, such as scoped lists, lookups, coffer methods, grant redemption, integration status updates, review/score helpers, and experiment/generation methods where the v2 models support them.

Phase 4 is intentionally small. It only formats, checks lints, and runs focused storev2 tests with:

```shell
POSTGRES_DATABASE_URL="postgres://rotational:theeaglefliesatdawn@localhost:5432/postgres?sslmode=disable" go test ./pkg/storev2/...
```

The full Endeavor test suite is left for the user to run separately.
