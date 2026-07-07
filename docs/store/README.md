# Store v2 Developer Docs

Developer-focused documentation for `pkg/storev2`.

## Start Here

- New to store internals: read this file, then [`adding_backend_v2.md`](./adding_backend_v2.md).
- Adding a model/entity: read [`adding_model_v2.md`](./adding_model_v2.md).
- Writing or updating tests: read [`testing_v2.md`](./testing_v2.md).

## Documents

- [`adding_backend_v2.md`](./adding_backend_v2.md): Interface fallback pattern and provider-specific implementation guidance, including when to override generic `tidal.CRUD`, how to handle composite-key models, and how to keep behavior consistent.
- [`adding_model_v2.md`](./adding_model_v2.md): End-to-end checklist for adding a new model to `storev2`, including model type, store methods, interfaces, suite fixtures, and tests.
- [`testing_v2.md`](./testing_v2.md): Test strategy across model/store layers, cross-provider coverage, and how to use shared `suite` helpers and fixture IDs.

## Quick Glossary

- `Store`: public entrypoint with managed transaction lifecycle.
- `Txn`: transactional API used by `Store` and multi-step callers.
- `tidal.CRUD`: generic create/list/retrieve/update/delete implementation.
- "fallback pattern": `Txn` tries backend interface method first, then generic CRUD.
- `withRowLock`: helper that delegates to backend `WithRowLock` or uses a single combined fallback lock key from `scope` and `keyElements`.
- `Composite`: helper wrapper for junction/composite-key tables (`pkg/storev2/composite.go`), used by association models in `pkg/storev2/associations.go`.
- provider/backend: implementation package for `mock`, `sqlite`, or `postgres`.
