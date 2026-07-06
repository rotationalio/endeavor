package postgres

import (
	"context"
	"database/sql"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Feedback Transaction methods
//===========================================================================

const (
	listFeedbackSQL = "SELECT id, generation_id, user_id, experiment_id, testcase_id, review_id, run_id, scores, created, modified FROM feedback_v1 WHERE experiment_id=$1"
)

func (t *Tx) ListFeedback(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.FeedbackPage, err error) {
	span, spanEnd := t.Span("listFeedback", concatAttrs(teltrace.UlidAttrs("experiment.id", experimentID), ulidCursorAttrs(page))...)
	defer func() { spanEnd("listed feedback", err) }()

	// TODO: handle pagination
	out = &models.FeedbackPage{
		Feedback: make([]*models.Feedback, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listFeedbackSQL, experimentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		feedback := &models.Feedback{}
		if err = feedback.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Feedback = append(out.Feedback, feedback)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("feedback.count", len(out.Feedback)))
	return out, nil
}

const (
	listEvaluationsSQL = `
	SELECT
		f.id, f.generation_id, f.user_id, f.experiment_id, f.testcase_id, f.scores, f.created, f.modified,
		u.id, u.name, u.email, u.avatar,
		g.name
	FROM feedback_v1 f
	JOIN generations_v1 g ON g.id = f.generation_id
	LEFT JOIN users_v1 u ON u.id = f.user_id
	WHERE f.experiment_id=$1
	ORDER BY g.created, g.name, u.name
	`
	listEvaluationsCommentsSQL = `
	SELECT
		c.id, c.object_id, c.object_type, c.user_id, c.content, c.reply_to, c.created, c.modified,
		u.id, u.name, u.email, u.avatar
	FROM comments_v1 c
	JOIN generations_v1 g ON g.id = c.object_id
	LEFT JOIN users_v1 u ON u.id = c.user_id
	WHERE g.experiment_id=$1 AND c.object_type=$2
	ORDER BY c.created ASC
	`
)

func (t *Tx) ListEvaluations(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.FeedbackPage, err error) {
	span, spanEnd := t.Span("listEvaluations", concatAttrs(teltrace.UlidAttrs("experiment.id", experimentID), ulidCursorAttrs(page))...)
	defer func() { spanEnd("listed evaluations", err) }()

	type feedbackKey struct {
		generationID ulid.ULID
		userID       ulid.ULID
	}

	// TODO: handle pagination
	out = &models.FeedbackPage{
		Feedback: make([]*models.Feedback, 0),
	}

	// Keep feedback keyed by generation and reviewer so comments can be matched to the correct row.
	feedback := make(map[feedbackKey]*models.Feedback)

	var rows *sql.Rows
	if rows, err = t.Query(listEvaluationsSQL, experimentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		item := &models.Feedback{}
		if err = item.ScanExperimentSummary(rows); err != nil {
			return nil, dbe(err)
		}
		item.SetComments(make([]*models.Comment, 0))
		feedback[feedbackKey{generationID: item.GenerationID, userID: item.UserID}] = item
		out.Feedback = append(out.Feedback, item)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	if rows, err = t.Query(listEvaluationsCommentsSQL, experimentID, enum.ContentTypeGeneration); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		comment := &models.Comment{}
		if err = comment.Scan(rows); err != nil {
			return nil, dbe(err)
		}

		// Attach comments to the matching reviewer feedback using generation ID and user ID.
		key := feedbackKey{generationID: comment.ObjectID, userID: comment.UserID}
		if item, ok := feedback[key]; ok {
			comments, _ := item.Comments()
			item.SetComments(append(comments, comment))
		}
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("feedback.count", len(out.Feedback)))
	return out, nil
}

const (
	createFeedbackSQL = "INSERT INTO feedback_v1 (id, generation_id, user_id, experiment_id, testcase_id, review_id, run_id, scores, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)"
)

func (t *Tx) CreateFeedback(in *models.Feedback) (err error) {
	attrs := concatAttrs(teltrace.UlidAttrs("generation.id", in.GenerationID), teltrace.UlidAttrs("user.id", in.UserID))
	if in.ExperimentID.Valid {
		attrs = concatAttrs(attrs, teltrace.UlidAttrs("experiment.id", in.ExperimentID.ULID))
	}
	span, spanEnd := t.Span("createFeedback", attrs...)
	defer func() { spanEnd("created feedback", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	post := concatAttrs(teltrace.UlidAttrs("feedback.id", in.ID), teltrace.UlidAttrs("generation.id", in.GenerationID), teltrace.UlidAttrs("user.id", in.UserID))
	if in.ExperimentID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("experiment.id", in.ExperimentID.ULID))
	}
	if in.TestCaseID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("testcase.id", in.TestCaseID.ULID))
	}
	if in.ReviewID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("review.id", in.ReviewID.ULID))
	}
	if in.RunID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("run.id", in.RunID.ULID))
	}
	span.SetAttributes(post...)

	if _, err = t.Exec(createFeedbackSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveFeedbackSQL = "SELECT * FROM feedback_v1 WHERE id=$1"
)

