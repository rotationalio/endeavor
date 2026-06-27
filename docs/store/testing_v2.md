# Testing Store v2

This guide explains how to test `pkg/storev2` changes with reliable coverage and clear ownership between model, store, and backend-specific behavior.

Related docs: [`adding_model_v2.md`](./adding_model_v2.md), [`adding_backend_v2.md`](./adding_backend_v2.md).

## Test Layers

Use the smallest layer that proves the behavior, then add higher-layer tests when behavior crosses boundaries.

- Model tests (`pkg/storev2/models/*_test.go`)
  - CRUD conformance and model-level method validation.
- Store tests (`pkg/storev2/*_test.go`)
  - API behavior through `Store` and transactional boundaries, including cross-provider runs (`TestStoreSQLite`, `TestStorePostgres` in `store_suite_test.go`).
- Provider package tests (`pkg/storev2/postgres`, `pkg/storev2/sqlite`) when present
  - Backend-specific SQL and concurrency semantics that need isolated provider coverage.
- Mock backend tests (`pkg/storev2/mock`)
  - Fallback path and interaction assertions.

## Model Test Pattern

Most model tests should include:

- CRUD conformance (`tsuite.ConformsCRUD`)
- constructor/prepare/scan shape checks as needed
- validation tests for domain rules

When using CRUD conformance:

- Use `suite.New<Model>` for create rows.
- Use `suite.Update<Model>` for update mutation.
- Prefer model `Equal`/`Compare` methods for canonical equality checks.
- Add `FieldMap` when DB field names and struct names differ.

## Store Test Pattern

Prefer "round trip" style tests for public store methods:

1. Create via `Store`.
2. List/retrieve and assert expected state.
3. Update and assert persisted changes.
4. Delete and assert not-found behavior.

Also add focused tests for:

- domain invariants (validation and FK constraints)
- transaction behavior (read-only vs mutating paths)
- custom store actions (CAS, lock, atomic state transitions)

## Shared Suite Helpers

`pkg/storev2/suite` is the shared fixture layer.

Use it for:

- stable IDs (`base_refs_ids.go`, `testdata/fixture_ids.go`)
- model builders/mutators (`suite.NewX`, `suite.UpdateX`)
- base FK fixture setup (`suite.ApplyBaseRefs`)

Use fixture SQL files for scenario-specific setup in store tests (for example, blocked transitions, FK edge cases, or conflict scenarios).

For store-suite tests, helper methods typically call `ApplyFixture(...)` through suite wrappers such as `applyTestFixture(...)`.

## Cross-Provider Expectations

Run relevant tests against both SQLite and Postgres when behavior is intended to be portable.

Practical note: Postgres-backed suite runs may skip/fail locally unless database env vars are configured.

If behavior is intentionally provider-specific:

- assert that explicit behavior in provider-specific tests
- keep error semantics explicit (`ErrUnimplemented`, `ErrNotFound`, etc.)
- document the difference in code comments and docs where helpful

## Practical Test Checklist for Store Changes

- Added/updated model validation tests for new invariants.
- Added/updated store round-trip test for public API behavior.
- Added focused tests for any custom SQL or transactional behavior.
- Added provider-specific coverage for overrides (if any).
- Used suite helpers and deterministic fixtures instead of ad hoc literals.
- Confirmed failures are asserted by error type, not just error message.
