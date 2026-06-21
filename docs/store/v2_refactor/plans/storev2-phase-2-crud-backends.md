# Storev2 Phase 2: CRUD Store Backends

## Objective

Expose the Phase 1 persisted models through `storev2` `Txn`, `Store`, backend interfaces, and mock support. This phase should be mostly mechanical and should stop for review before any v1 method-porting behavior work.

## Prerequisite

Do not start Phase 2 until Phase 1 has been completed and reviewed.

Phase 1 must have:

- First-class models for every migration table, including association tables.
- ModelSuite coverage for each persisted model, using standard CRUD conformance where it fits and custom real-DB tests where composite keys make standard CRUD unsuitable.
- The schema-first decision applied:
  - `Score` and `Review` are persisted.
  - `Feedback` is not persisted because there is no storev2 `feedback` table.
  - `TaskVersion` matches the `task_versions` migration.
  - `Usage` has persisted row behavior for the `usage` table if still named `Usage`.
- No Phase 2 scope options remain open. Add CRUD wrappers for every practical Phase 1 persisted model; use explicit composite-key/coffer methods where ordinary ID CRUD does not fit.

## Code Organization Rules

- Keep wrapper files cohesive and reasonably sized. Do not create one giant `crud.go`, and do not create tiny files that only contain a trivial association wrapper when a domain file is clearer.
- One file per domain is preferred for small related CRUD wrappers; one file per substantial model is fine when the method set or special cases are large.
- Use section headers when a file contains multiple models or distinct method groups:

  ```go
  //=============================================================================
  // Task Versions
  //=============================================================================
  ```

- Keep method ordering consistent inside each file:
  - package comment/imports
  - `tidal.CRUD` variables and SQL/custom query constants if any
  - `Txn` methods
  - `Store` methods
  - unexported helpers, if needed
- Do not add backend-specific files unless generic `tidal.CRUD` or `filter.ListFilter` cannot express the operation correctly.
- Avoid underscore production filenames. Use names like `mcpprompts.go`, `mcpresources.go`, or a grouped `mcp.go` rather than `mcp_prompts.go`, unless an existing local file pattern strongly argues otherwise.
- All new tests must use the external test package for the package under test, for example `package store_test` for [`pkg/storev2`](../../pkg/storev2) and `package mock_test` for [`pkg/storev2/mock`](../../pkg/storev2/mock). If a test appears to need unexported access, prefer testing through exported `Store`, `Txn`, or mock behavior; stop for review before adding internal-package tests.

## Existing Pattern To Copy

Current storev2 CRUD wrapper files:

- [`pkg/storev2/agents.go`](../../pkg/storev2/agents.go)
- [`pkg/storev2/licenses.go`](../../pkg/storev2/licenses.go)
- [`pkg/storev2/models.go`](../../pkg/storev2/models.go)
- [`pkg/storev2/providers.go`](../../pkg/storev2/providers.go)

The pattern is:

```go
var aiModels *tidal.CRUD[*models.Model] = tidal.New[*models.Model]("models")

func (tx *Txn) CreateModel(model *models.Model) (sql.Result, error) {
 if b, ok := tx.Tx.(ModelStore); ok {
  return b.CreateModel(model)
 }
 return aiModels.Create(tx.Tx, model)
}

func (s *Store) CreateModel(ctx context.Context, model *models.Model) error {
 return s.WithTx(ctx, nil, func(tx *Txn) error {
  _, err := tx.CreateModel(model)
  return err
 })
}
```

The rule:

- `Txn` methods first check whether `tx.Tx` implements the matching backend interface.
- If the backend does not implement the interface, fall back to `tidal.CRUD`.
- `Store` methods wrap `Txn` methods with `WithTx` for writes and `WithReadOnly` for reads.
- List methods must close cursors before returning slices from `Store`.

## Interface Tasks

Update [`pkg/storev2/iface.go`](../../pkg/storev2/iface.go).

For each persisted Phase 1 model that is practical CRUD, add a `WhateverStore` interface and embed it into `CompleteStore`.

Standard simple-key shape:

```go
type FooStore interface {
 ListFoos(filter.ListFilter) (tidal.Cursor[*models.Foo], error)
 CreateFoo(*models.Foo) (sql.Result, error)
 RetrieveFoo(ulid.ULID) (*models.Foo, error)
 UpdateFoo(*models.Foo) error
 DeleteFoo(ulid.ULID) (sql.Result, error)
}
```

