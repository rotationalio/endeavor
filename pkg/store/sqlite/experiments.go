package sqlite

import (
	"context"
	"database/sql"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

const listExperimentsSQL = `
SELECT e.id, e.name, e.description, e.created, e.updated, count(t.id) as num_tasks, count(r.id) as num_runs
FROM experiments e
LEFT JOIN tasks t ON e.id = t.experiment_id
LEFT JOIN runs r ON e.id = r.experiment_id
GROUP BY e.id
ORDER BY e.created DESC
`

func listExperiments(tx *sql.Tx) (out []*models.Experiment, err error) {
	out = make([]*models.Experiment, 0)
	query := listExperimentsSQL

	var rows *sql.Rows
	if rows, err = tx.Query(query); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		experiment := &models.Experiment{}
		if err = experiment.ScanWithCount(rows); err != nil {
			return nil, dbe(err)
		}
		out = append(out, experiment)
	}

	tx.Commit()
	return out, nil
}

func (s *Store) ListExperiments(ctx context.Context) (out []*models.Experiment, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = listExperiments(tx.tx); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

func (s *Store) GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error) {
	return nil, nil
}

func (s *Store) CreateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return nil
}

func (s *Store) UpdateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return nil
}

func (s *Store) DeleteExperiment(ctx context.Context, id ulid.ULID) error {
	return nil
}