func (t *Tx) RetrieveFeedback(feedbackID ulid.ULID) (out *models.Feedback, err error) {
	span, spanEnd := t.Span("retrieveFeedback", teltrace.UlidAttrs("feedback.id", feedbackID)...)
	defer func() { spanEnd("retrieved feedback", err) }()

	out = &models.Feedback{}
	if err = out.Scan(t.QueryRow(retrieveFeedbackSQL, feedbackID)); err != nil {
		return nil, dbe(err)
	}
	post := concatAttrs(teltrace.UlidAttrs("feedback.id", out.ID), teltrace.UlidAttrs("generation.id", out.GenerationID), teltrace.UlidAttrs("user.id", out.UserID))
	if out.ExperimentID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("experiment.id", out.ExperimentID.ULID))
	}
	if out.TestCaseID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("testcase.id", out.TestCaseID.ULID))
	}
	if out.ReviewID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("review.id", out.ReviewID.ULID))
	}
	if out.RunID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("run.id", out.RunID.ULID))
	}
	span.SetAttributes(post...)
	return out, nil
}

const (
	generationFeedbackSQL = "SELECT * FROM feedback_v1 WHERE generation_id=$1 AND user_id=$2"
)

func (t *Tx) GenerationFeedback(generationID, userID ulid.ULID) (out *models.Feedback, err error) {
	span, spanEnd := t.Span("generationFeedback", concatAttrs(teltrace.UlidAttrs("generation.id", generationID), teltrace.UlidAttrs("user.id", userID))...)
	defer func() { spanEnd("loaded generation feedback", err) }()

	out = &models.Feedback{}
	if err = out.Scan(t.QueryRow(generationFeedbackSQL, generationID, userID)); err != nil {
		return nil, dbe(err)
	}
	post := concatAttrs(teltrace.UlidAttrs("feedback.id", out.ID), teltrace.UlidAttrs("generation.id", out.GenerationID), teltrace.UlidAttrs("user.id", out.UserID))
	if out.ExperimentID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("experiment.id", out.ExperimentID.ULID))
	}
	span.SetAttributes(post...)
	return out, nil
}

const (
	updateFeedbackSQL = "UPDATE feedback_v1 SET scores=$1, modified=$2 WHERE id=$3"
)

func (t *Tx) UpdateFeedback(in *models.Feedback) (err error) {
	_, spanEnd := t.Span("updateFeedback", teltrace.UlidAttrs("feedback.id", in.ID)...)
	defer func() { spanEnd("updated feedback", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateFeedbackSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteFeedbackSQL = "DELETE FROM feedback_v1 WHERE id=$1"
)

func (t *Tx) DeleteFeedback(feedbackID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteFeedback", teltrace.UlidAttrs("feedback.id", feedbackID)...)
	defer func() { spanEnd("deleted feedback", err) }()

	if feedbackID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteFeedbackSQL, feedbackID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	listEvaluationsSummarySQL = `
	WITH score_rows AS (
		SELECT
			f.generation_id,
			s.key AS metric_id,
			s.value::numeric AS score
		FROM feedback_v1 f
		CROSS JOIN LATERAL jsonb_each_text(f.scores) AS s(key, value)
		WHERE f.experiment_id = $1
			AND f.scores IS NOT NULL
			AND f.scores != '{}'::jsonb
			AND s.value IS NOT NULL
			AND s.value != 'null'
	),
	summary AS (
		SELECT
			generation_id,
			metric_id,
			COUNT(*) AS total,
			AVG(score) AS raw_average
		FROM score_rows
		GROUP BY generation_id, metric_id
	),
	score_counts AS (
		SELECT
			generation_id,
			metric_id,
			jsonb_object_agg(score::text, count ORDER BY score) AS score_counts
		FROM (
			SELECT
				generation_id,
				metric_id,
				score,
				COUNT(*) AS count
			FROM score_rows
			GROUP BY generation_id, metric_id, score
		) counts
		GROUP BY generation_id, metric_id
	)
	SELECT
		summary.generation_id,
		summary.metric_id,
		summary.total,
		summary.raw_average,
		score_counts.score_counts
	FROM summary
	JOIN score_counts USING (generation_id, metric_id)
	ORDER BY summary.generation_id, summary.metric_id
	`
)

func (t *Tx) ListEvaluationsSummary(experimentID ulid.ULID) (out []*models.EvaluationsSummary, err error) {
	span, spanEnd := t.Span("listEvaluationsSummary", teltrace.UlidAttrs("experiment.id", experimentID)...)
	defer func() { spanEnd("listed evaluations summary", err) }()

	if experimentID.IsZero() {
		return nil, errors.ErrMissingID
	}

	var rows *sql.Rows
	if rows, err = t.Query(listEvaluationsSummarySQL, experimentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	out = make([]*models.EvaluationsSummary, 0)
	for rows.Next() {
		summary := &models.EvaluationsSummary{}
		if err = summary.ScanEvaluationsSummary(rows); err != nil {
			return nil, dbe(err)
		}
		out = append(out, summary)
	}
	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("evaluations.summary.count", len(out)))
	return out, nil
}

//===========================================================================
// Feedback Store methods
//===========================================================================

func (s *Store) ListFeedback(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.FeedbackPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListFeedback(experimentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) ListEvaluations(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.FeedbackPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListEvaluations(experimentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateFeedback(ctx context.Context, in *models.Feedback) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateFeedback(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveFeedback(ctx context.Context, feedbackID ulid.ULID) (out *models.Feedback, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveFeedback(feedbackID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) GenerationFeedback(ctx context.Context, generationID, userID ulid.ULID) (out *models.Feedback, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GenerationFeedback(generationID, userID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateFeedback(ctx context.Context, in *models.Feedback) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateFeedback(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteFeedback(ctx context.Context, feedbackID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteFeedback(feedbackID); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) ListEvaluationsSummary(ctx context.Context, experimentID ulid.ULID) (out []*models.EvaluationsSummary, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListEvaluationsSummary(experimentID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}