Use this for simple `id` primary-key tables:

- `AgentStore` already exists.
- `LicenseStore` already exists.
- `ModelStore` already exists.
- `ProviderStore` already exists.
- Add or complete: `BAOStore`, `UsageStore`, `EnvironmentStore`, `TaskStore`, `TaskVersionStore`, `GenerationStore`, `ExperimentStore`, `SchemaStore`, `MetricStore`, `TestCaseStore`, `TestCaseVersionStore`, `MediaStore`, `UserStore`, `ReviewStore`, `IntegrationStore`, `MCPPromptStore`, `MCPResourceStore`, `MCPToolStore`, `CategoryStore`, `CommentStore`, `NotificationStore`, `CofferSecretStore`, `GrantStore`.

Special-key/interface cases:

- `CofferKeyStore`: primary key is `key_id`, not `id`; use `RetrieveCofferKey(keyID []byte)` or the exact Phase 1 model type if key IDs become `ulid.ULID`.
- `CofferSecretStore`: records are logically addressed by `namespace + id`; preserve namespace-aware methods if Phase 1 confirms this is the right key.
- `ScoreStore`: composite key is `reviewer_id + generation_id + metric_id`; define explicit retrieve/delete args instead of pretending there is an `id`.
- Association stores: each composite-key association model should have explicit retrieve/delete args that match the primary key columns.
- `GrantStore`: basic persisted CRUD can exist, but `RedeemGrant` is domain behavior and belongs in Phase 3 unless implemented as part of required persisted grant semantics.

Do not add a persisted `FeedbackStore` in Phase 2. There is no `feedback` table in storev2.

## Root Store File Tasks

For each model/interface, add a cohesive file under [`pkg/storev2`](../../pkg/storev2) that follows the existing file structure and the organization rules above.

Default file grouping:

- `bao.go`
- `usage.go`
- `tasks.go`
- `environments.go`
- `experiments.go`
- `schemas.go`
- `generations.go`
- `metrics.go`
- `testcases.go`
- `media.go`
- `users.go`
- `reviews.go`
- `scores.go`
- `integrations.go`
- `mcp.go` if the MCP wrappers are small; split into `mcpprompts.go`, `mcpresources.go`, and `mcptools.go` if the grouped file becomes hard to scan.
- `categories.go`
- `comments.go`
- `notifications.go`
- `coffer.go` if key and secret wrappers remain compact; split into `cofferkeys.go` and `coffersecrets.go` if the namespace/key behavior makes the file large.
- `grants.go`
- Association wrappers grouped by owning domain unless they require enough custom code to justify their own file.

For each standard CRUD file:

1. Define `tidal.CRUD` with the table name:

   ```go
   var tasks *tidal.CRUD[*models.Task] = tidal.New[*models.Task]("tasks")
   ```

2. Add `Txn` methods:
   - `ListX`
   - `CreateX`
   - `RetrieveX`
   - `UpdateX`
   - `DeleteX`

3. Add `Store` methods:
   - `ListX(ctx, filter)` returns `[]*models.X`.
   - `CreateX(ctx, x)` returns `error`.
   - `RetrieveX(ctx, id)` returns `(*models.X, error)`.
   - `UpdateX(ctx, x)` returns `error`.
   - `DeleteX(ctx, id)` returns `error`.

4. Keep signatures consistent with existing storev2 unless the key shape requires explicit composite args.

## Special Cases

Handle these carefully; do not blindly copy/paste:

- `Agent` and `Task` have summary/aggregate scan behavior. If generic `tidal.CRUD` cannot satisfy retrieve/list scans, either adjust Phase 1 models to separate raw table scans from aggregate view scans, or implement backend-specific overrides in Postgres/SQLite.
- `TaskVersion` must use `usage_id`, not embedded usage summary fields.
- `Score` and association tables use composite keys; generic CRUD may only be useful for list/create. Retrieval/deletion should use explicit named args or custom SQL.
- `CofferKey` uses `key_id` and may not fit simple `Retrieve(id)` shape.
- `CofferSecret` needs namespace-aware access if preserving coffer semantics.
- `Grant` CRUD is separate from `RedeemGrant`; redemption needs locking/expiration/use-count semantics and should be Phase 3 unless Phase 2 tests prove a simple persisted method is all that is required.
- `Comment` and `Notification` generic lists are acceptable in Phase 2, but scoped list helpers by object/recipient are Phase 3 behavior.

