# Endeavor

[![CI Build, Linting, and Tests](https://github.com/rotationalio/endeavor/actions/workflows/tests.yaml/badge.svg)](https://github.com/rotationalio/endeavor/actions/workflows/tests.yaml)
[![Containers](https://github.com/rotationalio/endeavor/actions/workflows/containers.yaml/badge.svg)](https://github.com/rotationalio/endeavor/actions/workflows/containers.yaml)
[![Go Doc](https://pkg.go.dev/badge/go.rtnl.ai/endeavor)](https://pkg.go.dev/go.rtnl.ai/endeavor)

**Endeavor** is an open-source AI experimentation studio designed to help teams configure, test, and evaluate large language model (LLM) workflows with scientific rigor and speed.

## Table of Contents

- [What problem does Endeavor solve?](#what-problem-does-endeavor-solve)
- [Deploying Endeavor](#deploying-endeavor)
- [Configuration](#configuration)
- [Operations & Security Reference](#operations--security-reference)
  - [Endeavor MCP Server](#endeavor-mcp-server)
  - [Coffer (secret encryption at rest)](#coffer-secret-encryption-at-rest)
  - [Browser CSRF protection](#browser-csrf-protection)
- [Local Development](#local-development)
  - [1. Prerequisites & Repository Layout](#1-prerequisites--repository-layout)
  - [2. Environment Configuration (`.env`)](#2-environment-configuration-env)
  - [3. Start Local Dependencies (`docker compose`)](#3-start-local-dependencies-docker-compose)
  - [4. Run Endeavor & Authenticate Locally](#4-run-endeavor--authenticate-locally)
  - [Frontend assets](#frontend-assets)
  - [Testing & CI Checks](#testing--ci-checks)
  - [Local Telemetry & Optional Services](#local-telemetry--optional-services)
- [Deployment Maintenance](#deployment-maintenance)
- [License](#license)
- [About Rotational Labs](#about-rotational-labs)

## What problem does Endeavor solve?

Turning AI model capability into business capability takes more than a good prompt. Teams need to tailor AI workflows to their business, evaluate them against real requirements, and control what runs in production as requirements change.

Endeavor gives teams the AI rails and task engine to build, test, deploy, and improve those workflows in one place.

- Prototype a workflow around your business: Break a process into tasks and define what a good result looks like for each one.
- Experiment and evaluate: Compare models and prompts on the same test cases, rerun experiments, and collect structured feedback from reviewers.
- Deploy in one click: Publish evaluated tasks as governed API endpoints your existing applications and services can call.
- Manage change and adapt workflows in production: Swap models and update prompts on the fly, or test changes against your evaluation criteria before releasing a new version.

In short, Endeavor is for teams that want to turn AI models into business capabilities they can tailor, deploy, and improve on their own terms.

## Deploying Endeavor

If you would like a managed deployment without operating the infrastructure yourself, [contact Rotational Labs](https://rotational.ai) to run Endeavor for you.

For self-managed deployments, build a container image from the repository's [`Dockerfile`](./Dockerfile) (which bundles the compiled frontend assets and `endeavor` binary and runs `endeavor serve` on port `8000`) and push it to your container registry:

```shell
docker build -t <your-registry>/endeavor:<tag> .
```

For Kubernetes deployments, we provide a Helm chart in [`rotationalio/helm-charts`](https://github.com/rotationalio/helm-charts/tree/main/charts/endeavor). The chart deploys Endeavor alongside an embedded Quarterdeck authentication subchart, and wires up configuration and secrets for PostgreSQL, Coffer encryption keys, S3 or persistent-volume blob storage, CORS/CSRF origins, and OpenTelemetry. See the [`charts/endeavor` documentation](https://github.com/rotationalio/helm-charts/tree/main/charts/endeavor) in that repository for installation instructions and values configuration.

Production and local development topologies closely mirror one another—see the [Endeavor Helm chart](https://github.com/rotationalio/helm-charts/tree/main/charts/endeavor), [`docker-compose.yaml`](./docker-compose.yaml), and [`.env.template`](./.env.template) for how the services and environment variables fit together.

## Configuration

Endeavor is configured via environment variables (and `.env` files when present). Rather than duplicating every setting in this README, inspect the full configuration reference—including descriptions, types, and default values—directly from the CLI or [`.env.template`](./.env.template):

```shell
# Print the environment variable configuration guide (-l for list mode)
endeavor config
endeavor config --list
```

## Operations & Security Reference

### Endeavor MCP Server

Endeavor includes a built-in Model Context Protocol (MCP) HTTP server that exposes Endeavor platform tools over Streamable HTTP at two endpoints:

- **`/mcp`** — Exposes the named Endeavor platform tools (agents, models, tasks, test cases, experiments, generations, media, and releases).
- **`/mcp/api`** — Exposes the allowed platform tools through a generic 2-tool API interface (`tool_help` and `tool_call`).

#### Authenticating with Quarterdeck API Keys (`Basic` Token Header)

MCP clients can authenticate to `/mcp` and `/mcp/api` using a Quarterdeck API key passed as an HTTP `Authorization: Basic <token>` header. Endeavor exchanges the `Basic` credentials against Quarterdeck's `/v1/authenticate` endpoint for a short-lived bearer token (cached until shortly before expiration).

1. **Create an API key in Quarterdeck**:
   Open the Quarterdeck UI for your deployment (for example, `https://auth.endeavor.example`), navigate to **API Keys**, create a new key with the required permissions, and copy the **Client ID** and **Client Secret**.

2. **Generate the `Basic` authorization header value**:
   - **Using Endeavor's built-in browser helper**: Navigate to `/mcp` in your browser (for example, `https://endeavor.example/mcp`). When requested with `Accept: text/html`, Endeavor serves a client-side helper page where you can paste your Quarterdeck **Client ID** and **Client Secret** to generate and copy the `Basic <base64>` header value without transmitting your credentials.
   - **Using the command line**: Base64-encode `<client_id>:<client_secret>` directly:
     ```shell
     printf 'Basic %s\n' "$(printf '%s:%s' "$CLIENT_ID" "$CLIENT_SECRET" | base64 | tr -d '\n')"
     ```

3. **Configure your MCP client**:
   Pass the generated value in the `Authorization` header of your MCP client configuration:
   ```json
   {
     "mcpServers": {
       "endeavor": {
         "url": "https://endeavor.example/mcp",
         "headers": {
           "Authorization": "Basic <base64(client_id:client_secret)>"
         }
       }
     }
   }
   ```

### Coffer (secret encryption at rest)

**Coffer** encrypts application secrets in `coffer_secrets` using active PKCS#8 keys from the environment. Keys are namespace-scoped; the empty-string namespace (`""`) is the default write namespace.

```shell
ENDEAVOR_COFFER_KEYS='":"<base64-pkcs8>","acme":"<base64-pkcs8>"'
```

Values are one line of standard base64 PKCS#8 DER per namespace. Startup **verifies** each configured key against `coffer_keys` (shibboleth decrypts when a live row exists). Namespaces with no live row are **auto-registered** on first startup—put the key in `ENDEAVOR_COFFER_KEYS` and start the server. When a live row exists but the key id differs, startup fails; run **`endeavor coffer retire`** to rotate secrets onto the new key.

#### Key lifecycle

```shell
# Write a PEM key file; --print-env emits base64 for ENDEAVOR_COFFER_KEYS (stdout only).
endeavor coffer generate --output ./key.pem --print-env

# Optional: register a live coffer_keys row before startup (--dsn defaults to ENDEAVOR_DATABASE_URL).
endeavor coffer generate --output ./key.pem --register --namespace ""

# Optional: register an existing PEM key file (without generating a new key).
endeavor coffer register --input ./key.pem --namespace ""

# Retire defaults to dry-run; --no-dry-run performs the rotation transaction.
endeavor coffer retire --old ./old-key.pem --new ./new-key.pem
endeavor coffer retire --old ./old-key.pem --new ./new-key.pem --no-dry-run
```

**`coffer retire`** defaults to dry-run (crypto validation only). Pass **`--no-dry-run`** to reseal secrets, insert the new key row, and retire the old key in one transaction.

### Browser CSRF protection

Endeavor applies Gimlet's Fetch Metadata CSRF middleware globally to application routes. `GET`, `HEAD`, and `OPTIONS` bypass checks; same-origin mutations pass; same-site mutations require an exact trusted `Origin`. Missing or unrecognized metadata requires a trusted `Origin` or `Referer`. Cross-site and `Sec-Fetch-Site: none` mutations are rejected by default.

When `Sec-Fetch-Site`, `Origin`, and `Referer` are all absent, a verified bearer token may pass Gimlet's fallback; bearer credentials never override explicit cross-site or `none` metadata, or an untrusted origin. Merely supplying an `Authorization` header is not sufficient. Cookie authentication and cookie-based refresh remain protected, and route authentication and authorization still run normally. On `/mcp` and `/mcp/*` routes, requests carrying a valid `Authorization: Basic ...` header also bypass CSRF checks so route authentication can validate the Quarterdeck API key.

CSRF trust (`ENDEAVOR_CSRF_EXPECTED_ORIGINS`) is separate from CORS (`ENDEAVOR_ALLOW_ORIGINS`); cross-origin browser clients may need both configured with exact HTTP(S) origins (no wildcards or paths). See `endeavor config` for all `ENDEAVOR_CSRF_*` policy settings.

## Local Development

### 1. Prerequisites & Repository Layout

For local development, you'll need to run Endeavor's dependencies such as Quarterdeck, Postgres, telemetry collectors, and local MCP test databases. We've set up a `docker-compose.yaml` file to allow you to easily run the dependencies while working on Endeavor.

First make sure that you have your `$GOPATH` environment variable set. The `docker-compose.yaml` depends on that environment variable. In your `$GOPATH/src` directory, create a directory called `go.rtnl.ai`, then clone the Endeavor and Quarterdeck repositories into it if you haven't already:

```shell
cd $GOPATH/src
mkdir -p go.rtnl.ai && cd go.rtnl.ai
git clone https://github.com/rotationalio/quarterdeck.git
git clone https://github.com/rotationalio/endeavor.git
cd endeavor
```

### 2. Environment Configuration (`.env`)

Copy `.env.template` to `.env` in the same directory as `docker-compose.yaml`:

```shell
cp .env.template .env
```

If you already have a `.env` and want to add the template's new settings without
replacing your local values, run `python3 dev/scripts/merge_env_template.py`.
It updates `.env`, preserves existing and custom settings, and saves a timestamped
backup under `tmp/` before writing.

#### Coffer key (local development)

After `cp .env.template .env`, generate a default-namespace key and set `ENDEAVOR_COFFER_KEYS` in `.env` to the value printed by `--print-env`. The server auto-registers the key in `coffer_keys` on first startup—no separate register step is required for local dev.

Generate a new default-namespace key:

```shell
go build -o tmp/bin/endeavor ./cmd/endeavor
mkdir -p tmp/coffer
./tmp/bin/endeavor coffer generate \
  --output ./tmp/coffer/default.pem \
  --namespace "" \
  --print-env
```

Set `ENDEAVOR_COFFER_KEYS` in `.env` to the value printed by `--print-env`, then start the server.

To register a key row before startup (optional), or when using an existing PEM file:

```shell
./tmp/bin/endeavor coffer register \
  --input ./tmp/coffer/default.pem \
  --namespace "" \
  --print-env
```

For full coffer behavior, key format, lifecycle, and rotation commands, see [Coffer (secret encryption at rest)](#coffer-secret-encryption-at-rest) above.

### 3. Start Local Dependencies (`docker compose`)

Build the latest versions of the dependencies with docker compose:

```shell
docker compose build
```

Note that if changes are made to Quarterdeck or other dependencies, you should re-run this command to ensure you have the most up-to-date development code.

Then you can run docker compose:

```shell
docker compose up
```

Make sure to have a terminal window running with the dependencies while you're developing or run docker compose in the background with `docker compose up -d` (for 'detach').

| Service              | Local Address                                    | Purpose                                                                   |
| :------------------- | :----------------------------------------------- | :------------------------------------------------------------------------ |
| `postgres`           | `127.0.0.1:6543`                                 | Primary Endeavor Postgres database & MCP FloorMart fixture DB             |
| `quarterdeck`        | `http://127.0.0.1:8888`                          | Authentication, user management, and API keys                             |
| `openobserve`        | `http://127.0.0.1:5080`                          | Local telemetry UI (traces, logs, and metrics)                            |
| `otel-collector`     | `127.0.0.1:4317` (gRPC), `127.0.0.1:4318` (HTTP) | Receives OTLP telemetry and forwards to OpenObserve + `./tmp/telemetry`   |
| `mcp-toolbox`        | `http://127.0.0.1:5000/mcp` (UI: `/ui`)          | Local MCP server with seeded `nws`, `floormart`, and `noir-hawk` toolsets |
| `mongodb`            | `127.0.0.1:27017`                                | MongoDB fixture backing the `noir-hawk` MCP toolset                       |
| `beacon` _(profile)_ | `http://127.0.0.1:8800`                          | Paid Rotational Compass/Beacon fixture server (`--profile beacon` only)   |

Stop the services with:

```shell
# Ctrl + C if you didn't run with '-d', then:
docker compose down
```

### 4. Run Endeavor & Authenticate Locally

Start the Endeavor server (listens on `http://localhost:8000` by default in `.env.template`):

```shell
go run ./cmd/endeavor serve
```

#### Authenticating Locally

When you first run the Quarterdeck service, you'll have to create a user locally in order to login and start using Endeavor. You can do this from the command line when the docker compose is running as follows:

```shell
$ docker compose exec quarterdeck \
    quarterdeck createuser -n "Your Name" -e "you@example.com"
```

This command will prompt you to type in your password and confirm it; at which point you should be able to login to Endeavor when you open the UI in a browser!

### Frontend assets

Sources live in [`pkg/web/static`](pkg/web/static). Day-to-day dev can serve that tree as-is; Docker builds run [`cmd/build-assets`](./cmd/build-assets) and ship [`pkg/web/dist`](pkg/web/dist) (gitignored). From the module root:

```shell
go run ./cmd/build-assets
```

or run `go generate` (which also generates other code/files in addition to `dist/`):

```shell
go generate ./...
```

#### Adding static files

1. Add the file under `pkg/web/static`.
2. Decide how the file should be handled:
   A. **If it's first-party JS/CSS that should be bundled** — add its path to `EntrySourcePaths` in [`pkg/web/buildassets/build.go`](pkg/web/buildassets/build.go).
   B. **If it's any other asset the browser loads directly** — make sure its path is included in the copy allowlist in [`pkg/web/buildassets/allowlist.go`](pkg/web/buildassets/allowlist.go), either as an exact file or a prefix; extend those lists if necessary.
3. Reference it in templates with `{{ static "/path/under/static" }}` (leading slash, forward slashes).
4. Run `go run ./cmd/build-assets` and `go test ./pkg/web/buildassets/...`.

To run the app against `pkg/web/dist` locally, set `ENDEAVOR_STATIC_ROOT` as in `.env.template`.

### Testing & CI Checks

#### CI checks

The CI checks are run using the `./ci_check [-c]` script. This script will run the following checks (run with `-c` to use the default caching behavior of the go test command):

- go fmt
- go vet
- staticcheck
- go test

If run without the `-c` flag, the tests will be run with the `-count=1` flag, which force runs all tests from scratch.

#### Running tests locally

Common local test commands from the repository root:

```shell
# Compile all packages without running tests (fast graph check).
go test ./... -run '^$'

# Run all tests.
go test ./...

# Run all tests without cache.
go test ./... -count=1

# Run one package with verbose output.
go test ./pkg/media/serve -v

# Run one suite/test by name.
go test ./pkg/media/serve -run TestMediaserve -v
```

For DB-backed suites, set `POSTGRES_DATABASE_URL` (see `.env.template`) or those Postgres variants will fail fast with a prerequisite message.

#### Integration tests

`conftest.LoadEnv` loads `POSTGRES_DATABASE_URL` (Postgres test DSN on port `6543`) from your `.env` via a small allowlist. It does **not** load `ENDEAVOR_DATABASE_URL`, blobs paths, or other app runtime config so tests never accidentally mutate your local development database or secrets.

#### Writing DB-backed tests with `conftest`

For non-store packages that still need a real DB, use `conftest` + `tidal/suite.DatabaseSuite`:

```go
// This is the boilerplate example of a DB-backed test suite; see conftest
// package docs for more details.

func TestExampleSuite(t *testing.T) {
    opts := conftest.SuiteDefaults()
    opts.Providers = []string{conftest.ProviderSQLite, conftest.ProviderPostgres}

    conftest.RunSuites(t, opts, func(provider string) suite.TestingSuite {
        s := &exampleSuite{}
        conftest.ConfigureSuite(t, &s.DatabaseSuite, provider)
        return s
    })
}

type exampleSuite struct {
    suite.DatabaseSuite
    Store *store.Store
    Cfg   config.Config
}

func (s *exampleSuite) SetupSuite() {
    s.DatabaseSuite.SetupSuite()
    s.Cfg = conftest.PrepareTestConfig(s.T(), &s.DatabaseSuite, conftest.TestConfigOptions{})

    dsnCopy := s.DSN()
    var err error
    s.Store, err = store.Open((&dsnCopy).String())
    s.Require().NoError(err)
}

func (s *exampleSuite) SetupTest() {
    s.DatabaseSuite.SetupTest()
    conftest.SetupSuiteData(s.T(), &s.DatabaseSuite, s.Store, s.Cfg, conftest.SuiteDefaults())
}

// This is the actual test that will be run for each provider selected.
func (s *exampleSuite) TestSmoke() {
    s.Require().NotNil(s.Store)
}
```

Run that suite with:

```shell
go test ./pkg/yourpkg -run TestExampleSuite -v
```

#### Writing template tests

Place Go template rendering tests under `pkg/web/tests/templates/`, following the layout of `pkg/web/templates/`. Use `pkg/web/tests/templates/components/` for shared components and `pkg/web/tests/templates/studio/` or `pkg/web/tests/templates/workspace/` for feature-specific templates. Name each file after the component or page using the `*_test.go` suffix.

Call `conftest.InstallConfig(t, "")` before loading the template helpers so they can resolve static assets. Create an HTML template with `template.New(name)` and register the helpers from `new(web.Render).FuncMap()` before calling `ParseFS(web.Templates(), path)`. Use the template's filename for `name` and its path relative to `pkg/web/templates/` for `path`.

For each UI state, execute the template into a `bytes.Buffer` with the appropriate `scene.Scene` data. Check the rendered HTML for the expected content and attributes.

Run all template tests from the repository root.

```shell
go test -v ./pkg/web/tests/templates/...
```

### Local Telemetry & Optional Services

#### Development Telemetry Setup

**OpenObserve** uses the upstream image as-is (distroless, so compose does not HTTP-probe it; `otel-collector` starts after OpenObserve’s container is up). The **`otel-collector`** service is **built** from [`dev/deploy/otel-collector`](./dev/deploy/otel-collector) (upstream contrib binary plus `wget` for Docker health checks). Run `docker compose build otel-collector` or `docker compose up --build` after changing that Dockerfile or bumping the upstream tag. It receives OTLP on **localhost:4317** (gRPC) and **localhost:4318** (HTTP) and forwards telemetry to **OpenObserve** (UI at [http://localhost:5080](http://localhost:5080)) while also appending **JSON lines** (traces, logs, and metrics) to a single file under `./tmp/telemetry` per collector start (`telemetry-<UTC>.jsonl`). **Files accumulate**; delete old runs when you want disk back. Configure `OO_OTLP_*` in `.env` as in `.env.template`.

#### Development use of 'Beacon'

Beacon and Compass are paid Rotational Labs services (Beacon handles licensing and provides fixtures for the Compass feature), which is why the `beacon` service is gated behind a Docker Compose profile rather than started by default. If you have access to the repository, you can set up local development with it by cloning it into your `$GOPATH`:

```shell
cd $GOPATH/src/go.rtnl.ai
git clone https://github.com/rotationalio/beacon.git
```

You can then build and launch the local docker compose stack with the profile `beacon`:

```shell
docker compose --profile beacon build # only need when beacon changes
docker compose --profile beacon up
```

You can also use `docker compose --profile beacon up -d` to run detached from logs.

Later, you must also use the `beacon` profile to stop the stack, otherwise the `beacon` pod will still be running:

```shell
# Ctrl + C if you didn't run with '-d', then:
docker compose --profile beacon down
```

## Deployment Maintenance

Operator maintenance utilities for existing deployments live under `endeavor db`:

```shell
# Reset usage statistics that have invalid values (--dsn defaults to ENDEAVOR_DATABASE_URL)
endeavor db fix-usage --verbose
```

## License

This project is licensed under the BSD 3-Clause License with an additional [Commons Clause](https://commonsclause.com/). See [`LICENSE.txt`](./LICENSE.txt) for details.

## About Rotational Labs

Endeavor is developed by [Rotational Labs](https://rotational.io), a team of engineers and scientists building AI infrastructure for serious work.
