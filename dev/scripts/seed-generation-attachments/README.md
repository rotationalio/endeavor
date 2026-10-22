# Generation attachment styling fixture

`seed-generation-attachments` inserts three generations on an existing experiment
for studio attachment partial styling (Prompt tab input attachments and Review
tab output attachments):

| Title suffix | Output text | Error | Input attachments | Output attachments |
|--------------|-------------|-------|-------------------|--------------------|
| `(with text)` | yes | no | image + PDF | all six |
| `(attachments only)` | no | no | image + PDF | all six |
| `(error)` | no | yes | none | none |

**Input** (Prompt tab) — a small multimodal pair:

| File | Content type | UI partial |
|------|--------------|------------|
| `input-seed-logo.png` | `image/png` | `attachment-image` (lazy thumbnail) |
| `input-seed-brief.pdf` | `application/pdf` | `attachment-file` |

**Output** (Review tab) — full mixed set for styling coverage:

| File | Content type | UI partial |
|------|--------------|------------|
| `seed-logo.png` | `image/png` | `attachment-image` (lazy thumbnail) |
| `seed-notes.txt` | `text/plain` | `attachment-file` |
| `seed-config.json` | `application/json` | `attachment-file` |
| `add-test-case.mp4` | `video/mp4` | `attachment-file` |
| `seed-sample.wav` | `audio/wav` | `attachment-file` |
| `seed-brief.pdf` | `application/pdf` | `attachment-file` |

Input copies use an `input-` name prefix so each generation can link the same
blob bytes as both input (`is_output=false`) and output (`is_output=true`)
without colliding on the `generation_media` primary key. The PNG still hits
`/v2/media/:id/thumbnail` on reveal, so Prompt-tab thumbnails work the same as
Review-tab ones.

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
gates text on `{{ if .OutputText }}`). Open the Prompt tab to review input
attachments in `rendered_prompt.html`.
