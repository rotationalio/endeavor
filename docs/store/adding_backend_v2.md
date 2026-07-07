# Adding Model Backend Code to Store v2

This guide is for adding backend support for a model in `storev2`, including:

- the normal/default model path every backend uses
- optional provider-specific behavior for Postgres or SQLite

Use this as the primary checklist when introducing a new model store file or updating existing model backend behavior after refactors.

Related docs: [`adding_model_v2.md`](./adding_model_v2.md), [`testing_v2.md`](./testing_v2.md).

## Current Architecture

`store.Open()` selects a backend (`mock`, `sqlite`, `postgres`) and returns a generic `store.Store`.

Provider packages (`pkg/storev2/postgres`, `pkg/storev2/sqlite`) do not own the public model API. They primarily:

- open and configure connections
- intercept transaction creation in provider `Store`
- return provider `tx` wrappers where provider-specific methods can be implemented

The generic model API lives in `pkg/storev2/<model>.go` on `Store` and `Txn`.

Composite-key and junction-table APIs are commonly centralized in `pkg/storev2/associations.go` and use `pkg/storev2/composite.go`.

## Baseline Flow for Any Model Backend

For a normal model backend implementation (no provider-specific SQL required), follow this flow.

### 1) Define Interface Contract

Update `pkg/storev2/iface.go`:

1. Add `<Model>Store` CRUD interface.
2. Add it to `CompleteStore`.
3. Keep signatures aligned with model key shape (for example `ulid.ULID`, composite keys, or `sql.NamedArg` where slug/id lookup is supported).

### 2) Add Generic Txn Methods

In `pkg/storev2/<model>.go`, define CRUD using the fallback pattern:

```go
func (tx *Txn) CreateBAO(bao *models.BAO) (sql.Result, error) {
    if b, ok := tx.Tx.(BAOStore); ok {
        return b.CreateBAO(bao)
    }
    return baos.Create(tx.Tx, bao)
}
```

Use `tidal.New[...]` or `NewComposite[...]` depending on key shape. You can do custom code in here if necessary, such as assigning a unique slug or other required operations.

For composite-key models:

- initialize with `NewComposite[*models.<Model>]("table", "<key1>", "<key2>", ...)`
- call `Retrieve`/`Delete` with named args in the declared key order
- ensure model `Params(model.Update)` includes key fields so composite update query generation remains valid

### 3) Add Generic Store Methods

Also in `pkg/storev2/<model>.go`:

- list/retrieve methods use `WithReadOnly`
- create/update/delete methods use `WithTx`
- cursor-based list methods close rows before return

Association/junction store methods may live in `pkg/storev2/associations.go` instead of a dedicated `<model>.go` file; keep the same transactional split and naming consistency.

This is the canonical API that handlers/services call.

### 4) Wire Mock Backend

If you add model methods/interfaces, update the mock backend to keep tests and callback assertions working:

- callback fields on `mock.Store` in `pkg/storev2/mock/store.go`
- method name constants and method implementations in `pkg/storev2/mock/<model>.go`
- write methods call `assertWritable()` first

Do not skip this step; mock is part of the backend contract.

## Optional: Add Provider-Specific Behavior

Only add provider-specific methods when generic behavior is insufficient.

Typical reasons:

- lock/select-for-update semantics
- compare-and-swap or atomic state transitions
- provider-specific SQL needed for correctness/performance

### Preferred Pattern

For special actions, use a dedicated backend interface (for example `<Model>StoreBackend`) rather than forcing a provider to implement full CRUD.

Example pattern:

```go
func (tx *Txn) RedeemGrant(rawToken string) (*models.Redemption, error) {
    if b, ok := tx.Tx.(GrantStoreBackend); ok {
        return b.RedeemGrant(rawToken)
    }
    return nil, errors.ErrUnimplemented
}
```

Then implement provider methods on provider `tx` wrappers in:

- `pkg/storev2/postgres/*.go`
- `pkg/storev2/sqlite/*.go`

### Important Refactor Note

Provider-specific model logic should be implemented on provider `tx` types, not on the generic `store.Store` and not by bypassing `Store.WithTx`.

## Row Lock Wrapper Pattern (Current)

For write/CAS/RMW paths that need row-level coordination, prefer the row lock wrapper pattern instead of ad-hoc provider-only methods.

### Contract

`pkg/storev2/iface.go` defines an optional backend extension:

```go
type TxLockBackend interface {
    // Aquires a row write lock to run fn. Scope values identify the table or
    // operation namespace and keyElements identify the concrete row key values.
    // Backends should implement this using the same semantics as a Postgres
    // FOR UPDATE lock, so that any write path for the same scope and keyElements will
    // block.
    WithRowLock(scope []byte, fn func(conn.Tx) error, keyElements ...sql.NamedArg) error
}
```

- `scope` identifies the table/lock namespace (for example `"grants"` or `"coffer_secrets"`).
- `keyElements` are named row key values used both for backend SQL locking and fallback lock key derivation.
- `fn` executes the critical section while the lock is held.

### Generic Store Behavior

`pkg/storev2/store.go` provides `Txn.withRowLock(...)`:

1. If backend tx implements `TxLockBackend`, delegate to backend.
2. Otherwise, use process-local `locks.KeyLock` fallback with a single combined key derived from `scope` and `keyElements`.
3. Execute `fn` under lock and unlock via defer.

### Postgres Behavior

`pkg/storev2/postgres/rowlock.go` maps scope to `SELECT ... FOR UPDATE` lock queries and uses `keyElements ...sql.NamedArg` directly.

## Behavioral Consistency Rules

When implementing provider-specific behavior:

- keep domain semantics equivalent across providers unless intentionally different
- keep error types intentional and documented (`ErrNotFound`, `ErrCASFailed`, `ErrUnimplemented`, etc.)
- keep fallback behavior correct when a backend does not implement an optional method

If semantics differ by provider, add explicit tests and comments explaining why.

## Test Checklist

For model backend work, verify at these layers:

1. Model tests in `pkg/storev2/models` (CRUD conformance + validation).
2. Store tests in `pkg/storev2` (round-trip behavior through `Store` methods across SQLite and Postgres suites).
3. Provider package tests when custom provider SQL exists and logic is isolated to `pkg/storev2/postgres` or `pkg/storev2/sqlite`.
4. Mock callback coverage where behavior depends on backend interface dispatch.

See [`testing_v2.md`](./testing_v2.md) for deeper test strategy.

## Common Pitfalls

- Treating this as provider-only work and skipping generic `Store`/`Txn` methods.
- Adding large interfaces that require full backend implementations for one custom action.
- Forgetting mock backend updates after interface/method additions.
- Implementing provider logic outside provider `tx` wrappers.
- Returning inconsistent errors across fallback and provider paths.
