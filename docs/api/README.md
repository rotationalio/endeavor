# API v2 Docs

Use this folder when you are changing `/v2` API routes.

For the routes documented here:

- responses can be JSON and/or HTMX (route contract decides)
- validation and DTO <-> model conversion live in `pkg/api/v2`
- route and handler conventions follow current code

## Which Doc Should I Read?

- I need to understand handler conventions: [`handlers_and_helpers.md`](./handlers_and_helpers.md)
- I need to add a new resource/route: [`adding_routes.md`](./adding_routes.md)
- I need to write or debug tests: [`testing.md`](./testing.md)
- I need request/response contract details: [`openapi.yaml`](./openapi.yaml)

If you need new persistence behavior first, start in [`docs/store`](../store/README.md) and add the `storev2` model/methods before wiring routes.

## API v2 Quick Facts

- **List params:** `page_size` (default 25, max 200), `offset` (default 0), `order_by` (default `-created`).
- **Validation failures:** return `422`.
- **Malformed JSON or invalid ULID:** return `400`.
- **Error envelope:** `{ "success": false, "error": "...", "error_detail": [...] }` (copied from v1).

## Current Conventions

- **Normalize first:** DTOs should expose `Normalize()` and call it at the top of both `Validate(create)` and `Model()`.
- **DTO conversion helpers:** keep DTO/store conversion helpers in `pkg/api/v2/helpers.go`, grouped by direction (`Null -> Value`, `Value -> Null`, `Null -> Pointer`, `Pointer -> Null`).
- **Validation errors:** shared field/validation error types now live in `pkg/errors/validation.go`; API v2 should call `errors.ValidationError(...)`, `errors.MissingField(...)`, etc.
- **Tidal sentinel errors:** use `pkg/errors/tidal.go` re-exports (`errors.TidalErrNotFound`, `errors.TidalErrAlreadyExists`, etc.) instead of importing `go.rtnl.ai/tidal/errors` directly.

## Code Map

| Concern | Location |
|---|---|
| DTOs + validation + conversion | `pkg/api/v2/` |
| Paging primitives | `pkg/api/v2/paging/` |
| Route registration | `pkg/server/v2_routes.go` |
| Shared request/response helpers | `pkg/server/v2_helpers.go` |
| Shared error facade and validation types | `pkg/errors/` |
| Resource handlers | `pkg/server/v2_<resource>.go` |
| HTTP integration tests | `pkg/server/v2_*_test.go`, `pkg/server/suite_test.go` |
| Persistence | `pkg/storev2/` |

## Typical Change Flow

1. Add or update store behavior (`pkg/storev2`) if needed.
2. Add/update DTOs in `pkg/api/v2`.
3. Implement handlers in `pkg/server/v2_<resource>.go`.
4. Register routes in `pkg/server/v2_routes.go`.
5. Add tests in both `pkg/api/v2` and `pkg/server`.
6. Update [`openapi.yaml`](./openapi.yaml).
