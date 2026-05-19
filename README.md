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

### Authenticating Locally

When you first run the Quarterdeck service, you'll have to create a user locally in order to login and start using Endeavor. You can do this from the command line when the docker compose is running as follows:

```shell
$ docker compose exec quarterdeck \
    quarterdeck createuser -n "Your Name" -e "you@example.com"
```

This command will prompt you to type in your password and confirm it; at which point you should be able to login to Endeavor when you open the UI in a browser!

## Database Management

The `db` command is used to manage the endeavor studio database. For example, to load the default task templates into the database, you can use the following command.

```shell
go run cmd/db/main.go import -f templates
```

## Backup & Restore

**Security:** `.endb.zip` archives hold database rows (and optional media blobs) as a plain ZIP—there is no built-in encryption. Treat every file like sensitive credentials: limit who can read it, encrypt at rest if it leaves a trusted disk, and prefer encrypted or private transport.

The **`endeavor backup`** and **`endeavor restore`** subcommands produce and load these archives for backup, migration, or cloning. Full flags and env wiring are in `endeavor backup --help` and `endeavor restore --help`.

Optional **`--dsn`** overrides the Postgres URL from your loaded configuration for that run only.

Restore requires an explicit **`--mode`**: `require-empty`, `truncate-replace`, `upsert`, or `skip-existing` (semantics are described in `--help`; writes can be destructive).

```shell
endeavor backup --out=/tmp/snapshot.endb.zip
endeavor restore --in=/tmp/snapshot.endb.zip --dry-run
endeavor restore --in=/tmp/snapshot.endb.zip --mode=truncate-replace
```

## Coffer (secret encryption at rest)

**Coffer** encrypts application secrets stored in the `coffer_secrets` Postgres table using passwords supplied through the environment. Each password is tied to a **generation**; the highest configured generation is the active key (used for all new writes), and older generations stay loaded so previously-sealed rows can still be decrypted.

```shell
ENDEAVOR_COFFER_KEYS=1:<hex>,2:<hex>
```

**Invariants:** passwords are hex-encoded so any bytes survive an env var, each decoded password must be **at least 16 bytes**, and **no two generations may share the same password**. Treat the values like sensitive credentials—they are zeroed from memory after successful startup, but the env source is not.

On `endeavor serve`, any generation present in the env but missing from `coffer_keys` is **auto-bootstrapped** with a fresh salt and Argon2 params. Only one new generation may be added per startup, and it must equal `max(coffer_keys.generation) + 1`.

### Retiring a generation

**`endeavor coffer retirekey -g N`** re-encrypts every secret sealed under generation `N` to the active key, then marks the row retired. The active generation cannot be retired, and if any row fails to migrate **no** changes are committed and the generation is left non-retired. Use `--dry-run` to prove decrypt/re-seal works without writing.

```shell
endeavor coffer retirekey -g 1 --dry-run
endeavor coffer retirekey -g 1
```

Optional **`--dsn`** overrides the Postgres URL; **`--batch=N`** caps the rows fetched per iteration (default 500). Full flags are in `endeavor coffer retirekey --help`.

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
