package sqlite

import (
	"context"
	"database/sql"
	"time"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

const listExperimentsSQL = `
SELECT e.id, e.name, e.description, e.created, e.modified, count(t.id) as num_tasks, count(r.id) as num_runs
FROM experiments e
LEFT JOIN tasks t ON e.id = t.experiment_id
LEFT JOIN runs r ON e.id = r.experiment_id
GROUP BY e.id
ORDER BY e.created DESC
`

func listExperiments(tx *sql.Tx) (out []*models.Experiment, err error) {
	out = make([]*models.Experiment, 0)

	var rows *sql.Rows
	if rows, err = tx.Query(listExperimentsSQL); err != nil {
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

	return out, nil
}

func (s *Store) ListExperiments(ctx context.Context) (out []*models.Experiment, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListExperiments(ctx); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const getExperimentSQL = `
SELECT *
FROM experiments
WHERE id = :id`

func getExperiment(tx *sql.Tx, id ulid.ULID) (experiment *models.Experiment, err error) {
	experiment = &models.Experiment{}
	if err = experiment.Scan(tx.QueryRow(getExperimentSQL, sql.Named("id", id))); err != nil {
		return nil, dbe(err)
	}
	return experiment, nil
}

func (s *Store) GetExperiment(ctx context.Context, id ulid.ULID) (out *models.Experiment, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetExperiment(ctx, id); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const createExperimentSQL = `
INSERT INTO experiments (id, name, description, created, modified)
VALUES (:id, :name, :description, :created, :modified)
`

func createExperiment(tx *sql.Tx, experiment *models.Experiment) (err error) {
	if _, err = tx.Exec(createExperimentSQL, experiment.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreateExperiment(ctx context.Context, experiment *models.Experiment) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	// Create the experiment in a single transaction
	if err = tx.CreateExperiment(ctx, experiment); err != nil {
		return err
	}

	return tx.Commit()
}

const updateExperimentSQL = `
UPDATE experiments
SET name = :name, description = :description, modified = :modified
WHERE id = :id
`

func updateExperiment(tx *sql.Tx, experiment *models.Experiment) (err error) {
	var result sql.Result
	if result, err = tx.Exec(updateExperimentSQL, experiment.Params()...); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (s *Store) UpdateExperiment(ctx context.Context, experiment *models.Experiment) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	experiment.Modified = time.Now()

	if err := tx.UpdateExperiment(ctx, experiment); err != nil {
		return err
	}

	return tx.Commit()
}

const deleteExperimentSQL = `
DELETE FROM experiments
WHERE id = :id
`

func deleteExperiment(tx *sql.Tx, id ulid.ULID) (err error) {
	var result sql.Result
	if result, err = tx.Exec(deleteExperimentSQL, sql.Named("id", id)); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (s *Store) DeleteExperiment(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err := tx.DeleteExperiment(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}
