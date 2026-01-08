package postgres

import (
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Generations Transaction Methods
//===========================================================================

const (
	listGenerationsSQL = "SELECT id, task_id, experiment_id, name, llm_slug, model_params, rendered_prompt, output, output_type, error, input_tokens, output_tokens, total_tokens, inference_start, latency, api_cost, energy_cost, scores, created, modified FROM generations WHERE experiment_id=$1"
)

func (t *Tx) ListGenerations(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.GenerationPage, err error) {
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

	return out, nil
}

const (
	createGenerationSQL = "INSERT INTO generations (id, task_id, experiment_id, name, llm_slug, model_params, rendered_prompt, output, output_type, error, input_tokens, output_tokens, total_tokens, inference_start, latency, api_cost, energy_cost, scores, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)"
)

func (t *Tx) CreateGeneration(in *models.Generation) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createGenerationSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		log.Debug().Err(err).Str("operation", "CreateGeneration").Msg("could not refresh dashboard summary")
	}

	return nil
}

const (
	retrieveGenerationSQL = `
	WITH current AS (
		SELECT run_id, created
		FROM experiment_run_tasks
		WHERE generation_id = $1
	)
	SELECT g.*, prev.generation_id AS prev_id, next.generation_id AS next_id
	FROM generations g
	JOIN experiment_run_tasks t ON t.generation_id = g.id
	LEFT JOIN (
		SELECT generation_id
		FROM experiment_run_tasks
		WHERE run_id = (SELECT run_id FROM current)
			AND created < (SELECT created FROM current)
		ORDER BY created DESC
		LIMIT 1
	) prev ON TRUE
	LEFT JOIN (
		SELECT generation_id
		FROM experiment_run_tasks
		WHERE run_id = (SELECT run_id FROM current)
			AND created > (SELECT created FROM current)
		ORDER BY created ASC
		LIMIT 1
	) next ON TRUE
	WHERE g.id = $1
	`
)

func (t *Tx) RetrieveGeneration(generationID ulid.ULID) (out *models.Generation, err error) {
	out = &models.Generation{}
	if err = out.Scan(t.QueryRow(retrieveGenerationSQL, generationID)); err != nil {
		return nil, dbe(err)
	}
	return out, nil
}

const (
	updateGenerationsSQL = "UPDATE generations SET task_id=$1, experiment_id=$2, name=$3, llm_slug=$4, model_params=$5, rendered_prompt=$6, output=$7, output_type=$8, error=$9, input_tokens=$10, output_tokens=$11, total_tokens=$12, inference_start=$13, latency=$14, api_cost=$15, energy_cost=$16, scores=$17, modified=$18 WHERE id=$19"
)

func (t *Tx) UpdateGeneration(in *models.Generation) (err error) {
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
		log.Debug().Err(err).Str("operation", "UpdateGeneration").Msg("could not refresh dashboard summary")
	}

	return nil
}

const (
	deleteGenerationSQL = "DELETE FROM generations WHERE id=$1"
)

func (t *Tx) DeleteGeneration(generationID ulid.ULID) (err error) {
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

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		log.Debug().Err(err).Str("operation", "DeleteGeneration").Msg("could not refresh dashboard summary")
	}

	return nil
}

//===========================================================================
// Generation Comments Transaction Methods
//===========================================================================

const (
	listGenerationCommentsSQL = "SELECT id, user_id, content, created, modified FROM generation_comments WHERE generation_id=$1"
)

func (t *Tx) ListGenerationComments(generationID ulid.ULID, page *models.ULIDCursor) (out *models.CommentPage, err error) {
	out = &models.CommentPage{
		Comments: make([]*models.Comment, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listGenerationCommentsSQL, generationID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		comment := &models.Comment{}
		if err = comment.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Comments = append(out.Comments, comment)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	retrieveGenerationCommentSQL = "SELECT id, user_id, content, created, modified FROM generation_comments WHERE id=$1"
)

func (t *Tx) RetrieveGenerationComment(commentID ulid.ULID) (out *models.Comment, err error) {
	out = &models.Comment{}
	if err = out.Scan(t.QueryRow(retrieveGenerationCommentSQL, commentID)); err != nil {
		return nil, dbe(err)
	}
	return out, nil
}

const (
	createGenerationCommentSQL = "INSERT INTO generation_comments (id, generation_id, user_id, content, created, modified) VALUES ($2, $1, $3, $4, $5, $6)"
)

func (t *Tx) CreateGenerationComment(generationID ulid.ULID, comment *models.Comment) (err error) {
	if !comment.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if generationID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = comment.Prepare(); err != nil {
		return err
	}

	params := append([]any{generationID}, comment.Params()...)
	if _, err = t.Exec(createGenerationCommentSQL, params...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	updateGenerationCommentSQL = "UPDATE generation_comments SET user_id=$1, content=$2, modified=$3 WHERE id=$4 AND generation_id=$5"
)

func (t *Tx) UpdateGenerationComment(generationID ulid.ULID, comment *models.Comment) (err error) {
	if generationID.IsZero() {
		return errors.ErrMissingID
	}

	if comment.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = comment.Prepare(); err != nil {
		return err
	}

	params := append(comment.UpdateParams(), generationID)

	var result sql.Result
	if result, err = t.Exec(updateGenerationCommentSQL, params...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteGenerationCommentSQL = "DELETE FROM generation_comments WHERE id=$1 AND generation_id=$2"
)

func (t *Tx) DeleteGenerationComment(generationID, commentID ulid.ULID) (err error) {
	if generationID.IsZero() {
		return errors.ErrMissingID
	}

	if commentID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteGenerationCommentSQL, commentID, generationID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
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

//===========================================================================
// Generation Comments Store Methods
//===========================================================================

func (s *Store) ListGenerationComments(ctx context.Context, generationID ulid.ULID, page *models.ULIDCursor) (out *models.CommentPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListGenerationComments(generationID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) RetrieveGenerationComment(ctx context.Context, commentID ulid.ULID) (out *models.Comment, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveGenerationComment(commentID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateGenerationComment(generationID, comment); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) UpdateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateGenerationComment(generationID, comment); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteGenerationComment(ctx context.Context, generationID, commentID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteGenerationComment(generationID, commentID); err != nil {
		return err
	}

	return tx.Commit()
}
