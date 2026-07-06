# Testing API v2

This guide covers how to test current `/v2` route behavior at the DTO and HTTP layers for both JSON and/or HTMX contracts.

Related docs: [`adding_routes.md`](./adding_routes.md), [`docs/store/testing_v2.md`](../store/testing_v2.md).

## Test Pyramid for v2

| Layer | Package | What it proves |
|---|---|---|
| DTO tests | `pkg/api/v2` | validation rules, conversion logic, list query behavior |
| HTTP integration tests | `pkg/server` with `v2APISuite` | route wiring, auth, status codes, JSON and/or HTMX contract |

Keep low-level persistence edge cases in `pkg/storev2` unit tests.

## Running v2 HTTP Tests

```bash
go test ./pkg/server/... -run TestV2
```

This catches the `TestV2APISuite` integration suite that exercises v2 routes end-to-end.

## `v2APISuite` Basics

`v2APISuite` in `pkg/server/suite_test.go` sets up:

- Quarterdeck auth test server
- sqlite `storev2` backend for normal integration paths; this way mock callbacks don't need to be created for every test and it will help to stress the store implementation with realistic usage
- mock `storev2` backend for forced error paths
- request helpers for authenticated and unauthenticated calls

It resets to sqlite per test. Use `useMock(...)` only for targeted scenarios.

## Request and Assertion Helpers

| Helper | Typical use |
|---|---|
| `Request(method, path, body)` | authenticated happy path |
| `RequestUnauth(method, path, body)` | auth rejection (`401`) |
| `RequestRaw(method, path, contentType, body, auth)` | malformed JSON/content-type cases |
| `DecodeJSON(rec, &out)` | decode successful response payload |
| `AssertAPIError(rec, code, message)` | assert standard error envelope |
| `AssertValidationDetail(rec, n)` | assert multi-field validation output |

## Per-Resource Test Pattern

Current migration state:

- endpoint integration tests are intentionally represented by TODO placeholders in each `v2_<resource>_test.go`
- each file keeps `TestV2<Resource>Endpoints` and `TestV2<Resource>Errors` with `Skip(...)` and a short `// TODO: redo testing` comment
- removed payload helper roundtrip patterns are documented in TODO comments in those files

When endpoint coverage is rebuilt, keep helper scope local to each resource file to reduce cross-file coupling.

## Foreign Key Setup

When the resource depends on another record:

- create parent records first (via API or store seed helpers)
- seed required external references (for example coffer secrets) in setup

Do not bypass real constraints if the handler depends on them.

## When to Use Mock Store

Use `useMock` for branches that sqlite cannot reliably trigger (example: delete restriction or injected backend failures).

After mock-specific tests, switch back with `useSQLite()` when needed; normally `useMock` will perform that switch for you.

## Resource Test Checklist

For each resource, cover at least:

- CRUD happy path
- invalid path ULID -> `400`
- path `:id` as the only update identifier (payload `id` absent or rejected as read-only)
- malformed JSON -> `400`
- validation failures -> `422`
- conflict/uniqueness failures -> `409`
- not found retrieve/update/delete -> `404`
- unauthorized access to protected routes -> `401`

Also verify list metadata (`page_size`, `offset`) for list endpoints.

## DTO Test Checklist (`pkg/api/v2`)

DTO tests should run without HTTP server startup and cover:

- create vs update validation differences
- read-only field rejection
- required-field failures
- DTO <-> store model round-trips
- `Normalize()` behavior (and idempotence) before both `Validate()` and `Model()`

Use `pkg/storev2/suite` fixtures and equality helpers where helpful.

Validation typing convention:

- assert validation chains using `errors.ValidationErrors` from `go.rtnl.ai/endeavor/pkg/errors` (instead of API-local aliases)
