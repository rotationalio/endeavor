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

OpenRouter is the default inference service for Endeavor. To use Endeavor locally, you should first create an API key from [OpenRouter](https://openrouter.ai/). Then, create a `.env` file in the same directory as `docker-compose.yaml` and put your API key there.

```shell
cp .env.template .env
```

in `.env`:

```shell
# Inference client
ENDEAVOR_INFERENCE_ENDPOINT_URL=https://openrouter.ai/api/v1
ENDEAVOR_INFERENCE_API_KEY=your_api_key_here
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

Endeavor encrypts application secrets at rest using PKCS#8 keys from **`ENDEAVOR_COFFER_KEYS`**. Each entry is **`namespace:<base64>`**; the empty namespace (`:<base64>` with nothing before it) is the default write namespace. Values are standard base64 PKCS#8 DER (the middle line of a `.pem` key file, without BEGIN/END headers).

At startup, Endeavor **verifies** every configured key against a live row in **`coffer_keys`** (row exists, not retired, shibboleth decrypts). It does **not** insert keys for you.

After `cp .env.template .env` and with Postgres up (`docker compose up`), generate and register a default-namespace key, then set **`ENDEAVOR_COFFER_KEYS`** in `.env` to the base64 **`--print-env`** prints (prefix with `:` for the default namespace):

```shell
go build -o tmp/bin/endeavor ./cmd/endeavor
mkdir -p tmp/coffer
./tmp/bin/endeavor coffer generate \
  --output ./tmp/coffer/default.pem \
  --register \
  --namespace "" \
  --print-env
```

In `.env`, add the value of `ENDEAVOR_COFFER_KEYS` that is printed by `coffer generate` if you used the `--print-env` flag:

```shell
ENDEAVOR_COFFER_KEYS="{namespace}:{base64}"
```

`--register` uses **`ENDEAVOR_DATABASE_URL`** from your environment (already set in `.env` when compose is configured). Key rotation and retirement are documented under [Coffer (secret encryption at rest)](#coffer-secret-encryption-at-rest).

If you wish to register a PEM you already have that is the right key type for a specific locker edition, then use the `coffer register` command instead of `coffer generate`:

```shell
go build -o tmp/bin/endeavor ./cmd/endeavor
./tmp/bin/endeavor coffer register \
  --input ./tmp/coffer/default.pem \
  --namespace "" \
  --print-env
```

Then add the same value to `.env` as you did with `coffer generate` if you used the `--print-env` flag.

### Authenticating Locally

When you first run the Quarterdeck service, you'll have to create a user locally in order to login and start using Endeavor. You can do this from the command line when the docker compose is running as follows:

```shell
$ docker compose exec quarterdeck \
    quarterdeck createuser -n "Your Name" -e "you@example.com"
```

This command will prompt you to type in your password and confirm it; at which point you should be able to login to Endeavor when you open the UI in a browser!

### Integration tests

`conftest.LoadEnv` applies a small **allowlist** from your `.env`: `ENDEAVOR_TEST_ADMIN_URL` (Postgres maintenance DB on port `6543`), `ENDEAVOR_INFERENCE_API_KEY`, and `ENDEAVOR_INFERENCE_ENDPOINT_URL`. It does **not** load `ENDEAVOR_DATABASE_URL`, coffer keys, blobs paths, or other app config, so tests do not touch your dev `endeavor` database or coffer setup. Scratch DBs are created via `OpenTestDB`. CI sets the same variables in `.github/workflows/tests.yaml`.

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

Optional **`--dsn`** overrides the Postgres URL from your loaded configuration for that run only.

Restore requires an explicit **`--mode`**: `require-empty`, `truncate-replace`, `upsert`, or `skip-existing` (semantics are described in `--help`; writes can be destructive).

```shell
endeavor db backup --out=/tmp/snapshot.endb.zip
endeavor db restore --in=/tmp/snapshot.endb.zip --dry-run
endeavor db restore --in=/tmp/snapshot.endb.zip --mode=truncate-replace
```

## Coffer (secret encryption at rest)

**Coffer** encrypts application secrets in `coffer_secrets` using active PKCS#8 keys from the environment. Keys are namespace-scoped; the empty-string namespace (`""`) is the default write namespace.

```shell
ENDEAVOR_COFFER_KEYS='":"<base64-pkcs8>","acme":"<base64-pkcs8>"'
```

Values are one line of standard base64 PKCS#8 DER per namespace. Startup **verifies** each configured key against `coffer_keys` (row exists, not retired, shibboleth decrypts)—it does **not** auto-insert keys. Register keys with **`endeavor coffer generate --register`**.

### Key lifecycle

```shell
# Write a PEM key file; --print-env emits base64 for ENDEAVOR_COFFER_KEYS (stdout only).
endeavor coffer generate --output ./key.pem --print-env

# Register a live coffer_keys row (--dsn defaults to ENDEAVOR_DATABASE_URL).
endeavor coffer generate --output ./key.pem --register --namespace ""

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
