package gyro

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/x/mime"

	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/attachments"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// A finalizationError means retrying the entire execution could repeat completed
// inference. Workers stop automatic retries and leave the error for reconciliation.
type finalizationError struct{ error }

// Unwrap returns the persistence or accounting failure.
func (e *finalizationError) Unwrap() error { return e.error }

// runnerFactory creates a fresh runner for each Horizon handler request.
type runnerFactory struct {
	gyro *Gyro
}

var _ horizon.RunnerFactory = (*runnerFactory)(nil)

// NewRunner creates an unresolved runner.
func (f *runnerFactory) NewRunner(context.Context) (task.Runner, error) {
	return &Runner{gyro: f.gyro, kind: execution.Unresolved}, nil
}

// newExperimentRunner constructs a runner with trusted experiment attribution.
func newExperimentRunner(g *Gyro, generation *models.Generation, modelID ulid.ULID) *Runner {
	return &Runner{
		gyro:       g,
		kind:       execution.Experiment,
		generation: generation,
		modelID:    modelID,
	}
}

// Runner owns the execution-local state and finalization policy for one Horizon run.
type Runner struct {
	gyro         *Gyro
	kind         execution.Kind
	providerID   ulid.ULID
	modelID      ulid.ULID
	generation   *models.Generation
	persisted    *models.Generation
	toolSet      mcp.ToolSet
	capabilities *capabilitySet
}

var (
	_ horizon.Runner              = (*Runner)(nil)
	_ horizon.ContextProcessor    = (*Runner)(nil)
	_ horizon.AttachmentProcessor = (*Runner)(nil)
	_ horizon.CapabilityRunner    = (*Runner)(nil)
)

// Store and preprocess the context before rendering the prompts.
func (r *Runner) ProcessContext(context prompts.Context) (_ prompts.Context, err error) {
	if r.generation != nil {
		err = r.generation.Context.MarshalFrom(context)
	}
	if err != nil {
		return nil, err
	}
	return context, nil
}

// Process an attachment and add it to the generation.
func (r *Runner) ProcessAttachment(ctx context.Context, attachment *attachments.Attachment) (_ *attachments.Attachment, err error) {
	var media *models.Media

	if r.generation == nil {
		return attachment, nil
	}

	if attachment.ID.IsZero() {
		// Ensure attachment data is available.
		if err = attachment.Download(ctx); err != nil {
			return nil, err
		}

		// Create the media record from the attachment.
		media = &models.Media{
			Name:     attachment.Filename,
			FileSize: int64(len(attachment.Data)),
		}

		if media.ContentType, err = mime.ParseMimeType(attachment.ContentType); err != nil {
			return nil, err
		}
		media.Modality = modality.FromMimeType(media.ContentType)

		h := sha256.New()
		stream := io.TeeReader(bytes.NewReader(attachment.Data), h)
		if media.URI, err = r.gyro.blobs.Put(ctx, stream); err != nil && !errors.Is(err, errors.ErrAlreadyExists) {
			return nil, err
		}
		media.Checksum = h.Sum(nil)

		// Save the media record to the database.
		if err = r.gyro.db.CreateMedia(ctx, media); err != nil {
			return nil, err
		}
		attachment.ID = media.ID
	} else {
		if media, err = r.gyro.db.RetrieveMedia(ctx, attachment.ID); err != nil {
			return nil, err
		}
	}

	// Add the processed attachment to the generation.
	r.generation.InputAttachments = append(r.generation.InputAttachments, media)

	return attachment, nil
}
