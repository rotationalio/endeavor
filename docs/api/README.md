# API v2 Docs

Use this folder when you are changing `/v2` API routes.

For the routes documented here:

- DTOs, request validation, and DTO <-> store model conversion live in `pkg/api/v2`
- server handlers live in `pkg/server` and return `*errors.HTTPError`
- route wiring is done in `pkg/server/v2_routes.go` through the `Handler(...)` wrapper

## Which Doc Should I Read?

- I need to understand handler conventions: [`handlers_and_helpers.md`](./handlers_and_helpers.md)
- I need to add a new resource/route: [`adding_routes.md`](./adding_routes.md)
- I need to write or debug tests: [`testing.md`](./testing.md)
- I need request/response contract details: [`openapi.yaml`](./openapi.yaml)

If you need new persistence behavior first, start in [`docs/store`](../store/README.md) and add the `storev2` model/methods before wiring routes.

## API v2 Quick Facts

- **List params:** `page_size` (default 25, max 200), `offset` (default 0), `order_by` (default `-created`).
- **Validation failures:** return `422`.
- **Malformed JSON or invalid path ULID:** return `400`.
- **Error envelope:** `{ "success": false, "error": "...", "error_detail": [...] }`.
- **Validation detail behavior:** single validation errors return only `error`; multi-field validation returns `error` plus `error_detail`.

## Current Conventions

- **DTO normalization:** DTOs expose `Normalize()` and call it at the top of both `Validate(create)` and `Model()`.
- **DTO conversion helpers:** keep nullable/value/pointer conversion helpers in `pkg/api/v2/helpers.go`, grouped by direction.
- **Validation package:** use `pkg/errors` validation types and constructors (`errors.ValidationError`, `errors.MissingField`, `errors.ReadOnlyField`, etc.).
- **Tidal sentinels:** use `pkg/errors/tidal.go` re-exports (`errors.TidalErrNotFound`, `errors.TidalErrAlreadyExists`, etc.) instead of importing `go.rtnl.ai/tidal/errors` in API/store wiring.
- **Handler contract:** handler methods use `func(context.Context, *gin.Context) *errors.HTTPError` and are registered via `Handler("api.v2....", s.Method)`.
- **Response mode:** most `/v2` routes are JSON APIs; selected routes (agent list/retrieve/edit and provider retrieve) also negotiate HTML responses.

## Code Map

| Concern | Location |
|---|---|
| DTOs + validation + conversion | `pkg/api/v2/` |
| Paging primitives | `pkg/api/v2/paging/` |
| Route registration | `pkg/server/v2_routes.go` |
| Handler wrapper + tracing/error negotiation | `pkg/server/handler.go` |
| Shared APIv2 parse/reply helpers | `pkg/server/v2_helpers.go` |
| Shared error facade and validation types | `pkg/errors/` |
| Resource handlers | `pkg/server/v2_<resource>.go`, `pkg/server/v2_agents.go` |
| HTTP integration tests | `pkg/server/v2_*_test.go`, `pkg/server/suite_test.go` |
| Persistence | `pkg/storev2/` |

## Typical Change Flow

1. Add or update store behavior (`pkg/storev2`) if needed.
2. Add/update DTOs in `pkg/api/v2`.
3. Implement handlers in `pkg/server/v2_<resource>.go` (or the nearest existing v2 handler file).
4. Register routes in `pkg/server/v2_routes.go` using `Handler("api.v2....", s.<Method>)`.
5. Add tests in both `pkg/api/v2` and `pkg/server`.
6. Update [`openapi.yaml`](./openapi.yaml).
