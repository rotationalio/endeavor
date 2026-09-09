# Generation attachment styling fixture

`seed-generation-attachments` inserts three generations on an existing experiment
for studio attachment partial styling:

| Title suffix | Output text | Error | Attachments |
|--------------|-------------|-------|-------------|
| `(with text)` | yes | no | all six |
| `(attachments only)` | no | no | all six |
| `(error)` | no | yes | none |

All six attachment types used by the studio partials:

| File | Content type | UI partial |
|------|--------------|------------|
| `seed-logo.png` | `image/png` | `attachment-image` (lazy thumbnail) |
| `seed-notes.txt` | `text/plain` | `attachment-other` |
| `seed-config.json` | `application/json` | `attachment-other` |
| `add-test-case.mp4` | `video/mp4` | `attachment-other` |
| `seed-sample.wav` | `audio/wav` | `attachment-other` |
| `seed-brief.pdf` | `application/pdf` | `attachment-other` |

Re-running replaces any prior generation whose title starts with
`Dev Seed Generation Attachments` on that experiment (cascade deletes
`generation_media` links; media rows remain in the store).

## Run

```sh
set -a
source .env
set +a

ENDEAVOR_EXPERIMENT_ID='01...' \
go run ./dev/scripts/seed-generation-attachments
```

`ENDEAVOR_BLOBS_URI` must match the running server (default
`file://./tmp/endeavor/blobs` from `.env.template`). Blob bytes are written
through the same content-addressed store the API uses, so thumbnails and
downloads work on the studio page.

Optional:

```sh
ENDEAVOR_ORIGIN='http://localhost:8000'
```

The script prints each generation ID and studio URL when it finishes.

The `(attachments only)` case omits `output_text` so the Model Output section
is hidden while the Attachments section still renders (`model_output.html`
gates text on `{{ if .OutputText }}`).
