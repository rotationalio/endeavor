# Adding a Model to Store v2

This guide describes the standard workflow for adding a new model/entity to `pkg/storev2`.

The goal is to keep behavior consistent across:

- model implementation (`pkg/storev2/models`)
- transaction/store methods (`pkg/storev2`)
- backend contracts (`pkg/storev2/iface.go`)
- tests and fixtures (`pkg/storev2/suite`, model/store tests)

This guide focuses on model shape, fixtures, and tests. For backend wiring details (fallback pattern, mock wiring, provider `tx` methods), use [`adding_backend_v2.md`](./adding_backend_v2.md) as the source of truth.

Related docs: [`adding_backend_v2.md`](./adding_backend_v2.md), [`testing_v2.md`](./testing_v2.md).

## 0) Decide Model Key Shape

Pick the model key shape before writing store methods:

- **single-key model:** use the normal `tidal.New[*models.Model]("table")` pattern in `pkg/storev2/<model>.go`
- **composite-key model (junction/association):** use `NewComposite[*models.Model](...)`, usually in `pkg/storev2/associations.go`

Most new core resources are single-key models; many relationship tables are composite-key models.

## 1) Add the Model Type

Create `pkg/storev2/models/<model>.go` with:

- struct fields mapped to DB columns
- `Scan(op, scanner)` implementation
- `Fields(op)` with correct operation field order
- `Params(op)` with named args matching SQL/CRUD expectations
- `Validate(op)` invariants when needed
- compile-time assertions (`tidal.Model`, `tidal.Validator` as needed)

Tip: follow existing model shapes such as `models.BAO` for field, param, and validation patterns.

## 2) Wire It Into the Store API

At a high level:

- add/update `<Model>Store` (and optional `<Model>StoreBackend`) in `iface.go`
- add `Txn` methods in `pkg/storev2/<model>.go` (or `pkg/storev2/associations.go` for shared junction tables)
- add `Store` methods in the same file
- wire mock callbacks/constants in `pkg/storev2/mock`

Follow [`adding_backend_v2.md`](./adding_backend_v2.md) for the exact backend wiring patterns and rules.

## 3) Optional: Provider-Specific Behavior

For model operations that need provider-specific semantics (CAS, row locks, atomic transitions, provider SQL), implement them using the backend patterns in [`adding_backend_v2.md`](./adding_backend_v2.md).

## 4) Add or Update Shared Test Fixtures

Update `pkg/storev2/suite` when the model needs reusable builders or IDs:

- add `suite.New<Model>()`
- add `suite.Update<Model>()` if update coverage exists
- add a fixture file in `suite/testdata/<provider>/test_name.sql` for fixtures, to avoid tons of setup work in tests
- add to `suite/testdata/*/base_refs.sql` for reference/association entries that are needed for many tests, usually only for FK needs; do not modify these base ref fixtures in tests!
- add fixture IDs in `suite/base_refs_ids.go` or `suite/testdata/fixture_ids.go` if applicable

Equality guidance:

- prefer model-level `Equal`/`Compare` methods in `pkg/storev2/models/<model>.go`
- add shared compare helpers in `pkg/storev2/models/compare.go` or `pkg/storev2/suite/compare.go` only when external/nullable types make comparison noisy

Use deterministic fixture values to keep tests stable.

## 5) Add Tests

### Model tests (`pkg/storev2/models`)

- CRUD conformance via `tsuite.ConformsCRUD` where applicable
- validation tests for domain invariants (`Validate(tidal.Create)` etc.)
- edge cases around null/zero/constraint behavior

### Store tests (`pkg/storev2`)

- round-trip CRUD through `Store` APIs
- domain-specific behavior and invariants (look at schemas for constraints for example)
- provider-specific behavior when overrides exist
- for composite-key models, assert retrieve/delete behavior with full key tuples

See [`testing_v2.md`](./testing_v2.md) for test matrix guidance.

## 6) Sanity Checklist Before PR

- New interface added to `CompleteStore` in `iface.go` if required.
- Method names and signatures are consistent across `Store`, `Txn`, and interface.
- Fallback path is present and tested when provider override is optional.
- Error semantics are intentional and covered by tests.
- Docs in `docs/store` updated when introducing new patterns.
