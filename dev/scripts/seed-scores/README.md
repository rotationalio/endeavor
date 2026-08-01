# Generation scoring end-to-end test

`seed-scores` is an end-to-end test for the generation metrics and human
feedback flow on the current branch. It creates generations, comments, and a
reviewer assignment in an existing experiment, then calls the running API.
When the process exits, it removes only the generation, comments, review, and
cascaded scores created by that run. It refuses to run when the selected user
already has a review assignment for the experiment, preventing changes to
pre-existing review data.

The test exercises:

- `GET /v2/generations/:id/metrics`
- valid `POST /v2/generations/:id/feedback`
- feedback progress and score persistence
- invalid score or metric validation returning `422`
- the current `ScoreValidator` rules for the first human metric on the task

The experiment must already exist and its task must have at least one
non-system metric. The script chooses a valid score from that metric's options
or scoring configuration. It does not create or modify the experiment or its
metrics.

## Run against Docker Compose

Start the local stack:

```sh
docker compose up -d --build
```

Load the local environment and provide an experiment ID plus an authenticated
token:

```sh
set -a
source .env
set +a

ENDEAVOR_EXPERIMENT_ID='01...' \
ENDEAVOR_ORIGIN='http://localhost:8000' \
ENDEAVOR_USER_EMAIL='you@example.com' \
ENDEAVOR_USER_PASSWORD='...' \
go run ./dev/scripts/seed-scores
```

The script logs in through Quarterdeck at `http://localhost:8888/v1/login`.
Set `ENDEAVOR_AUTH_ORIGIN` when Quarterdeck is at another address. An existing
`ENDEAVOR_ACCESS_TOKEN` takes precedence. Client credentials are retained for
machine-authenticated calls, but do not produce the user-scoped token required
by generation feedback.

Set `ENDEAVOR_USER_ID` to explicitly select the reviewer; otherwise the script
looks up the user by `ENDEAVOR_USER_EMAIL`.

Optional settings:

```sh
ENDEAVOR_COUNT=5        # number of generations; defaults to 5
ENDEAVOR_ORIGIN=...     # defaults to http://localhost:8000
```

The command exits non-zero and prints the HTTP response body when an endpoint
check fails. The fixture rows are removed after the test completes, including
when an endpoint assertion fails.
