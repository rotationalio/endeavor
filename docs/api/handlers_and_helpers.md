# API v2 Handlers and Helpers

This doc is the playbook for writing and maintaining handlers in:

- `pkg/server/v2_helpers.go`
- `pkg/server/v2_<resource>.go`
- `pkg/server/v2_routes.go`

Related: [`README.md`](./README.md), [`adding_routes.md`](./adding_routes.md), [`testing.md`](./testing.md).

## Core Rules

- Keep these resource handlers aligned with documented response patterns for JSON and/or HTMX routes.
- Put validation and DTO conversion in `pkg/api/v2`.
- Use shared parsing/reply helpers; do not open-code response envelopes.
- Keep behavior consistent across resources (especially status codes).

## Standard Handler Flow

Use this sequence in almost every handler:

1. start trace span (`newSpan`)
2. parse request (`BindQuery`, `BindJSON`, `ParseULID`)
3. validate DTO (`Validate(create)`)
4. convert DTO -> store model (`Model()`) when writing
5. call `s.storev2`
6. map errors with helper responses
7. return JSON body (`c.JSON`) or status-only reply (`c.Status`) or an HTMX response

Create/update should return the model just written (`api.New*`) unless a second read is required for server-computed fields.

## Request Parsing Helpers (`v2_helpers.go`)

| Helper | Use | Error on failure |
|---|---|---|
| `BindQuery(c, in, msg)` | list filters + pagination | `400` |
| `BindJSON(c, in, msg)` | create/update payload | `400` |
| `ParseULID(c, param)` | path ULIDs | `400` |
| `CheckIDMatch(c, pathID, payloadID)` | enforce PUT path/body ID match | `400` |

For non-path ULIDs inside DTOs, use parsing helpers in `pkg/api/v2`.

## Response Helpers (`v2_helpers.go`)

| Helper | Purpose | Statuses |
|---|---|---|
| `ReplyValidationError(c, err)` | DTO validation failures | `422` |
| `ReplyStoreError(c, err, conflictMsg, internalMsg)` | store/domain failures | `404`, `409`, `500` |

`ReplyStoreError` mapping:

- `ErrNotFound` -> `404`
- `ErrAlreadyExists`, `ErrDeleteRestricted` -> `409`
- everything else -> `500` (also logged)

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

## Route Group Rules

In `v2_routes.go`:

- public group: health/status endpoints
- authenticated group: CRUD + nested resource routes

Do not mix this rule across resources.

## Common Mistakes to Avoid

- returning mixed status codes for invalid IDs (v2 should always use `400`)
- re-reading from store after update when not needed
- adding helper indirection for single-callsite logic
- moving validation logic into handlers
