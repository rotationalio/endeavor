package postgres

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

const (
	listScoreSummariesSQL = `
	WITH summary AS (
		SELECT generation_id, metric_id, COUNT(*) AS total, AVG(score) AS raw_average FROM scores WHERE metric_id = :metric_id GROUP BY generation_id, metric_id
	),
	score_counts AS (
		SELECT generation_id, metric_id, jsonb_object_agg(score::text, count ORDER by score) AS score_counts
		FROM (
			SELECT generation_id, metric_id, score, COUNT(*) AS count FROM scores WHERE metric_id = :metric_id GROUP BY generation_id, metric_id, score
		) counts
		GROUP BY generation_id, metric_id
	)
	SELECT summary.generation_id, summary.metric_id, summary.total, summary.raw_average, score_counts.score_counts
	FROM summary
	JOIN score_counts USING (generation_id, metric_id)
	ORDER BY summary.generation_id, summary.metric_id
	`
)

func (t *tx) ListScoreSummaries(metricID ulid.ULID) (summaries []*models.ScoreSummary, err error) {
	var rows *sql.Rows
	if rows, err = t.Query(listScoreSummariesSQL, sql.Named("metric_id", metricID)); err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var summary models.ScoreSummary
		if err = rows.Scan(&summary.GenerationID, &summary.MetricID, &summary.Total, &summary.RawAverage, &summary.Counts); err != nil {
			return nil, err
		}
		summaries = append(summaries, &summary)
	}
	return summaries, rows.Err()
}
