package postgres

import (
	"context"
	"database/sql"
	"log/slog"
	"slices"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//===========================================================================
// Generations Transaction Methods
//===========================================================================

const (
	listGenerationsSQL = "SELECT id, task_id, experiment_id, name, llm_slug, model_params, rendered_prompt, output, output_type, error, input_tokens, output_tokens, total_tokens, inference_start, latency, api_cost, energy_cost, scores, created, modified FROM generations_v1 WHERE experiment_id=$1"
)

func (t *Tx) ListGenerations(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.GenerationPage, err error) {
	span, spanEnd := t.Span("listGenerations", concatAttrs(teltrace.UlidAttrs("experiment.id", experimentID), ulidCursorAttrs(page))...)
	defer func() { spanEnd("listed generations", err) }()

	out = &models.GenerationPage{
		Generations: make([]*models.Generation, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listGenerationsSQL, experimentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		generation := &models.Generation{}
		if err = generation.ScanSummary(rows); err != nil {
			return nil, dbe(err)
		}
		out.Generations = append(out.Generations, generation)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("generations.count", len(out.Generations)))
	return out, nil
}

const (
	createGenerationSQL = "INSERT INTO generations_v1 (id, task_id, experiment_id, name, llm_slug, model_params, rendered_prompt, output, output_type, error, input_tokens, output_tokens, total_tokens, inference_start, latency, api_cost, energy_cost, scores, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)"
)

func (t *Tx) CreateGeneration(in *models.Generation) (err error) {
	span, spanEnd := t.Span("createGeneration", concatAttrs(teltrace.UlidAttrs("experiment.id", in.ExperimentID), teltrace.UlidAttrs("task.id", in.TaskID))...)
	defer func() { spanEnd("created generation", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(slices.Concat(
		teltrace.UlidAttrs("generation.id", in.ID),
		[]attribute.KeyValue{teltrace.EndeavorString("llm.slug", in.LLMSlug)},
	)...)

	if _, err = t.Exec(createGenerationSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		rlog.DebugAttrs(t.ctx, "could not refresh dashboard summary",
			slog.String("operation", "CreateGeneration"),
			slog.Any("err", err),
		)
	}

	return nil
}

const (
	retrieveGenerationSQL = `
	WITH current AS (
		SELECT run_id, created
		FROM experiment_run_tasks_v1
		WHERE generation_id = $1
	)
	SELECT g.*, prev.generation_id AS prev_id, next.generation_id AS next_id
	FROM generations_v1 g
	JOIN experiment_run_tasks_v1 t ON t.generation_id = g.id
	LEFT JOIN (
		SELECT generation_id
		FROM experiment_run_tasks_v1
		WHERE run_id = (SELECT run_id FROM current)
			AND created < (SELECT created FROM current)
		ORDER BY created DESC
		LIMIT 1
	) prev ON TRUE
	LEFT JOIN (
		SELECT generation_id
		FROM experiment_run_tasks_v1
		WHERE run_id = (SELECT run_id FROM current)
			AND created > (SELECT created FROM current)
		ORDER BY created ASC
		LIMIT 1
	) next ON TRUE
	WHERE g.id = $1
	`
)

func (t *Tx) RetrieveGeneration(generationID ulid.ULID) (out *models.Generation, err error) {
	span, spanEnd := t.Span("retrieveGeneration", teltrace.UlidAttrs("generation.id", generationID)...)
	defer func() { spanEnd("retrieved generation", err) }()

	out = &models.Generation{}
	if err = out.Scan(t.QueryRow(retrieveGenerationSQL, generationID)); err != nil {
		return nil, dbe(err)
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("experiment.id", out.ExperimentID), teltrace.UlidAttrs("task.id", out.TaskID))...)
	return out, nil
}

const (
	updateGenerationsSQL = "UPDATE generations_v1 SET task_id=$1, experiment_id=$2, name=$3, llm_slug=$4, model_params=$5, rendered_prompt=$6, output=$7, output_type=$8, error=$9, input_tokens=$10, output_tokens=$11, total_tokens=$12, inference_start=$13, latency=$14, api_cost=$15, energy_cost=$16, scores=$17, modified=$18 WHERE id=$19"
)

func (t *Tx) UpdateGeneration(in *models.Generation) (err error) {
	_, spanEnd := t.Span("updateGeneration", concatAttrs(teltrace.UlidAttrs("generation.id", in.ID), teltrace.UlidAttrs("experiment.id", in.ExperimentID))...)
	defer func() { spanEnd("updated generation", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateGenerationsSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		rlog.DebugAttrs(t.ctx, "could not refresh dashboard summary",
			slog.String("operation", "UpdateGeneration"),
			slog.Any("err", err),
		)
	}

	return nil
}

const (
	deleteGenerationSQL = "DELETE FROM generations_v1 WHERE id=$1"
)

func (t *Tx) DeleteGeneration(generationID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteGeneration", teltrace.UlidAttrs("generation.id", generationID)...)
	defer func() { spanEnd("deleted generation", err) }()

	if generationID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteGenerationSQL, generationID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	// Delete all comments associated with the generation
	if err = t.DeleteAllComments(generationID, enum.ContentTypeGeneration); err != nil {
		return err
	}

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		rlog.DebugAttrs(t.ctx, "could not refresh dashboard summary",
			slog.String("operation", "DeleteGeneration"),
			slog.Any("err", err),
		)
	}

	return nil
}

//===========================================================================
// Generations Store Methods
//===========================================================================

func (s *Store) ListGenerations(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.GenerationPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListGenerations(experimentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateGeneration(ctx context.Context, in *models.Generation) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateGeneration(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveGeneration(ctx context.Context, generationID ulid.ULID) (out *models.Generation, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveGeneration(generationID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateGeneration(ctx context.Context, in *models.Generation) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateGeneration(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteGeneration(ctx context.Context, generationID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteGeneration(generationID); err != nil {
		return err
	}

	return tx.Commit()
}