## Mock Tasks

Update [`pkg/storev2/mock/store.go`](../../pkg/storev2/mock/store.go).

For every new interface:

- Add `OnListX`, `OnCreateX`, `OnRetrieveX`, `OnUpdateX`, `OnDeleteX` callback fields, adjusted for composite-key signatures.
- Add method-name constants if the existing mock call counter pattern uses constants for assertions.
- Add methods on `*mock.Store` with the same signatures as the interface.
- Call `assertWritable()` before every create/update/delete callback.
- Increment call counters only when the callback is actually invoked, matching current behavior.

Existing mock tests to preserve/extend:

- [`pkg/storev2/mock/store_test.go`](../../pkg/storev2/mock/store_test.go) `TestMockHasInterfaces` must prove `mock.Store` implements `store.CompleteStore`.
- `TestStoreReadOnlyWrites` uses reflection over create/update/delete methods. It should automatically cover new write methods if callback fields follow the `On` + method name convention.
- Add explicit tests for any composite-key or coffer method whose argument generation does not work with the existing reflection helper.

## Backend Override Tasks

Default path:

- Do not add backend-specific code if generic `tidal.CRUD` handles the method correctly.

Override path:

- Use [`pkg/storev2/postgres/tx.go`](../../pkg/storev2/postgres/tx.go) and [`pkg/storev2/sqlite/tx.go`](../../pkg/storev2/sqlite/tx.go) as extension points.
- Add `pkg/storev2/postgres/<domain>.go` or `pkg/storev2/sqlite/<domain>.go` only when necessary.
- Methods should be on the backend `tx` wrapper and satisfy the matching `WhateverStore` interface.

Likely override candidates:

- `AgentStore` and `TaskStore` if aggregate scan fields remain part of retrieve/list behavior.
- `ScoreStore` and association stores for composite-key retrieve/delete.
- `CofferKeyStore` and `CofferSecretStore` for non-standard keys and namespace-aware methods.
- Any list method that must be scoped and cannot be represented cleanly with `filter.ListFilter`.

## Test Strategy

Use three layers, but keep Phase 2 focused:

1. ModelSuite is already Phase 1 coverage. Do not duplicate every CRUD round trip here.
2. Mock contract tests:
   - `mock.Store` implements `CompleteStore`.
   - Readonly mock blocks every create/update/delete method.
   - New callbacks dispatch and call-count correctly.
3. Store wrapper smoke tests:
   - Use `store.OpenMock("mock:///")`.
   - For representative simple CRUD models, prove `Store.CreateX/ListX/RetrieveX/UpdateX/DeleteX` routes through `WithTx` or `WithReadOnly` and invokes expected backend callbacks.
   - Add targeted tests for composite-key methods and coffer methods.

Only add real SQLite/Postgres backend tests in Phase 2 for cases where generic CRUD is not enough and modelSuite does not cover the store wrapper behavior.

All new Phase 2 tests must be in external test packages:

- [`pkg/storev2`](../../pkg/storev2): `package store_test`.
- [`pkg/storev2/mock`](../../pkg/storev2/mock): `package mock_test`.
- [`pkg/storev2/postgres`](../../pkg/storev2/postgres), only if backend overrides are added: `package postgres_test`.
- [`pkg/storev2/sqlite`](../../pkg/storev2/sqlite), only if backend overrides are added: `package sqlite_test`.

## Verification

Run focused tests:

```shell
POSTGRES_DATABASE_URL="postgres://rotational:theeaglefliesatdawn@localhost:5432/postgres?sslmode=disable" go test ./pkg/storev2/models ./pkg/storev2/mock ./pkg/storev2
```

If package structure requires it, run:

```shell
POSTGRES_DATABASE_URL="postgres://rotational:theeaglefliesatdawn@localhost:5432/postgres?sslmode=disable" go test ./pkg/storev2/...
```

Do not run all Endeavor tests.

## Stop Point

Stop after Phase 2. Summarize:

- Which models now have `Txn`/`Store` wrappers.
- Which interfaces were added to `CompleteStore`.
- Which mock methods were added and how readonly coverage was verified.
- Which methods needed backend-specific overrides and why.
- Exact test command results.

Do not start Phase 3 until the user reviews and approves.
