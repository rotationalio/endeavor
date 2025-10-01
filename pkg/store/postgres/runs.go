package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Runs Transaction Methods
//===========================================================================

const (
	listRunsSQL = "SELECT id, experiment_id, status, input_tokens, output_tokens, total_cost, energy_cost, inference_latency, completed, failed, canceled, scores, created, modified FROM experiment_runs WHERE experiment_id=$1"
)

func (t *Tx) ListRuns(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.RunPage, err error) {
	// TODO: handle pagination
	out = &models.RunPage{
		Runs: make([]*models.Run, 0),
	}

	var rows pgx.Rows
	if rows, err = t.Query(listRunsSQL, experimentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		run := &models.Run{}
		if err = run.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Runs = append(out.Runs, run)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	createRunSQL = "INSERT INTO experiment_runs (id, experiment_id, status, input_tokens, output_tokens, total_cost, energy_cost, inference_latency, completed, failed, canceled, scores, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)"
)

func (t *Tx) CreateRun(in *models.Run) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createRunSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveRunSQL = "SELECT id, experiment_id, status, input_tokens, output_tokens, total_cost, energy_cost, inference_latency, completed, failed, canceled, scores, created, modified FROM experiment_runs WHERE id=$1"
)

func (t *Tx) RetrieveRun(runID ulid.ULID) (out *models.Run, err error) {
	if runID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Run{}
	if err = out.Scan(t.QueryRow(retrieveRunSQL, runID)); err != nil {
		return nil, dbe(err)
	}
	return out, nil
}

const (
	updateRunSQL = "UPDATE experiment_runs SET status=$3, input_tokens=$4, output_tokens=$5, total_cost=$6, energy_cost=$7, inference_latency=$8, completed=$9, failed=$10, canceled=$11, scores=$12, modified=$14 WHERE id=$1 AND experiment_id=$2"
)

func (t *Tx) UpdateRun(in *models.Run) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if in.ExperimentID.IsZero() {
		return errors.ErrMissingAssociation
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(updateRunSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	deleteRunSQL = "DELETE FROM experiment_runs WHERE id=$1"
)

func (t *Tx) DeleteRun(runID ulid.ULID) (err error) {
	if runID.IsZero() {
		return errors.ErrMissingID
	}

	var result pgconn.CommandTag
	if result, err = t.Exec(deleteRunSQL, runID); err != nil {
		return dbe(err)
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Runs Store Methods
//===========================================================================

func (s *Store) ListRuns(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.RunPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListRuns(experimentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) CreateRun(ctx context.Context, in *models.Run) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateRun(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveRun(ctx context.Context, runID ulid.ULID) (out *models.Run, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveRun(runID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateRun(ctx context.Context, in *models.Run) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateRun(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteRun(ctx context.Context, runID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteRun(runID); err != nil {
		return err
	}

	return tx.Commit()
}
