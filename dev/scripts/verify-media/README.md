# verify-media

End-to-end checks for the multipart media API against a running Endeavor server.

## Prerequisites

- Endeavor server running locally (default `http://localhost:8000`)
- Database migrated with non-unique `media.checksum` and `idx_media_checksum`
- Credentials in `.env` or exported in the shell
- Enabled APIKey media creation (either temporarily if there is still a TODO in CreateMedia, or permanently if you fixed that TODO)

## Run

```bash
set -a && source .env && set +a
go run ./dev/scripts/verify-media
```

## What it verifies

1. Multipart upload creates media with expected checksum and file size
2. Retrieve returns `download_url`
3. Download returns bytes, `Content-Type`, and `Content-Disposition` with the media filename
4. Uploading identical bytes again creates a new media row with the same checksum
5. Deleting one of two duplicate-checksum rows leaves the blob available for the other
6. Deleting the last row referencing a checksum removes blob access

## Existing database quickfix

If your local Postgres database predates the schema change, run:

```bash
./dev/scripts/db/quickfix.sh
```
