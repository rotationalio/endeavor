// Command seed-generation-attachments creates generations with mixed media
// input and output attachments for studio attachment styling (Prompt + Review).
//
// Usage:
//
//	set -a && source .env && set +a
//	ENDEAVOR_EXPERIMENT_ID='01H...' \
//	go run ./dev/scripts/seed-generation-attachments
//
// Optional:
//
//	ENDEAVOR_BLOBS_URI='file://./tmp/endeavor/blobs'  # must match the running server
//	ENDEAVOR_ORIGIN='http://localhost:8000'
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/errors"
	hmedia "go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const titlePrefix = "Dev Seed Generation Attachments"

const (
	titleWithText        = titlePrefix + " (with text)"
	titleAttachmentsOnly = titlePrefix + " (attachments only)"
	titleError           = titlePrefix + " (error)"
)

type mediaFixture struct {
	name, contentType string
	data              []byte
}

type seedCase struct {
	title          string
	outputText     string
	errMsg         string
	inputFixtures  []mediaFixture
	outputFixtures []mediaFixture
}

func main() {
	dsn := mustEnv("ENDEAVOR_DATABASE_URL")
	expID := mustParseULID(mustEnv("ENDEAVOR_EXPERIMENT_ID"))
	blobsURI := os.Getenv("ENDEAVOR_BLOBS_URI")
	if blobsURI == "" {
		blobsURI = "file://./tmp/endeavor/blobs"
	}

	root := repoRoot()
	// Output keeps the full mixed set for Review-tab styling. Input stays small
	// (image + one file) so the Prompt tab looks like a typical multimodal case.
	// Distinct input- names avoid generation_media PK collisions with output.
	outputFixtures := allMediaFixtures(root)
	inputFixtures := renameFixtures(inputMediaFixtures(root), "input-")
	cases := []seedCase{
		{
			title:          titleWithText,
			outputText:     "Synthetic generation with image, text, JSON, video, audio, and PDF attachments.",
			inputFixtures:  inputFixtures,
			outputFixtures: outputFixtures,
		},
		{
			title:          titleAttachmentsOnly,
			inputFixtures:  inputFixtures,
			outputFixtures: outputFixtures,
		},
		{
			title:  titleError,
			errMsg: "seeded failure for attachment styling",
		},
	}

	st, err := store.Open(dsn)
	if err != nil {
		fatal(err)
	}
	defer st.Close()

	blobStore, err := blobs.Open(blobs.Config{URI: blobsURI})
	if err != nil {
		fatal(err)
	}
	defer blobStore.Close()

	ctx := context.Background()
	if _, err := st.RetrieveExperiment(ctx, expID); err != nil {
		fatal(fmt.Errorf("experiment %s: %w", expID, err))
	}

	if err := clearPriorSeed(ctx, st, expID); err != nil {
		fatal(err)
	}

	base := os.Getenv("ENDEAVOR_ORIGIN")
	if base == "" {
		base = "http://localhost:8000"
	}

	fmt.Println("Seeded generations with attachments:")
	fmt.Printf("  experiment: %s\n", expID)

	for _, seed := range cases {
		gen, err := seedGeneration(ctx, st, blobStore, expID, seed)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("  %s\n", gen.ID)
		fmt.Printf("    title:              %s\n", seed.title)
		fmt.Printf("    input attachments:  %d\n", len(seed.inputFixtures))
		fmt.Printf("    output attachments: %d\n", len(seed.outputFixtures))
		fmt.Printf("    studio:             %s/generations/%s\n", base, gen.ID)
	}
	fmt.Printf("  api list:    %s/v2/generations?experiment_id=%s\n", base, expID)
}

func inputMediaFixtures(root string) []mediaFixture {
	return []mediaFixture{
		{
			name:        "seed-logo.png",
			contentType: "image/png",
			data:        mustRead(filepath.Join(root, "pkg/images/testdata/logo.png")),
		},
		{
			name:        "seed-brief.pdf",
			contentType: "application/pdf",
			data:        minimalPDF(),
		},
	}
}

func allMediaFixtures(root string) []mediaFixture {
	return []mediaFixture{
		{
			name:        "seed-logo.png",
			contentType: "image/png",
			data:        mustRead(filepath.Join(root, "pkg/images/testdata/logo.png")),
		},
		{
			name:        "seed-notes.txt",
			contentType: "text/plain",
			data:        []byte("Plain-text attachment for styling.\n"),
		},
		{
			name:        "seed-config.json",
			contentType: "application/json",
			data:        []byte(`{"seed":true,"lane":"attachments"}`),
		},
		{
			name:        "add-test-case.mp4",
			contentType: "video/mp4",
			data:        mustRead(filepath.Join(root, "dev/cdn/videos/docs/test_cases/add-test-case.mp4")),
		},
		{
			name:        "seed-sample.wav",
			contentType: "audio/wav",
			data:        minimalWAV(),
		},
		{
			name:        "seed-brief.pdf",
			contentType: "application/pdf",
			data:        minimalPDF(),
		},
	}
}

func renameFixtures(fixtures []mediaFixture, prefix string) []mediaFixture {
	out := make([]mediaFixture, len(fixtures))
	for i, fx := range fixtures {
		out[i] = mediaFixture{
			name:        prefix + fx.name,
			contentType: fx.contentType,
			data:        fx.data,
		}
	}
	return out
}

