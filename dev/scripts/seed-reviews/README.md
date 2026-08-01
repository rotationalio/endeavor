# Reviewer endpoint fixture

Run this against a running local Endeavor server. It seeds temporary generations,
review assignments, and scores, checks the reviewer endpoints, then cleans up.

```sh
set -a; source .env; set +a
ENDEAVOR_EXPERIMENT_ID='01...' \
ENDEAVOR_ORIGIN='http://localhost:8000' \
go run ./dev/scripts/seed-reviews
```

The experiment must have at least one metric, and the database must contain at
least three users. `ENDEAVOR_COUNT` optionally controls the number of generations.
