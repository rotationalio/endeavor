# seed-requisition-testcases

Seeds local dev test cases for requisition ZIP export/import testing.

Put your Quarterdeck API key in `.env` (`ENDEAVOR_CLIENT_ID`, `ENDEAVOR_CLIENT_SECRET` — the token from <http://localhost:8888>), then:

```bash
set -a && source .env && set +a
go run ./dev/scripts/seed-requisition-testcases
```

The script prints a **copy-paste block** with auth, single-case download, and multi-case download — real ULIDs included, nothing to edit.

Re-running replaces rows with the same titles.

## Upload (after download)

```bash
curl -f -X POST "${ENDEAVOR_ORIGIN:-http://localhost:8000}/v2/testcases/upload" \
  -H "Authorization: Bearer $ENDEAVOR_ACCESS_TOKEN" \
  -H 'Content-Type: application/zip' \
  --data-binary @requisition-dev-single.zip

curl -f -X POST "${ENDEAVOR_ORIGIN:-http://localhost:8000}/v2/testcases/upload" \
  -H "Authorization: Bearer $ENDEAVOR_ACCESS_TOKEN" \
  -H 'Content-Type: application/zip' \
  --data-binary @requisition-dev-multi.zip
```