func seedGeneration(ctx context.Context, st *store.Store, blobStore blobs.Store, expID ulid.ULID, seed seedCase) (*models.Generation, error) {
	inputModality := modality.Text
	if len(seed.inputFixtures) > 0 {
		inputModality |= modality.Image | modality.Document
	}
	outputModality := modality.Text
	if len(seed.outputFixtures) > 0 {
		outputModality |= modality.Image | modality.Video | modality.Audio | modality.Document
	}

	gen := &models.Generation{
		ExperimentID:   ulid.NullULID{ULID: expID, Valid: true},
		Title:          sql.NullString{String: seed.title, Valid: true},
		InputModality:  inputModality.NullModality(),
		OutputModality: outputModality.NullModality(),
		Context: fields.NullJSONB{
			JSONB: fields.JSONB(`{"seed":true,"source":"seed-generation-attachments"}`),
			Valid: true,
		},
		Started: fields.TimeNow(),
		Prompt: fields.NullJSONB{
			JSONB: []byte(`[{"role":"user","content":"Show me mixed input and output attachments."}]`),
			Valid: true,
		},
	}
	if seed.outputText != "" {
		gen.OutputText = sql.NullString{String: seed.outputText, Valid: true}
	}
	if seed.errMsg != "" {
		gen.Error = sql.NullString{String: seed.errMsg, Valid: true}
	}

	if err := st.CreateGeneration(ctx, gen); err != nil {
		return nil, err
	}

	if err := attachFixtures(ctx, st, blobStore, gen.ID, seed.inputFixtures, false); err != nil {
		return nil, err
	}
	if err := attachFixtures(ctx, st, blobStore, gen.ID, seed.outputFixtures, true); err != nil {
		return nil, err
	}

	return gen, nil
}

func attachFixtures(ctx context.Context, st *store.Store, blobStore blobs.Store, generationID ulid.ULID, fixtures []mediaFixture, isOutput bool) error {
	for _, fx := range fixtures {
		media, err := findOrCreateMedia(ctx, st, blobStore, fx.name, fx.contentType, fx.data)
		if err != nil {
			return err
		}
		if err := st.CreateGenerationMedia(ctx, &models.GenerationMedia{
			GenerationID: generationID,
			MediaID:      media.ID,
			IsOutput:     isOutput,
		}); err != nil {
			return err
		}
	}
	return nil
}

func findOrCreateMedia(ctx context.Context, st *store.Store, blobStore blobs.Store, name, contentType string, data []byte) (*models.Media, error) {
	sum := sha256.Sum256(data)
	if existing, ok, err := lookupMediaByChecksumAndName(ctx, st, sum[:], name); err != nil {
		return nil, err
	} else if ok {
		return existing, nil
	}

	ct := hmedia.Type(contentType)
	if ct == "" {
		ct = hmedia.DetectType(data)
	}

	uri, err := blobStore.Put(ctx, bytes.NewReader(data))
	if err != nil && !errors.Is(err, errors.ErrAlreadyExists) {
		return nil, err
	}

	media := &models.Media{
		Name:        name,
		URI:         uri,
		ContentType: ct,
		Modality:    ct.Modality(),
		FileSize:    int64(len(data)),
		Checksum:    sum[:],
	}
	if err := st.CreateMedia(ctx, media); err != nil {
		return nil, err
	}
	return media, nil
}

func lookupMediaByChecksumAndName(ctx context.Context, st *store.Store, checksum []byte, name string) (*models.Media, bool, error) {
	rows, err := st.ListMedia(ctx, filter.Where("checksum", filter.Eq, checksum).And("name", filter.Eq, name))
	if err != nil {
		return nil, false, err
	}
	if len(rows) == 0 {
		return nil, false, nil
	}
	return rows[0], true, nil
}

func clearPriorSeed(ctx context.Context, st *store.Store, expID ulid.ULID) error {
	gens, err := st.ListGenerations(ctx, filter.Where("experiment_id", tidal.Eq, expID).And("title", tidal.Like, titlePrefix+"%"))
	if err != nil {
		return err
	}
	for _, g := range gens {
		if !strings.HasPrefix(g.Title.String, titlePrefix) {
			continue
		}
		if err := st.DeleteGeneration(ctx, g.ID); err != nil {
			return err
		}
	}
	return nil
}

// minimalWAV returns a tiny valid WAV file for blob storage and download testing.
func minimalWAV() []byte {
	const sampleRate = 8000
	data := make([]byte, 44)
	copy(data[0:], "RIFF")
	binary.LittleEndian.PutUint32(data[4:], 36)
	copy(data[8:], "WAVE")
	copy(data[12:], "fmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], sampleRate)
	binary.LittleEndian.PutUint32(data[28:], sampleRate)
	binary.LittleEndian.PutUint16(data[32:], 1)
	binary.LittleEndian.PutUint16(data[34:], 8)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], 0)
	return data
}

func minimalPDF() []byte {
	return []byte(`%PDF-1.0
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/MediaBox[0 0 3 3]>>endobj
trailer<</Size 4/Root 1 0 R>>
%%EOF`)
}

func repoRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		fatal(err)
	}
	for dir := wd; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	fatal("could not find repository root (go.mod)")
	return ""
}

func mustRead(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		fatal(err)
	}
	return data
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fatal(fmt.Sprintf("%s is required", key))
	}
	return v
}

func mustParseULID(s string) ulid.ULID {
	id, err := ulid.Parse(s)
	if err != nil {
		fatal(fmt.Errorf("invalid ULID %q: %w", s, err))
	}
	return id
}

func fatal(v any) {
	fmt.Fprintln(os.Stderr, v)
	os.Exit(1)
}
