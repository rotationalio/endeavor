# Storev2 Phase 4: Focused Verification

## Objective

Make `pkg/storev2` clean after Phases 1-3 and hand it back without running unrelated Endeavor tests.

## Prerequisite

Do not start Phase 4 until Phase 3 has been completed and reviewed.

## Scope

- Verify `pkg/storev2` only.
- Do not run all Endeavor tests; the user will run the full suite.
- Do not add new features in this phase.
- Fix only formatting, lints, and test failures introduced by the storev2 work.

## Verification Steps

1. Format changed Go files:

   ```shell
   gofmt -w <changed-go-files>
   ```

   Use `goimports` too if it is available and already normal for this repo.

2. Run focused storev2 tests:

   ```shell
   POSTGRES_DATABASE_URL="postgres://rotational:theeaglefliesatdawn@localhost:5432/postgres?sslmode=disable" go test ./pkg/storev2/...
   ```

3. If failures are isolated, rerun narrower packages after fixes:

   ```shell
   POSTGRES_DATABASE_URL="postgres://rotational:theeaglefliesatdawn@localhost:5432/postgres?sslmode=disable" go test ./pkg/storev2/models ./pkg/storev2/mock ./pkg/storev2
   ```

4. Read linter diagnostics for touched files and fix introduced issues.

5. If Postgres is unavailable, report that clearly. Do not start Docker or compose.

## Final Summary

Report:

- Storev2 model coverage status.
- Storev2 CRUD/backend coverage status.
- Persisted v1-inspired methods added.
- Methods intentionally deferred and why.
- Exact commands run and whether they passed.
- Remaining risks for the later app-wide storev2 wiring project.
