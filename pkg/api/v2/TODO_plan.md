# API v2 Storev2 Model Map

This is a short reference for wiring `/v2` web APIs from `pkg/storev2`. These should be JSON API routes, not HTMX/template routes.

This will be deleted when api/v2 is fleshed out.

Implementation note: keep all `pkg/server` API v2 files in the `v2_*.go` pattern (for example, `v2_routes.go`, `v2_helpers.go`, `v2_providers.go`). This will help group these files.

## Working Process Note (Living Document)

This TODO plan is the long-lived document for the API v2 project. Treat implementation plans as throw-away execution artifacts.

- For each active group, keep only bare details here (for example, `Group 1`, `Group 2`, etc.).
- Create a separate implementation plan for the current group when work begins.
- When a group is complete, move that group section into `## Finished` as-is.
- Repeat for the next group until API v2 is complete.
- Keep this process consistent so future contributors ("clankers") can follow the same workflow.

## API Implementation Improvements for v2

- Centralize server error translation in shared v2 helpers so store/domain errors map consistently to HTTP status and `api.Error(...)` replies.
- Keep handlers JSON-only and transport-thin; put validation and model conversion in `pkg/api/v2` types/functions.
- Standardize path ID handling with `v2ParseID` and a consistent bad-ID policy (`400` instead of mixed status behavior).
- Prefer plain `(result, error)` helper flow over custom HTTP wrapper structs tied to v1 reply types.
- Keep one list/pagination contract for v2 routes (`page_size`, `offset`, `order_by`) with consistent default ordering behavior.
- Write real CRUD and error-path route tests early (instead of placeholder/skipped tests) to lock response and status semantics.

## Second Group

TODO: figure out which models will be in group 2

## Future

These groups and models are not in any sort of order, just grouped by rough concern.

### Agent And Task Work

- `Agent` (`AgentInfo`)
- `BAO`
- `Task` (`TaskInfo`, `TaskVersion`, `TaskEnvironment`, `TaskVersionIntegration`, `TaskTestCase`)

Handle these together because tasks hang off agents, can reference `BAO`, and use versioned/deployment rows.

### Test Case, Experiment, Generation, And Metric Work

- `TestCase` (`TestCaseVersion`, `TestCaseAttachment`)
- `Experiment` (`ExperimentTestCase`, `ExperimentPrompt`, `ExperimentResource`, `ExperimentTool`)
- `Generation`
- `Metric` (`Option`)
- `Schema`

Test cases, experiments, generations, and metrics should be designed together because experiments collect test case versions, prompts, resources, tools, schemas, metrics, and generation output. `Metric` slugs are task-local. Human review should decide route shape, clone behavior, version semantics, upload/download/preview behavior, and how much aggregate detail belongs in list responses.

### Review, Feedback, And Evaluations

- `Review` (`Score`)
- `Comment`

Storev2 no longer has the same v1 `Feedback` aggregate model; v2 should design the review/score/evaluation surface together. `Score` has a composite key (`reviewer_id`, `generation_id`, `metric_id`), and `Comment` is tied to reviewable experiment/generation context, so route shape needs a human pass.

### Independent Models

- `User`
- `Notification`
- `Environment`
- `Media` (`GenerationMedia`, `Grant`, `Redemption`)

User, notification, environment, and media APIs are mostly independent. `User` should be the cached user surface, not a replacement for Quarterdeck account management. Notification CRUD and read-state APIs should wait until after the cached user surface is settled. Preserve upload/blob handling and metadata updates for `Media`; use `Grant` and `Redemption` internally for temporary media download links, and never expose `signed_token`. `GenerationMedia` is an association detail for media listings, not its own endpoint family.

### Integration Relationships And Runtime Flows

- `Integration` (`Capabilities`, `PromptCapability`, `ResourceCapability`, `ToolCapability`, `IntegrationCategory`)
- `MCPPrompt` (`Argument`)
- `MCPResource` (`ResourceAnnotation`)
- `MCPTool` (`ToolAnnotation`)

Handle base integration CRUD, MCP child rows, OAuth, refresh, capability sync, category assignment, and status transitions together. `Argument`, `ResourceAnnotation`, and `ToolAnnotation` are embedded JSON helpers, not standalone routes.

### No APIs Necessary At This Time / Internal Use Models

- `Usage`
- `Category`
- `CofferKey`
- `CofferSecret`

`Usage` is an internal aggregate/reference model for now. `Category` does not need its own API yet; manage category assignment through integration APIs with `IntegrationCategory` as the internal association model. `CofferKey` and `CofferSecret` belong to the internal purser/coffer path and should not get public web APIs in this pass.

## Finished

This is where we'll moved finished plans; may not always match the as-built.

### Preparation

- Port or adapt shared API primitives from `pkg/api/v1`: errors, replies, request parsing helpers, pagination/filter helpers, validation patterns, and test helpers.
- Set up the `pkg/api/v2` folder structure, but do not create every model file up front.
- Add only the first-group placeholder files if helpful, with minimal stubs like: `package api` and `// TODO: implement Provider model`. Add `pkg/server` placeholders as `v2_*.go` as well.
- Add the `/v2` route group in the server routes, mirroring the v1 organization but keeping responses JSON-only.
- Stub route sections only as the group is implemented, so TODOs live next to the work being done instead of creating placeholder churn for future models.

### First Group

#### Provider

- `GET /v2/providers`
- `POST /v2/providers`
- `GET /v2/providers/:id`
- `PUT /v2/providers/:id`
- `DELETE /v2/providers/:id`

Keep provider credentials opaque. Storev2 requires `name`, `slug`, `endpoint`, and `catalog_url`; create/update should rely on model validation and slug preparation. `Model` is the child resource; `Usage` remains an internal aggregate reference.

#### Model

- `GET /v2/models`
- `POST /v2/models`
- `GET /v2/models/:id`
- `PUT /v2/models/:id`
- `DELETE /v2/models/:id`
- `GET /v2/providers/:id/models`

This is the storev2 replacement for v1 `LLM`. Preserve the user-facing "model" language in v2 and filter by `provider_id` when nested under a provider. `Provider`, `License`, and `Usage` are related IDs, not embedded management surfaces here.

#### License

- `GET /v2/licenses`
- `POST /v2/licenses`
- `GET /v2/licenses/:id`
- `PUT /v2/licenses/:id`
- `DELETE /v2/licenses/:id`

Straight CRUD; useful before richer model/provider registry work. `Model` rows may reference licenses, but license APIs should stay standalone.
