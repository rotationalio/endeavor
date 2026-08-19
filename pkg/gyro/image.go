package gyro

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"fmt"
	"log/slog"
	"strings"

	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/radish"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

const kindCompassImageGeneration = "gyro.compass.image"

// CompassImageGeneration generates an input image for a Compass image-modality
// test case and stores it as Media attached to the test case version.
type CompassImageGeneration struct {
	TestCaseVersionID ulid.ULID                    `json:"testcase"`
	CreatedBy         ulid.NullULID                `json:"created_by"`
	Request           compass.GenerateImageRequest `json:"request"`
}

func (e *CompassImageGeneration) Kind() string {
	return kindCompassImageGeneration
}

type ImageGenerator struct {
	radish.WorkerDefaults[*CompassImageGeneration]
}

func (w *ImageGenerator) Retry(info *radish.TaskInfo[*CompassImageGeneration]) *radish.Retry {
	if info.Attempts >= maxTaskAttempts {
		return &radish.Retry{Retry: false}
	}
	return nil
}

func (w *ImageGenerator) Do(ctx context.Context, info *radish.TaskInfo[*CompassImageGeneration]) (err error) {
	defer func() {
		if err == nil {
			return
		}
		attrs := []slog.Attr{slog.Any("err", err)}
		if info != nil && info.TaskMeta != nil {
			attrs = append(attrs, slog.Int64("task", info.ID), slog.Int("attempts", int(info.Attempts)))
		}
		rlog.ErrorAttrs(ctx, "compass image generation failed", attrs...)
	}()

	gyroMu.RLock()
	g := gyro
	gyroMu.RUnlock()

	if g == nil {
		return errors.ErrGyroNotInitialized
	}
	if g.imageTask == nil {
		return errors.ErrCompassImageTaskNotLoaded
	}
	if g.blobs == nil {
		return errors.ErrCompassImageBlobStore
	}

	if info == nil || info.Task == nil {
		return errors.New("compass image generation task is required")
	}

	if _, err = g.db.RetrieveTestCaseVersion(ctx, info.Task.TestCaseVersionID); err != nil {
		return err
	}

	var inputContext horizon.Context
	if inputContext, err = info.Task.Request.HorizonContext(); err != nil {
		return err
	}

	task := *g.imageTask
	var result *horizon.Result
	if result, err = g.Execute(ctx, &horizon.Input{Context: inputContext}, &task); err != nil {
		return err
	}

	return g.persistGeneratedImage(ctx, info.Task, result)
}

func (g *Gyro) persistGeneratedImage(ctx context.Context, job *CompassImageGeneration, result *horizon.Result) error {
	attachment := firstImageAttachment(result)
	if attachment == nil {
		return errors.ErrNoGeneratedImage
	}

	createdBy := job.CreatedBy
	if createdBy.Valid {
		if _, uerr := g.db.RetrieveUser(ctx, sql.Named("id", createdBy.ULID)); uerr != nil {
			createdBy = ulid.NullULID{}
		}
	}

	data, mimeType, err := decodeAttachmentData(attachment)
	if err != nil {
		return err
	}

	uri, err := g.blobs.Put(ctx, bytes.NewReader(data))
	if err != nil && !errors.Is(err, errors.ErrAlreadyExists) {
		return err
	}

	sum := sha256.Sum256(data)
	modelSlug := ""
	if result != nil {
		modelSlug = result.LLM.Slug
	}

	mediaRow := &models.Media{
		Name:        generatedImageName(job.Request.Name, attachment.Filename, mimeType),
		Description: sql.NullString{String: "Generated from Compass test case", Valid: true},
		URI:         uri,
		ContentType: mimeType,
		FileSize:    int64(len(data)),
		Checksum:    sum[:],
		GeneratedBy: sql.NullString{String: modelSlug, Valid: modelSlug != ""},
		CreatedBy:   createdBy,
	}

	return g.db.WithTx(ctx, &sql.TxOptions{ReadOnly: false}, func(tx *store.Txn) error {
		if _, terr := tx.CreateMedia(mediaRow); terr != nil {
			return terr
		}
		_, terr := tx.CreateTestCaseAttachment(&models.TestCaseAttachment{
			TestCaseVersionID: job.TestCaseVersionID,
			MediaID:           mediaRow.ID,
		})
		return terr
	})
}

func firstImageAttachment(result *horizon.Result) *horizon.Attachment {
	if result == nil {
		return nil
	}
	for _, attachment := range result.Attachments {
		if attachment != nil && attachment.MimeType.IsImage() {
			return attachment
		}
	}
	for _, attachment := range result.Attachments {
		if attachment != nil && strings.TrimSpace(attachment.URL) != "" {
			return attachment
		}
	}
	if content, ok := result.Output.(string); ok {
		if att := attachmentFromResultOutput(content); att != nil {
			return att
		}
	}
	return nil
}

func attachmentFromResultOutput(content string) *horizon.Attachment {
	idx := strings.Index(content, "data:image/")
	if idx < 0 {
		return nil
	}
	raw := content[idx:]
	if end := strings.IndexAny(raw, " \t\n\r\"')>`"); end > 0 {
		raw = raw[:end]
	}
	return &horizon.Attachment{URL: raw, MimeType: media.ImagePNG}
}

func decodeAttachmentData(attachment *horizon.Attachment) ([]byte, media.Type, error) {
	mimeType := attachment.MimeType
	raw := strings.TrimSpace(attachment.URL)
	if raw == "" {
		return nil, media.UnknownMediaType, errors.ErrNoGeneratedImage
	}

	payload := raw
	if strings.HasPrefix(raw, "data:") {
		header, data, ok := strings.Cut(strings.TrimPrefix(raw, "data:"), ",")
		if !ok {
			return nil, media.UnknownMediaType, fmt.Errorf("invalid image data URL")
		}
		mimePart, _, _ := strings.Cut(header, ";")
		if parsed, err := media.ParseMimeType(mimePart); err == nil && !parsed.IsUnknown() {
			mimeType = parsed
		}
		payload = data
	}

	decoded, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, media.UnknownMediaType, fmt.Errorf("could not decode generated image: %w", err)
	}
	if mimeType.IsUnknown() {
		mimeType = media.ImagePNG
	}
	return decoded, mimeType, nil
}

func generatedImageName(title, filename string, mimeType media.Type) string {
	if strings.TrimSpace(filename) != "" {
		return filename
	}
	base := strings.TrimSpace(title)
	if base == "" {
		base = "test-case-image"
	}
	ext := mimeType.Sub()
	switch ext {
	case "jpeg":
		ext = "jpg"
	case "svg+xml":
		ext = "svg"
	case "", "*":
		ext = "png"
	}
	return base + "." + ext
}

// EnqueueCompassImage schedules background image generation for a saved Compass
// test case. Callers should check [ImageGenerationReady] first.
func EnqueueCompassImage(ctx context.Context, job *CompassImageGeneration) error {
	if job == nil {
		return errors.New("compass image generation task is required")
	}
	if !ImageGenerationReady() {
		return errors.ErrCompassImageTaskNotLoaded
	}
	_, err := daikon.Enqueue(ctx, job)
	return err
}
