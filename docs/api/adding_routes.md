# Adding Routes to API v2

Use this checklist when exposing a new `storev2` resource on `/v2`.

Prerequisite: the resource already exists in `pkg/storev2` (see [`docs/store/adding_model_v2.md`](../store/adding_model_v2.md)).

Related docs: [`handlers_and_helpers.md`](./handlers_and_helpers.md), [`testing.md`](./testing.md), [`openapi.yaml`](./openapi.yaml).

## 0) Decide the Surface Area

Most resources should support:

- `GET /v2/<resources>` (list)
- `POST /v2/<resources>` (create)
- `GET /v2/<resources>/:id` (retrieve)
- `PUT /v2/<resources>/:id` (update)
- `DELETE /v2/<resources>/:id` (delete)

If the resource is child-scoped, also add parent-scoped routes such as:

- `GET /v2/providers/:id/models`
- `GET|POST /v2/providers/:id/credentials`
- `PUT|DELETE /v2/providers/:id/credentials/:secret_id`

## 1) Add DTOs in `pkg/api/v2`

Data Transfer Objects (DTOs) are structs that serialize/deserialize API requests and responses and are transformed to and from database models. DTOs expose user/application oriented interface logic while database models maintain business rules.

_A valid DTO must be able to map to a valid database Model_.

Create `pkg/api/v2/<resource>.go` with:

- `<Resource>` DTO (public API contract; JSON tags define JSON payloads, and HTMX responses should match the same route semantics)
- `<Resource>List` and `<Resource>ListQuery` (embed `paging.PageQuery`)
- `New<Resource>(store *models.<Resource>)`
- `New<Resource>List(...)`
- `Model() (*models.<Resource>, error)` for write paths
- `Validate(create bool) error` for create/update rules

DTO implementation conventions:

- add `Normalize()` for trimming/sanitizing user-controlled string fields
- call `Normalize()` at the start of both `Validate(create)` and `Model()`
- prefer helper-driven conversion patterns from `pkg/api/v2/helpers.go` for null/value/pointer transforms
- call validation constructors from `pkg/errors` directly (`errors.ValidationError`, `errors.MissingField`, etc.)

Validation belongs here, not in handlers:

- Create: reject user-supplied server fields (`id`, timestamps, `usage_id`)
- Update: reject payload `id`; path `:id` is the authoritative resource ID

Add DTO tests in `pkg/api/v2/<resource>_test.go` for validation and conversion round-trips.

## 2) Implement Handlers in `pkg/server/v2_<resource>.go`

Add methods on `*Server` using the shared handler signature:

```go
func (s *Server) ListResources(ctx context.Context, c *gin.Context) *errors.HTTPError
```

Typical CRUD method names:

| Route | Handler | Success |
|---|---|---|
| `GET /v2/<resources>` | `List<Resources>` | `200` |
| `POST /v2/<resources>` | `Create<Resource>` | `201` |
| `GET /v2/<resources>/:id` | `Retrieve<Resource>` | `200` |
| `PUT /v2/<resources>/:id` | `Update<Resource>` | `200` |
| `DELETE /v2/<resources>/:id` | `Delete<Resource>` | `204` |

Handler rules:

- Parse query/body with Gin directly (`c.BindQuery`, `c.BindJSON`).
- Parse route ULIDs via `s.ParseULID(c, "id")`.
- For PUT, do not accept payload `id`; assign path `id` to the store model after `Model()`.
- Validate and convert through DTOs in `pkg/api/v2` (`Validate(create)`, `Model()`).
- Call `s.storev2` directly; use a transaction when steps must be atomic.
- Map store/domain errors through `s.ReplyStoreError(err, "<resource>")`.
- On create/update, return the model you just wrote unless you truly need a reread.

For `400` and `422` failures:

- use `api.Error(http.StatusBadRequest, err, "...")` for parse/ID failures
- use `api.Error(http.StatusUnprocessableEntity, err, "...")` for DTO validation failures

### Nested/parent list routes

For child resources (example: model -> provider):

- add parent-scoped list route (`GET /v2/providers/:id/models`)
- verify parent exists first so missing parent returns `404`
- share list/retrieve helper logic only when more than one handler uses it

## 3) Register Routes in `pkg/server/v2_routes.go`

Use the correct route groups:

```go
v2o := s.router.Group("/v2")              // public
v2 := s.router.Group("/v2", authenticate) // authenticated
```

- Keep status/health style endpoints public.
- Put CRUD + nested resource routes on the authenticated group.
- Register handler methods with the wrapper so tracing + error negotiation are consistent:

```go
providers.GET("", Handler("api.v2.listProviders", s.ListProviders))
providers.POST("", Handler("api.v2.createProvider", s.CreateProvider))
```

- Keep handler names prefixed with `api.v2.`.

## 4) Add/Adjust Store Calls

`Server` already exposes `s.storev2`. Add new store methods only when required, then loop back through `docs/store` docs.

## 5) Add Tests

### DTO tests (`pkg/api/v2`)

- create vs update validation matrix
- read-only field rejection
- required field coverage
- `Model()` and `New*()` round-trips
- normalization behavior (`Normalize()` is idempotent and applied before validation/conversion)

### HTTP tests (`pkg/server`)

- add `v2_<resource>_test.go`
- cover CRUD happy path + malformed/validation/conflict/not-found cases
- use `v2APISuite` request helpers
- keep per-resource payload fixtures in the same test file
- keep shared auth/pagination behavior in `v2_common_test.go`

For FK-backed fields, seed dependencies (for example via API setup helpers or store seed helpers).

## 6) Update `openapi.yaml`

For every new route/field:

- add or update path entries
- add/update request + response schemas
- keep status codes aligned with actual handler behavior
- include at least one representative example payload

## 7) Pre-PR Checklist

- correct route group (public vs authenticated)
- route registered via `Handler("api.v2....", s.Method)`
- DTO validation covers required + read-only fields
- invalid ULIDs return `400`
- PUT uses path `:id` only; payload `id` is treated as read-only and rejected by DTO validation
- store conflicts/restrictions return `409`
- list endpoints honor `page_size`, `offset`, `order_by`
- tests pass: `go test ./pkg/api/v2/... ./pkg/server/... -run TestV2`
- docs updated (`docs/api` and `openapi.yaml`)

## Working Examples

Use the first implemented resources as templates:

- agents (includes JSON + HTMX behavior)
- providers
- models (including provider-scoped list)
- licenses
