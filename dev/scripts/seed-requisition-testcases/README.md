# seed-requisition-testcases

Inserts local dev test cases for exercising requisition ZIP export and import.

The script writes directly to your Endeavor database and blob store (it does not call the HTTP API). After seeding, use the v2 download/upload endpoints to test the crate format end-to-end.

## Prerequisites

- Postgres running (for example via `docker compose up -d postgres`)
- `.env` configured with at least:
  - `ENDEAVOR_DATABASE_URL`
  - `ENDEAVOR_BLOBS_URI` (optional; defaults to `file://./tmp/endeavor/blobs`)
- Endeavor running locally when testing curl commands (`ENDEAVOR_BIND_ADDR`, typically `:8000`)

## Run

From the repository root:

```bash
set -a && source .env && set +a
go run ./dev/scripts/seed-requisition-testcases
```

Re-running is safe: any existing rows with the same titles are deleted first, then recreated. The script prints fresh test case ULIDs and ready-to-run curl commands.

## What gets seeded

| Title | ZIP layout | Attachments |
|-------|------------|-------------|
| Requisition Dev Single | Flat (single case at zip root) | `prompt.txt`, `params.json` |
| Requisition Dev Multi Alpha | Folder (`requisition-dev-multi-alpha/`) | `notes.txt`, `config.json` |
| Requisition Dev Multi Beta | Folder (`requisition-dev-multi-beta/`) | `add-test-case.mp4` (from `dev/cdn/videos/docs/test_cases/`) |

Each case includes JSON context suitable for round-trip export/import testing.

## Test with curl

Download and upload routes require authentication. Without a valid session, curl saves a small JSON error body to your `-o` file — `unzip` will then report that the file is not a zip archive.

Replace `<SINGLE_ID>`, `<ALPHA_ID>`, and `<BETA_ID>` with the ULIDs printed by the seed script.

### Authentication

The v2 API expects a Quarterdeck **Bearer token** (same as browser API calls).

1. Log in at <http://localhost:8000>
2. Open browser DevTools → **Network**
3. Trigger any authenticated `/v2/...` request (for example, open Test Cases in the UI)
4. Copy the `Authorization: Bearer …` header value from that request
5. Export it for curl:

```bash
export ENDEAVOR_ACCESS_TOKEN='paste-token-here'
```

Use `-H "Authorization: Bearer $ENDEAVOR_ACCESS_TOKEN"` on every curl below.

Add **`-f`** so curl fails on HTTP errors instead of writing JSON into your `.zip` file.

### Download

**Flat single-case ZIP:**

```bash
curl -f -X POST 'http://localhost:8000/v2/testcases/download?testcases=<SINGLE_ID>' \
  -H "Authorization: Bearer $ENDEAVOR_ACCESS_TOKEN" \
  -o requisition-dev-single.zip
```

**Multi-case ZIP (folder layout):**

```bash
curl -f -X POST 'http://localhost:8000/v2/testcases/download?testcases=<ALPHA_ID>&testcases=<BETA_ID>' \
  -H "Authorization: Bearer $ENDEAVOR_ACCESS_TOKEN" \
  -o requisition-dev-multi.zip
```

Verify the download before unzipping:

```bash
file requisition-dev-single.zip   # should say: Zip archive data
unzip -l requisition-dev-single.zip
unzip -l requisition-dev-multi.zip
```

A single-case export should contain `testcase.yaml` and attachment files at the zip root. A multi-case export should contain one folder per case slug.

### Upload (round-trip)

The upload endpoint accepts either multipart form data or a raw zip body.

**Multipart (browser-style, field name `file`):**

```bash
curl -f -X POST 'http://localhost:8000/v2/testcases/upload' \
  -H "Authorization: Bearer $ENDEAVOR_ACCESS_TOKEN" \
  -F 'file=@requisition-dev-single.zip'
```

**Raw zip body (curl/API):**

```bash
curl -f -X POST 'http://localhost:8000/v2/testcases/upload' \
  -H "Authorization: Bearer $ENDEAVOR_ACCESS_TOKEN" \
  -H 'Content-Type: application/zip' \
  --data-binary @requisition-dev-multi.zip
```

A successful import returns `201` with a JSON body like `{"testcases": 1}` or `{"testcases": 2}`. Import always creates new test case rows (it does not update existing ones), so rename titles inside the zip or delete imported rows before re-uploading the same file.

### Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| `unzip: cannot find zipfile directory` | curl saved a JSON error (usually `401`) to the output file | Run `file requisition-dev-single.zip`. If it says `JSON data`, re-authenticate and add `-f` to curl |
| `{"success":false,"error":"this endpoint requires authentication"}` | Missing or expired token | Copy a fresh Bearer token from DevTools after logging in |
| `curl: (22) The requested URL returned error: 401` | Same as above | Expected when using `-f` — fix auth before retrying |
