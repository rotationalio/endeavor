package gyro

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// persistGeneration returns a generation only after its transaction commits,
// including when the subsequent accounting transaction fails. The returned
// error includes execErr and any persistence/accounting failure.
func (g *Gyro) persistGeneration(ctx context.Context, generation *models.Generation, result *task.Output, execErr error, providerID, modelID ulid.ULID) (persisted *models.Generation, err error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.persist_generation", trace.WithAttributes(
		attrs.ULID(resource.Release, generation.ReleaseID.ULID),
		attrs.ULID(resource.Experiment, generation.ExperimentID.ULID),
	))
	defer func() {
		spanEnd("generation persistence completed", err)
		if err != nil {
			err = &finalizationError{err}
		}
		err = errors.Join(execErr, err)
	}()

	if execErr != nil {
		generation.Error = sql.NullString{String: execErr.Error(), Valid: true}
	}
	if result == nil {
		result = &task.Output{}
	}
	if generation.OutputText, err = outputText(result.Output); err != nil {
		return nil, err
	}
	if result.Model.Slug != "" {
		if err = generation.Model.MarshalFrom(result.Model); err != nil {
			return nil, err
		}
	}

	if err = generation.Prompt.MarshalFrom(result.Messages()); err != nil {
		return nil, err
	}

	latency := result.Latency()
	generation.Started = fields.Time(result.Started)
	generation.Latency = sql.NullInt64{Int64: int64(latency), Valid: latency > 0}

	// TODO: retrieve generation.TokenUsage JSONB from the result if available.
	generation.Invocations = sql.NullInt64{Int64: int64(result.Usage.Invocations), Valid: true}
	generation.ToolCalls = sql.NullInt64{Int64: int64(result.Usage.ToolCalls), Valid: true}
	generation.InputTokens = sql.NullInt64{Int64: int64(result.Usage.InputTokens), Valid: result.Usage.InputTokens > 0}
	generation.OutputTokens = sql.NullInt64{Int64: int64(result.Usage.OutputTokens), Valid: result.Usage.OutputTokens > 0}
	generation.TotalTokens = sql.NullInt64{Int64: int64(result.Usage.TotalTokens), Valid: result.Usage.TotalTokens > 0}

	// TODO: retrieve generation.EnergyUsage JSONB from the result if available.
	generation.APICost = sql.NullFloat64{Float64: result.Usage.APICost, Valid: result.Usage.APICost > 0}
	generation.EnergyCost = sql.NullFloat64{Float64: result.Usage.EnergyCost, Valid: result.Usage.EnergyCost > 0}

	if err = g.db.WithTx(ctx, &sql.TxOptions{ReadOnly: false}, func(tx *store.Txn) (err error) {
		if _, err = tx.CreateGeneration(generation); err != nil {
			return err
		}

		// Link the original input media to this generation. These media rows
		// already exist on the test case version, so do not copy their blobs or
		// create new media records here.
		for _, media := range generation.InputAttachments {
			if media == nil {
				continue
			}
			row := &models.GenerationMedia{
				GenerationID: generation.ID,
				MediaID:      media.ID,
				IsOutput:     false,
				Created:      generation.Created,
			}
			if _, err = tx.CreateGenerationMedia(row); err != nil {
				return err
			}
		}

		// Create media objects for each output attachment.
		for _, attachment := range result.Attachments {
			var media *models.Media
			if media, err = g.createMedia(ctx, attachment); err != nil {
				return err
			}
			media.GeneratedBy = sql.NullString{String: result.Model.Slug, Valid: true}
			if _, err = tx.CreateMedia(media); err != nil {
				return err
			}

			// Create the generation media relation.
			row := &models.GenerationMedia{
				GenerationID: generation.ID,
				MediaID:      media.ID,
				IsOutput:     true,
				Created:      fields.Time(result.Finished),
			}
			if _, err = tx.CreateGenerationMedia(row); err != nil {
				return err
			}
		}

		return err
	}); err != nil {
		// CreateGeneration may assign an ID before the transaction fails.
		generation.ID = ulid.Zero
		return nil, fmt.Errorf("persist generation: %w", err)
	}

	var providerRef, modelRef string
	if !providerID.IsZero() {
		providerRef = providerID.String()
	}
	if !modelID.IsZero() {
		modelRef = modelID.String()
	} else if providerRef != "" {
		modelRef = result.Model.Slug
	}
	usageCtx, _, usageEnd := teltrace.StartSpan(ctx, tracer, "gyro.record_usage")
	err = g.db.RecordUsage(usageCtx, generation, providerRef, modelRef)
	usageEnd("generation usage recorded", err)
	if err != nil {
		return generation, fmt.Errorf("record generation usage: %w", err)
	}
	return generation, nil
}

// outputText converts a Horizon result into the text stored on a generation.
// Structured JSON results are represented by horizon as json.RawMessage, while
// plain text results are represented as strings.
func outputText(output any) (sql.NullString, error) {
	if output == nil {
		return sql.NullString{}, nil
	}

	switch output := output.(type) {
	case string:
		return sql.NullString{String: output, Valid: true}, nil
	case json.RawMessage:
		return sql.NullString{String: string(output), Valid: true}, nil
	case []byte:
		return sql.NullString{String: string(output), Valid: true}, nil
	default:
		data, err := json.Marshal(output)
		if err != nil {
			return sql.NullString{}, err
		}
		return sql.NullString{String: string(data), Valid: true}, nil
	}
}
