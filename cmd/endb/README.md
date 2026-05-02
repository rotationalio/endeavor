# endb — Backup and restore

> **Secrets and encryption**
> Backup files contain row data verbatim, including any secrets stored in the database.
>
> Treat every `.endb.zip` file as a secret. Encrypt at rest, transfer over a trusted channel, and restrict access on shared storage.
>
> Built-in encryption is a planned feature (see [Encryption](#encryption)) but is **not implemented yet** — today the file is a plain ZIP.

## What it is

`endb` is the Endeavor operator CLI for streaming a single portable archive (`.endb.zip`) from Postgres: manifest, per-table JSONL, and optional media blobs. The Endeavor server can optionally expose the same backup stream over HTTP when `ENDEAVOR_BACKUP_ENABLE_API=true`. **Restore is CLI-only** (destructive; requires explicit `--mode`).

## CLI usage

Build or run from the repo root:

```shell
go build -o endb ./cmd/endb
```

### `endb backup`

Requires exactly one of `--out=PATH` or `--stdio`.

```shell
./endb backup --database-url="$ENDEAVOR_DATABASE_URL" --out=/tmp/endeavor.endb.zip
./endb backup --database-url="$ENDEAVOR_DATABASE_URL" --stdio > /tmp/endeavor.endb.zip
```

- **Media** is omitted by default (smaller rows-only archive). Pass **`--include-media`** to include `media/` blob payloads in the ZIP.
- **DSN**: `--database-url` or `DATABASE_URL` / `ENDEAVOR_DATABASE_URL`.
- **Progress**: default lines on stderr; `--quiet` for errors only; `--verbose` for extra detail and a validation text summary on stderr after the run when a report was produced.
- **`--validation-report=PATH`**: writes pretty-printed JSON (`ValidateReport`) when the archive can be re-read from disk (pass or fail). For `--stdio` backups, post-write validation is skipped and this flag is a no-op (a warning is logged).

### `endb restore`

Requires exactly one of `--in=PATH` or `--stdio`. Stdin is copied to a temp file first (ZIP needs random access), so the archive size is limited by available disk space for that copy.

```shell
./endb restore --database-url="$ENDEAVOR_DATABASE_URL" --in=/tmp/endeavor.endb.zip --mode=truncate-replace
./endb restore --database-url="$ENDEAVOR_DATABASE_URL" --in=/tmp/endeavor.endb.zip --mode=require-empty
./endb restore --database-url="$ENDEAVOR_DATABASE_URL" --in=/tmp/endeavor.endb.zip --dry-run
```

**Modes**

| Mode | Behavior |
|------|----------|
| `require-empty` | Plain `INSERT`; target tables must be empty. |
| `truncate-replace` | `TRUNCATE … CASCADE` on all registry tables, then `INSERT`. |
| `upsert` | `INSERT … ON CONFLICT DO UPDATE` on primary key (or composite key for `experiment_run_tasks`). |
| `skip-existing` | `INSERT … ON CONFLICT DO NOTHING`. |

## API usage

When `ENDEAVOR_BACKUP_ENABLE_API=true` (`Backup.EnableAPI` in config), an authenticated client may call:

```text
GET /v1/backup?media=true|false
```

Default is **`media=false`** (rows-only, same as the CLI). Pass **`?media=true`** to include blob payloads in the archive.

Example (rows-only, default):

```shell
curl -fL -H "Authorization: Bearer $ACCESS_TOKEN" \
  "http://localhost:8000/v1/backup" -o backup.endb.zip
```

With media blobs:

```shell
curl -fL -H "Authorization: Bearer $ACCESS_TOKEN" \
  "http://localhost:8000/v1/backup?media=true" -o backup.endb.zip
```

Response: `Content-Type: application/octet-stream` with `Content-Disposition: attachment; filename="endeavor-backup-<timestamp>.endb.zip"`.

The ZIP is streamed incrementally. If the server errors after some bytes have been sent, the saved file may be truncated; delete it and retry. Use `curl -f` or check the HTTP status—do not treat a partial file as a valid archive.

Post-write validation is **not** run on the HTTP response body (streaming has no seekable archive). Structured logs for the handler include `file_size` as the number of bytes written to the response. Validate downloaded archives locally (for example `endb restore --dry-run --in=file.endb.zip`).

If `ENDEAVOR_BACKUP_ENABLE_API` is unset or false, the route is not registered and probes receive **404**.

**Restore is intentionally CLI-only** — there is no `POST /v1/restore`. Use `endb restore` with `--mode` and `--dry-run`.

## `.endb.zip` layout

```
manifest.json
data/<table>.jsonl       one JSON object per line
media/<ulid>            optional raw bytes when media is included
```

Each JSONL line looks like:

```json
{"type":"users","version":"v1","model":{...}}
```

## Validation

Archives are validated automatically after a file-backed backup write and at the start of every restore. There is no `--no-validate`.

Typed errors (also listed in API/CLI logs and `ValidateReport.errors`):

| Error (message prefix `backup:`) | Meaning |
|------------------------------------|---------|
| `ErrUnsupportedFormatVersion` | Unknown `manifest.format_version`. |
| `ErrManifestHashMismatch` | Manifest table metadata is inconsistent. |
| `ErrManifestMissingTable` | Manifest and ZIP entries disagree (missing data file or missing manifest entry). |
| `ErrTableHashMismatch` | A table’s JSONL bytes do not match the manifest SHA-256. |
| `ErrArchiveHashMismatch` | `manifest.archive_sha256` does not match per-table hashes. |
| `ErrUnexpectedEntry` | Unexpected `data/*.jsonl` in the ZIP. |
| `ErrRowVersionMismatch` | A JSONL row’s `version` does not match `manifest.model_version`. |
| `ErrUnexpectedRowType` | A JSONL row’s `type` does not match the file’s table. |
| `ErrMediaChecksumMismatch` | `media/<id>` bytes do not match the row checksum (when media is included). |
| `ErrSchemaMismatch` | Restore: DB `migrations` max id ≠ `manifest.schema_version`. |
| `ErrUnknownModelVersion` | Restore: unsupported `manifest.model_version`. |
| `ErrTargetNotEmpty` | Restore with `require-empty` when a registry table already has rows. |
| `ErrUnknownTable` | Row references a table outside the registry. |

Use `--validation-report=PATH` for JSON, or `--verbose` on the CLI to print `ValidateReport.WriteText` to stderr after the run.

## Encryption (TODO)

Planned: integrate something like `filippo.io/age` (passphrase or recipient files). Until then, encrypt archives yourself or keep them off shared storage.

**age**

```shell
# Backup + encrypt (plaintext zip never on disk). Add --include-media if you need media/ blobs.
./endb backup --database-url="$ENDEAVOR_DATABASE_URL" --stdio | age -p > backup.endb.zip.age

# Decrypt + restore
age -d backup.endb.zip.age | ./endb restore --database-url="$ENDEAVOR_DATABASE_URL" --stdio --mode=truncate-replace
```

**gpg**

```shell
# Add --include-media to the backup line if you need media/ blobs in the archive.
./endb backup --database-url="$ENDEAVOR_DATABASE_URL" --stdio \
  | gpg --encrypt --recipient ops@example.com > backup.endb.zip.gpg

gpg --decrypt backup.endb.zip.gpg | ./endb restore --database-url="$ENDEAVOR_DATABASE_URL" --stdio --mode=truncate-replace
```

Because `--stdio` skips post-write validation on backup, use `--validation-report=PATH` on **restore** (after decrypt) if you need a JSON report.

## Troubleshooting

- **Partial HTTP download**: same streaming caveat as above; on any error or non-success status, discard the downloaded bytes.
- **Schema version mismatch**: align migrations (`manifest.schema_version` vs `SELECT max(id) FROM migrations`) before restore. An empty `migrations` table reports `0`; normal deployments after `InitializeSchema` should not see that.
- **Unknown model version**: archive was produced by a different Endeavor model generation; upgrade tooling or source release.
- **Target not empty** (`require-empty`): use `truncate-replace` after understanding data loss, or empty tables first.
- **Hash / row count errors**: file corruption, partial download, or tampering; re-copy the archive.
