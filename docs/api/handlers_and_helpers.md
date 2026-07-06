# API v2 Handlers and Helpers

This doc is the playbook for writing and maintaining handlers in:

- `pkg/server/handler.go`
- `pkg/server/v2_helpers.go`
- `pkg/server/v2_<resource>.go`
- `pkg/server/v2_routes.go`

Related: [`README.md`](./README.md), [`adding_routes.md`](./adding_routes.md), [`testing.md`](./testing.md).

## Core Rules

- Every route handler should use `server.Handler(...)` for tracing and consistent error handling.
- Handler methods should return `*errors.HTTPError` (or `nil` on success).
- Put validation and DTO conversion in `pkg/api/v2`, not in server handlers.
- Use `api.Error(...)` and `s.ReplyStoreError(...)`; do not open-code error envelopes.
- Keep behavior consistent across resources (especially status codes).

## Standard Handler Flow

Use this sequence in almost every handler:

1. bind request input (`c.BindQuery`, `c.BindJSON`, `s.ParseULID`)
2. for PUT, treat path `:id` as authoritative; do not accept payload `id`
3. validate DTO (`Validate(create)`)
4. convert DTO -> store model (`Model()`) when writing
5. assign `model.ID = pathID` before update writes
6. call `s.storev2`
7. map parse/validation/store errors (`api.Error`, `s.ReplyStoreError`)
8. return JSON (`c.JSON`), status-only (`c.Status`), or negotiated HTML/JSON for HTMX-aware routes

Create/update should return the model just written (`api.New*`) unless a second read is required for server-computed fields.

Tracing note:

- route-level tracing is handled by the `Handler(name, handler)` wrapper in `pkg/server/handler.go`
- do not create ad-hoc tracing spans in each v2 handler unless you need extra nested spans for expensive work

## Request Parsing Helpers

Current APIv2 helper usage:

| Operation | How | Error on failure |
|---|---|---|
| list query parsing | `c.BindQuery(&query)` | `400` via `api.Error(...)` |
| JSON body parsing | `c.BindJSON(&in)` | `400` via `api.Error(...)` |
| path ULID parsing | `s.ParseULID(c, "id")` | `400` |
| PUT ID source | path `:id` only; set `model.ID = pathID` after bind/validate | `400` for malformed path ID |

For non-path ULIDs inside DTOs, parse/validate in `pkg/api/v2` DTO code.

## Response Helpers (`v2_helpers.go`)

`s.ReplyStoreError(err, modelName)` mapping:

- `ErrNotFound` -> `404`
- `ErrAlreadyExists`, `ErrDeleteRestricted` -> `409`
- everything else -> `500` (also logged)

`s.ReplyValidationError(...)` exists, but most current handlers directly return `api.Error(http.StatusUnprocessableEntity, err, "...")` for DTO validation failures.

Error source conventions:

- use `go.rtnl.ai/endeavor/pkg/errors` as the primary errors package; try to alias or add error-related code here rather than spreading into several `errors` packages that need to be imported like `terrors` or `pkgerrors` alongside each other
- use `errors.TidalErr*` re-exports in shared handler/store checks instead of importing `go.rtnl.ai/tidal/errors` directly

## Pagination Contract

List handlers should use `<Resource>ListQuery` with embedded `paging.PageQuery`.

- `page_size`: default `25`, max `200`
- `offset`: default `0`
- `order_by`: optional, defaults to `-created`

List responses include:

- `page` metadata (effective `page_size` and `offset`)
- resource array (`providers`, `models`, `licenses`, etc.)

By convention handlers call `query.Filter(DefaultListOrder)` where `DefaultListOrder` is defined in `pkg/server/v2_helpers.go`.

## Shared Private Helpers (When to Extract)

Only extract private read/list helpers when there are at least two call sites.

Good examples:

- shared list fetch used by global and parent-scoped list routes
- shared parent retrieval used by retrieve + child-list handlers

If logic is single-use, keep it in the handler for readability.

## Validation Ownership

Keep these checks in DTO `Validate(create bool)`:

- required fields
- read-only/server-managed fields (`id`, timestamps, `usage_id`)
- create vs update differences

Handlers should orchestrate request flow, not re-implement business validation.

DTO normalization and conversion conventions:

- DTOs should provide `Normalize()` and call it from both `Validate()` and `Model()`
- use helper groups in `pkg/api/v2/helpers.go` for null/value/pointer conversion instead of open-coded `Valid` branching per field

## HTMX and Negotiated Responses

Most v2 routes currently return JSON-only responses.

Current negotiated JSON/HTML routes:

- agent list/retrieve/edit use `c.Negotiate` and can return JSON or HTML partials
- provider retrieve uses `c.Negotiate` and can return JSON or HTML partials
- create/update/delete may emit HTMX trigger events instead of JSON bodies when `HX-Request` is present

When adding HTMX behavior to a new route, keep the JSON success/error contract unchanged.

## Route Group Rules

In `v2_routes.go`:

- public group: health/status endpoints
- authenticated group: CRUD + nested resource routes

Do not mix this rule across resources.

Always register through `Handler("api.v2.<action>", s.<Method>)` so the wrapper can enforce telemetry and error response behavior.

## Common Mistakes to Avoid

- returning mixed status codes for invalid IDs (v2 should always use `400`)
- re-reading from store after update when not needed
- adding helper indirection for single-callsite logic
- moving validation logic into handlers
- registering v2 methods directly on Gin without the `Handler(...)` wrapper
