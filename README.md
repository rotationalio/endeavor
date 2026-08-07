# Endeavor

**Endeavor** is an open-source AI experimentation studio designed to help teams configure, test, and evaluate large language model (LLM) workflows with scientific rigor and speed.

## What problem does Endeavor solve?

Most AI adoption efforts fail not because the models are bad, but because the experimentation is chaotic, undocumented, and misaligned with real business goals. Endeavor helps teams overcome that by:

- Giving power users a way to define structured experiments with clear evaluation criteria
- Supporting side-by-side model comparisons across multiple tasks and prompts
- Making it easy to re-run, iterate, and share experiments
- Enabling reviewers to provide consistent feedback via tagging or voting interfaces
- Providing a UI for experimentation that’s accessible to technical and semi-technical teams

In short, Endeavor is for teams that want to stop guessing about AI and start converging.

## Current Status

We’re building the MVP focused on:

- Principal Investigators: configure, re-run, and compare experiments
- Supporting Reviewers: evaluate model outputs with consistent frameworks
- Local-first development: bootstrap UI + HTMX frontend, Go backend, OpenAI API for inference

Self-hosted model support and orchestration integrations coming Summer 2025.

## Getting Started

OpenRouter environment variables are used by live tests and selected CLI migration tools. They do not configure the providers used to run Endeavor experiments: configure experiment providers and their credentials in the Endeavor UI instead. If you need the test or CLI integration, create an API key from [OpenRouter](https://openrouter.ai/) and add it to a `.env` file in the same directory as `docker-compose.yaml`.

```shell
cp .env.template .env
```

in `.env`:

```shell
# OpenRouter
ENDEAVOR_OPENROUTER_ENDPOINT_URL=https://openrouter.ai/api/v1
ENDEAVOR_OPENROUTER_API_KEY=your_api_key_here
```

### Local Development

For local development, you'll need to run Endeavor's dependencies such as the Mock OpenAI server, Quarterdeck, and external databases. We've set up a `docker-compose.yaml` file to allow you to easily run the dependencies while working on Endeavor.

First make sure that you have your `$GOPATH` environment variable set. The `docker-compose.yaml` depends on that environment variable. In your `$GOPATH/src` directory, create a directory called `go.rtnl.ai`, then clone the Endeavor and Quarterdeck repositories into it if you haven't already:

```shell
cd $GOPATH/src
mkdir go.rtnl.ai && cd go.rtnl.ai
git clone https://github.com/rotationalio/quarterdeck.git
git clone https://github.com/rotationalio/endeavor.git
cd endeavor
```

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

Stop the services with:

```shell
# Ctrl + C if you didn't run with '-d', then:
docker compose down
```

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

#### Development Telemetry Setup

**OpenObserve** uses the upstream image as-is (distroless, so compose does not HTTP-probe it; `otel-collector` starts after OpenObserve’s container is up). The **`otel-collector`** service is **built** from [`dev/deploy/otel-collector`](./dev/deploy/otel-collector) (upstream contrib binary plus `wget` for Docker health checks). Run `docker compose build otel-collector` or `docker compose up --build` after changing that Dockerfile or bumping the upstream tag. It receives OTLP on **localhost:4317** (gRPC) and **localhost:4318** (HTTP) and forwards telemetry to **OpenObserve** (UI at [http://localhost:5080](http://localhost:5080)) while also appending **JSON lines** (traces, logs, and metrics) to a single file under `./tmp/telemetry` per collector start (`telemetry-<UTC>.jsonl`). **Files accumulate**; delete old runs when you want disk back. Configure `OO_OTLP_*` in `.env` as in `.env.template`.

#### Development use of 'Beacon'

Beacon is Rotational Labs' licensing and artifact service. It provides the fixtures for the Compass feature, for example. If you have access to the service, then you can setup local development using it by adding it to your `$GOPATH`:

```shell
cd $GOPATH/src/cd go.rtnl.ai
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

### Coffer key (local development)

After `cp .env.template .env` and with Postgres up (`docker compose up`), generate a default-namespace key and set `ENDEAVOR_COFFER_KEYS` in `.env` to the value printed by `--print-env`. The server auto-registers the key in `coffer_keys` on first startup—no separate register step is required for local dev.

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

For full coffer behavior, key format, lifecycle, and rotation commands, see [Coffer (secret encryption at rest)](#coffer-secret-encryption-at-rest) below.

### Authenticating Locally

When you first run the Quarterdeck service, you'll have to create a user locally in order to login and start using Endeavor. You can do this from the command line when the docker compose is running as follows:

```shell
$ docker compose exec quarterdeck \
    quarterdeck createuser -n "Your Name" -e "you@example.com"
```

This command will prompt you to type in your password and confirm it; at which point you should be able to login to Endeavor when you open the UI in a browser!

### Integration tests

`conftest.LoadEnv` applies a small **allowlist** from your `.env`: `POSTGRES_DATABASE_URL` (Postgres test DSN on port `6543`), `ENDEAVOR_OPENROUTER_API_KEY`, and `ENDEAVOR_OPENROUTER_ENDPOINT_URL`. It does **not** load `ENDEAVOR_DATABASE_URL`, blobs paths, or other app runtime config.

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
    Store *storev2.Store
    Cfg   config.Config
}

func (s *exampleSuite) SetupSuite() {
    s.DatabaseSuite.SetupSuite()
    s.Cfg = conftest.PrepareTestConfig(s.T(), &s.DatabaseSuite, conftest.TestConfigOptions{})

    dsnCopy := s.DSN()
    var err error
    s.Store, err = storev2.Open((&dsnCopy).String())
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

## Database Management

The `db` command is used to manage the endeavor studio database. For example, to load the default task templates into the database, you can use the following command.

```shell
go run cmd/db/main.go import -f templates
```

## Provider bootstrap

Use the `provider` operator commands to seed provider rows and rotate credentials stored in coffer secrets.

```shell
# Add a provider with flags (OpenRouter defaults are applied from --type=openrouter).
bin/endeavor provider add \
  --type openrouter \
  --name "OpenRouter" \
  --api-key "<api-key>"

# Add a provider from JSON payload file.
endeavor provider add --jsonfile ./provider.json

# Add an OpenRouter provider using a shortcut.
endeavor provider add --openrouter "<api-key>"
endeavor provider add --or "<api-key>" # shorter alternative

# Rotate credentials for an existing provider.
endeavor provider update-creds \
  --id "<provider-ulid>" \
  --api-key "<new-api-key>"
```

Both commands support `--dsn` to override the database URL for the current invocation.

## Backup & Restore

**Security:** `.endb.zip` archives hold database rows (and optional media blobs) as a plain ZIP—there is no built-in encryption. Treat every file like sensitive credentials: limit who can read it, encrypt at rest if it leaves a trusted disk, and prefer encrypted or private transport.

The **`endeavor db backup`** and **`endeavor db restore`** subcommands produce and load these archives for backup, migration, or cloning. Full flags and env wiring are in `endeavor db backup --help` and `endeavor db restore --help`.

Note that normally the `--include-media` flag is not needed for backup operations unless you plan to migrate the media to a different `pkg/blobs` storage system, such as a file folder to S3 or to a new file folder or a new S3 bucket. It is usually not needed for v1 -> v2 migrations in most cases (see "One-step v1 -> v2 migration" below for more migration details).

Optional **`--dsn`** overrides the Postgres URL from your loaded configuration for that run only.

Restore requires an explicit **`--mode`**: `require-empty`, `truncate-replace`, `upsert`, or `skip-existing` (semantics are described in `--help`; writes can be destructive).

Restore also supports **`--to-version`**:

- `--to-version=v1` (default) uses the original v1 restore path and supports all restore modes.
- `--to-version=v2` translates a v1 archive into v2 models and restores into v2 tables; this path currently supports only `--mode=require-empty`.
  - `require-empty` checks that target v2 tables are empty before insert (it is not an upsert mode).
  - For Postgres-backed flows, v2 restore/migration requires v1 schema migration level `migrations_v1 >= 15` (the command opens v1 first so migrations can apply before the check).

```shell
endeavor db backup --out=/tmp/snapshot.endb.zip
endeavor db restore --in=/tmp/snapshot.endb.zip --dry-run
endeavor db restore --in=/tmp/snapshot.endb.zip --mode=truncate-replace
endeavor db restore --in=/tmp/snapshot.endb.zip --to-version=v2 --mode=require-empty
```

### One-step v1 -> v2 migration

Use **`endeavor db migrate-v1-to-v2`** when you want a single command that:

1. Creates a temporary v1 backup ZIP.
2. Immediately restores it through the v1->v2 translator.
3. Cleans up the temporary archive file.

This command accepts the global `--dsn` and an optional (usually not needed; see "Backup & Restore" above) `--include-media` flag.

#### Coffer prerequisite for v1 -> v2

Before running v1 -> v2 migration, ensure a default-namespace (`""`) key is registered in the legacy v1 `coffer_keys` table on the source database (this becomes `coffer_keys_v1` in the translated v2 restore flow).

Current `endeavor coffer register` writes to v2 `coffer_keys`, so if you need to register the legacy v1 row, use the `v0.37.0` CLI:

```shell
# From your current working tree, build the legacy registrar binary.
git fetch --tags
git checkout v0.37.0
go build -o ./tmp/bin/endeavor-v0.37.0 ./cmd/endeavor

# Generate a key file and register default namespace into v1 coffer_keys.
# Be sure to save it under a different key name if you are generating tenant keys,
# below example is when you are working in development mode.
./tmp/bin/endeavor-v0.37.0 coffer generate \
  --output ./tmp/coffer/default.pem \
  --register \
  --namespace "" \
  --dsn "postgres://..."

# Return to your current branch/commit before running migration with the current binary.
git checkout -
```

```shell
endeavor db migrate-v1-to-v2 --dsn "postgres://..." --verbose
endeavor db migrate-v1-to-v2 --dsn "postgres://..." --include-media --verbose
```

(`--verbose` flag is recommended to see the progress and final status of the backup and restore operations.)

## Coffer (secret encryption at rest)

**Coffer** encrypts application secrets in `coffer_secrets` using active PKCS#8 keys from the environment. Keys are namespace-scoped; the empty-string namespace (`""`) is the default write namespace.

```shell
ENDEAVOR_COFFER_KEYS='":"<base64-pkcs8>","acme":"<base64-pkcs8>"'
```

Values are one line of standard base64 PKCS#8 DER per namespace. Startup **verifies** each configured key against `coffer_keys` (shibboleth decrypts when a live row exists). Namespaces with no live row are **auto-registered** on first startup—put the key in `ENDEAVOR_COFFER_KEYS` and start the server. When a live row exists but the key id differs, startup fails; run **`endeavor coffer retire`** to rotate secrets onto the new key.

### Key lifecycle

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

## Frontend assets

Sources live in [`pkg/web/static`](pkg/web/static). Day-to-day dev can serve that tree as-is; Docker builds run [`cmd/build-assets`](./cmd/build-assets) and ship [`pkg/web/dist`](pkg/web/dist) (gitignored). From the module root:

```shell
go run ./cmd/build-assets
```

or run `go generate` (which also generates other code/files in addition to `dist/`):

```shell
go generate ./...
```

### Adding static files

1. Add the file under `pkg/web/static`.
2. Decide how the file should be handled:
   A. **If it's first-party JS/CSS that should be bundled** — add its path to `EntrySourcePaths` in [`pkg/web/buildassets/build.go`](pkg/web/buildassets/build.go).
   B. **If it's any other asset the browser loads directly** — make sure its path is included in the copy allowlist in [`pkg/web/buildassets/allowlist.go`](pkg/web/buildassets/allowlist.go), either as an exact file or a prefix; extend those lists if necessary.
3. Reference it in templates with `{{ static "/path/under/static" }}` (leading slash, forward slashes).
4. Run `go run ./cmd/build-assets` and `go test ./pkg/web/buildassets/...`.

To run the app against `pkg/web/dist` locally, set `ENDEAVOR_STATIC_ROOT` as in `.env.template`.

## License

This project is licensed under the BSD 3-Clause License with an additional [Commons Clause](https://commonsclause.com/). See [`LICENSE.txt`](./LICENSE.txt) for details.

## About Rotational Labs

Endeavor is developed by [Rotational Labs](https://rotational.io), a team of engineers and scientists building AI infrastructure for serious work.
