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
// Experiment Transaction Methods
//===========================================================================

const (
	listExperimentsSQL = "SELECT id, name, slug, status, task_id, llm_id, prompts, model_params, created, modified FROM experiments WHERE task_id = $1"
)

func (t *Tx) ListExperiments(taskID ulid.ULID, page *models.ULIDCursor) (out *models.ExperimentPage, err error) {
	// TODO: handle pagination
	out = &models.ExperimentPage{
		Experiments: make([]*models.Experiment, 0),
	}

	var rows pgx.Rows
	if rows, err = t.Query(listExperimentsSQL, taskID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		exp := &models.Experiment{}
		if err = exp.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Experiments = append(out.Experiments, exp)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	createExperimentSQL = "INSERT INTO experiments (id, name, slug, status, task_id, llm_id, prompts, model_params, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)"
)

func (t *Tx) CreateExperiment(in *models.Experiment) (err error) {
	if in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err := in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createExperimentSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	experimentExistsByIDSQL   = "SELECT id FROM experiments WHERE id = $1"
	experimentExistsBySlugSQL = "SELECT id FROM experiments WHERE slug = $1"
)

func (t *Tx) ExperimentExists(identifier any) (out ulid.ULID, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return ulid.Zero, errors.ErrMissingID
		}
		stmt = experimentExistsByIDSQL
		arg = v
	case string:
		if v == "" {
			return ulid.Zero, errors.ErrMissingID
		}
		stmt = experimentExistsBySlugSQL
		arg = v
	default:
		return ulid.Zero, errors.ErrInvalidIdentifier
	}

	if err = t.QueryRow(stmt, arg).Scan(&out); err != nil {
		return out, dbe(err)
	}

	return out, nil
}

const (
	retrieveExperimentByIDSQL   = "SELECT * FROM experiments WHERE id = $1"
	retrieveExperimentBySlugSQL = "SELECT * FROM experiments WHERE slug = $1"
)

func (t *Tx) RetrieveExperiment(identifier any) (out *models.Experiment, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil, errors.ErrMissingID
		}
		stmt = retrieveExperimentByIDSQL
		arg = v
	case string:
		if v == "" {
			return nil, errors.ErrMissingID
		}
		stmt = retrieveExperimentBySlugSQL
		arg = v
	default:
		return nil, errors.ErrInvalidIdentifier
	}

	if err = out.Scan(t.QueryRow(stmt, arg)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateExperimentSQL = "UPDATE experiments SET name=$2, slug=$3, status=$4, llm_id=$6, prompts=$7, model_params=$8, modified=$10 WHERE id=$1 and task_id=$5"
)

func (t *Tx) UpdateExperiment(in *models.Experiment) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if in.TaskID.IsZero() {
		return errors.ErrMissingAssociation
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result pgconn.CommandTag
	if result, err = t.Exec(updateExperimentSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteExperimentSQL = "DELETE FROM experiments WHERE id=$1"
)

func (t *Tx) DeleteExperiment(experimentID ulid.ULID) (err error) {
	if experimentID.IsZero() {
		return errors.ErrMissingID
	}

	var result pgconn.CommandTag
	if result, err = t.Exec(deleteExperimentSQL, experimentID); err != nil {
		return dbe(err)
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Experiment Store Methods
//===========================================================================

func (s *Store) ListExperiments(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (out *models.ExperimentPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListExperiments(taskID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateExperiment(ctx context.Context, in *models.Experiment) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateExperiment(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) ExperimentExists(ctx context.Context, identifier any) (experimentID ulid.ULID, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return ulid.Zero, err
	}
	defer tx.Rollback()

	if experimentID, err = tx.ExperimentExists(identifier); err != nil {
		return ulid.Zero, err
	}

	if err = tx.Commit(); err != nil {
		return ulid.Zero, err
	}
	return experimentID, nil
}

func (s *Store) RetrieveExperiment(ctx context.Context, identifier any) (out *models.Experiment, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveExperiment(identifier); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateExperiment(ctx context.Context, in *models.Experiment) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateExperiment(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteExperiment(ctx context.Context, experimentID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteExperiment(experimentID); err != nil {
		return err
	}

	return tx.Commit()
}
