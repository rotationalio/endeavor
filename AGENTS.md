# Project Overview & Stack

Endeavor is an AI experimentation studio: teams break a workflow into tasks, compare
models and prompts against test cases in experiments, and publish evaluated tasks as
governed API endpoints (releases).

- Language: Go (see `go.mod` and `.github/workflows/tests.yaml` for the toolchain)
- Web: gin HTTP server rendering Go templates with HTMX and the AppStack Bootstrap theme
- Storage: SQLite and PostgreSQL backends; S3 or local disk for blobs
- Auth: Quarterdeck (Rotational's authentication service) for users and API keys
- Binaries are built from `cmd/` (`endeavor` is the server and CLI; `build-assets`
  bundles frontend assets); shared code lives in `pkg/`

## Repository Layout

- `pkg/api/v2`: request and reply types for the JSON API, plus their `Validate()`
  methods and the `api.Error` helpers.
- `pkg/server`: gin handlers and routes. Subpackages: `operations` (business logic
  shared by HTTP handlers and MCP tools), `mcp` (MCP server tools), `endpoints`
  (release endpoints), and `media`.
- `pkg/store`: database access. `postgres` and `sqlite` hold the backends and their
  migrations, `models` holds the database models, `mock` is an in-memory backend for
  tests, and `suite` is the shared store test suite.
- `pkg/web`: templates, static assets, HTMX helpers (`htmx`), and the template
  context (`scene`).
- `pkg/errors`: shared error values and the `HTTPError` type.
- `pkg/enum`: enumerations generated with enumify.
- `pkg/config` (and `pkg/config/conftest` for tests): configuration from environment
  variables; run `endeavor config --list` for the full reference.
- Domain packages include `coffer` (secret encryption at rest), `gyro` (runs tasks
  through the shared `go.rtnl.ai/horizon` model handler), `governance` (license and
  policy evaluation), `evaluation`, `compass`, and `oauth`.

## Commands

- Run all CI checks (gofmt, vet, staticcheck, race tests): `./ci_check` (add `-c` to
  use the test cache).
- Test all: `go test -race ./...`
- Lint & format: `staticcheck ./...`, `go vet ./...`, and `gofmt -s -w .`
- Code generation: `go generate ./...`. This runs enumify in `pkg/enum` (install with
  `go install go.rtnl.ai/enumify/cmd/enumify@latest`) and `cmd/build-assets`, which
  writes `pkg/web/dist`. Setting `GENERATE_OPENAPI` also converts the OpenAPI YAML
  to JSON with `yq`. Commit the generated `*_gen.go` files, but never commit
  `pkg/web/dist/`.
- Local dependencies (Postgres, Quarterdeck, telemetry, MCP fixtures):
  `docker compose up -d`
- Run the server: `go run ./cmd/endeavor serve`, or `air` for live reload.
- Tidy modules: `go mod tidy`
- Spellcheck: `cspell`, or `npx cspell <files>` to check only the files you changed
  (a full run reports words that are already in the repository).

## Go Conventions

- Always pass `context.Context` as the first parameter in I/O or network functions.
- Use `any` instead of `interface{}`.
- Prefer assigning errors in the `if` statement over using `:=` on the line before
  it. Declare the variables first (with `var`, or as named results), then assign them
  in the condition:

  ```go
  var task *api.Task
  if task, err = operations.CreateTask(ctx, s.store, agentID, in); err != nil {
  	return s.taskOperationError(err, "could not create task")
  }
  ```
- Put logic that both HTTP handlers and MCP tools need in `pkg/server/operations`
  rather than duplicating it.
- Update this file when project conventions change.

### Errors

- Import `go.rtnl.ai/endeavor/pkg/errors` as `errors`, without an alias. It
  re-exports `New`, `Fmt`, `Is`, `As`, and `Join`, and adds `In` and `AsType`, so do
  not import the standard library `errors` alongside it.
- Do not use `errors.New` inside of functions. Define errors as variables instead:
  errors shared across packages go in `pkg/errors/errors.go`, and errors internal to
  a package go in that package's `errors.go` file. Wrapping a defined error with
  `errors.Fmt("%w: ...", ErrX)` inside a function is fine.
- HTTP handlers implement `HandlerFunc` and return an `*errors.HTTPError` rather than
  writing the error themselves. Build it with `api.Error(status, err, message)` (or
  `api.ErrorWithCode` when clients need a stable error code); the message is what
  the client sees, so do not put internal details in it. Map store errors with
  `s.ReplyStoreError(err, resource.X)`.
- Handler names passed to `Handler` must start with `api.` or `ui.`.
- Types that the API accepts implement `Validate() error` using
  `go.rtnl.ai/x/validation` (for example `validation.Incorrect`), combining field
  errors with `errors.ValidationError` so that every invalid field is reported in one
  reply. `api.Error` renders `validation.Errors` as per-field errors. Reply with 422
  for an invalid request body and 400 for a query or path that cannot be parsed.

### Database

- Every schema change needs a new numbered migration in both
  `pkg/store/sqlite/migrations` and `pkg/store/postgres/migrations`, and both
  backends must behave the same.
- Never edit a migration that has already been merged; add a new one.

## Frontend

- Read `DESIGN.md` before changing templates or styles; it lists the AppStack
  components and variants to use. Update it when you add a shared style.
- Follow `.cursor/rules/frontend/style.md` for HTML and CSS, and
  `.cursor/skills/htmx-documentation/SKILL.md` when working with `hx-*` attributes or
  the HTMX helpers.
- Static file sources live in `pkg/web/static`. To add one, follow "Adding static
  files" in `README.md`: register bundled JS/CSS in `pkg/web/buildassets/build.go`
  or other assets in `pkg/web/buildassets/allowlist.go`, then reference it with
  `{{ static "/path" }}`.

## Testing Rules

- Find the CI plan in the .github/workflows folder.
- Co-locate unit tests (`*_test.go`) next to implementation files except for Go
  template rendering tests.
- Place template rendering tests under `pkg/web/tests/templates/`, following the layout of
  `pkg/web/templates/`. Use `pkg/web/tests/templates/components/` for shared components
  and the corresponding `studio/` or `workspace/` subdirectory for feature-specific
  templates. See [the delete modal test](pkg/web/tests/templates/components/delete_modal_test.go)
  for an example.
- Tests in `pkg/server` and its subpackages should be white-box: they use the package
  under test (no `_test` packages and no `_internal_test.go` files). Many existing
  tests are still in `_test` packages; write new tests as white-box tests, and move
  an existing test file to the package under test when you substantially change it.
- Prefer table-driven tests using `t.Run` subtests.
- Add a regression test for every bug fix when practical.
- Use "github.com/stretchr/testify/require" for assertion statements in tests
  (`s.Require()` inside testify suites).
- Every require assertion must have a message explaining why the assertion is needed
  or what the assertion is testing for.
- Tests that need a database use `conftest.RunSuites` with
  `tidal/suite.DatabaseSuite` and run against both SQLite and Postgres (see "Writing
  DB-backed tests with `conftest`" in `README.md`). Postgres tests need
  `POSTGRES_DATABASE_URL`, which `conftest.LoadEnv` reads from `.env`, and the
  Postgres container from `docker compose`.
- Use the `pkg/store/mock` backend only when a test needs store behavior that a real
  database cannot produce.

## Documentation

- Developer setup and operations docs go in `README.md`; UI design rules go in
  `DESIGN.md`.
- Use `cspell` to ensure spelling is correct; maintain the `cspell.json` file for
  correct spellings of words or variable names that `cspell` does not recognize.
- Lists in `cspell.json` should be ordered alphabetically.
- Use the `readable-prose` skill, if available, for creating documentation.

# PR Instructions

- We use Shortcut for project management; Shortcut stories are referred to as SC-XXXX
  where XXXX is the story number.
- If working on a Shortcut story make sure the branch is sc-XXXX/feature (or
  username/sc-XXXX/feature) where XXXX is the story number and feature is a
  slugified short description of the feature.
- If working on a Shortcut story add "FIXES SC-XXXX" to the body of the git commit
  message.
- When working on a story, make sure it is added to the current sprint, assigned an
  owner if not already assigned, and moved to the "Working on it" state.
- Ensure all stories being worked on have an effort estimate of 1, 2, 3, 5, or 8 points.
- Start commit subjects and PR titles with a bracket prefix for the type of change:
  [FEAT] for features, [FIX] for bug fixes, or [CHORE], [DOCS], [STYLE],
  [REFACTOR], [PERF], or [TEST] where appropriate. This is not the `feat:` style of
  conventional commits.
- Fill PR descriptions from `.github/pull_request_template.md`.
- Always run `./ci_check` (or at least `staticcheck ./...` and `go test -race ./...`)
  before committing.

### Git and attribution

- Don't stage or commit anything unless I explicitly ask you to. Saying "next step",
  or running a skill whose purpose is to commit, counts as asking.
- Never add attribution to commits, pull requests, or drafted text. That means no
  "Generated with ..." footers and no Co-Authored-By trailers.
- Never commit secrets or local state: `.env`, `.secret`, coffer key files (`*.pem`),
  local `*.db` databases, or anything under `tmp/`.
- All git commits must be signed; prompt the user to unlock the gpg agent if needed.

# Improve these instructions

Suggest improvements only when a task reveals a concrete, reusable gap or conflict.
Explain the proposed change and ask before editing unless already requested. Otherwise
stay silent: do not announce "no improvements," invent suggestions, or repeat guidance
already captured here. Keep this general so that any local or remote agent can use it
as a reference, no matter the provider.
