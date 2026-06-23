package store

// Implements store and transaction operations for the Experiment model.

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var experiments *tidal.CRUD[*models.Experiment] = tidal.New[*models.Experiment]("experiments")
var experimentTestCases = NewComposite[*models.ExperimentTestCase]("experiment_test_cases", "experiment_id", "test_case_version_id")

//===========================================================================
// Experiment
//===========================================================================

const experimentExistsSQL = "SELECT id FROM experiments WHERE %s = :%s"

// --- Txn Methods ---

func (tx *Txn) ListExperiments(filter filter.ListFilter) (tidal.Cursor[*models.Experiment], error) {
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.ListExperiments(filter)
	}
	return experiments.List(tx.Tx, filter)
}

func (tx *Txn) CreateExperiment(experiment *models.Experiment) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.CreateExperiment(experiment)
	}

	var err error
	if experiment.Slug, err = tx.uniqueSlug(experiment.Name, experiment.Slug, "experiments"); err != nil {
		return nil, err
	}

	result, err := experiments.Create(tx.Tx, experiment)
	if err != nil {
		return nil, err
	}

	if err = tx.VerifyAndUpdateTaskState(experiment.TaskID); err != nil {
		return result, err
	}

	return result, nil
}

// ExperimentExists checks whether an experiment exists and returns its ULID.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) ExperimentExists(ulidOrSlug any) (uid ulid.ULID, err error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return ulid.Zero, err
	}
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.ExperimentExists(arg)
	}
	if err = tx.QueryRow(fmt.Sprintf(experimentExistsSQL, arg.Name, arg.Name), arg).Scan(&uid); err != nil {
		return ulid.Zero, err
	}
	return uid, nil
}

// RetrieveExperiment returns an experiment by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) RetrieveExperiment(ulidOrSlug any) (*models.Experiment, error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return nil, err
	}
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.RetrieveExperiment(arg)
	}
	return experiments.Retrieve(tx.Tx, arg)
}

func (tx *Txn) UpdateExperiment(experiment *models.Experiment) error {
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.UpdateExperiment(experiment)
	}
	var err error
	if experiment.Slug, err = tx.uniqueSlug(experiment.Name, experiment.Slug, "experiments"); err != nil {
		return err
	}
	return experiments.Update(tx.Tx, experiment)
}

// DeleteExperiment deletes an experiment by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) DeleteExperiment(ulidOrSlug any) (sql.Result, error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return nil, err
	}
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.DeleteExperiment(arg)
	}
	return experiments.Delete(tx.Tx, arg)
}

// TODO: implement CreateCompassExperiments when storev2 backs the Compass API.
// Compass POST /compass/experiments/batch groups experiments by task_id, validates
// ownership, slugifies per task, creates rows in one transaction, and calls
// VerifyAndUpdateTaskState for each affected task. See pkg/store/postgres/experiments.go
// and pkg/server/compass.go for v1 behavior.

// --- Store Methods ---

func (s *Store) ListExperiments(ctx context.Context, filter filter.ListFilter) (out []*models.Experiment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Experiment]
		if cursor, terr = tx.ListExperiments(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateExperiment(experiment)
		return err
	})
}

// ExperimentExists checks whether an experiment exists and returns its ULID.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) ExperimentExists(ctx context.Context, ulidOrSlug any) (uid ulid.ULID, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		uid, terr = tx.ExperimentExists(ulidOrSlug)
		return terr
	})
	return uid, err
}

// RetrieveExperiment returns an experiment by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) RetrieveExperiment(ctx context.Context, ulidOrSlug any) (experiment *models.Experiment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		experiment, terr = tx.RetrieveExperiment(ulidOrSlug)
		return terr
	})
	return experiment, err
}

func (s *Store) UpdateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateExperiment(experiment)
	})
}

// DeleteExperiment deletes an experiment by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) DeleteExperiment(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteExperiment(ulidOrSlug)
		return err
	})
}

//===========================================================================
// ExperimentTestCase
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListExperimentTestCases(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error) {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.ListExperimentTestCases(filter)
	}
	return experimentTestCases.List(tx.Tx, filter)
}

func (tx *Txn) CreateExperimentTestCase(row *models.ExperimentTestCase) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.CreateExperimentTestCase(row)
	}
	return experimentTestCases.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveExperimentTestCase(experimentID, testCaseVersionID ulid.ULID) (*models.ExperimentTestCase, error) {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.RetrieveExperimentTestCase(experimentID, testCaseVersionID)
	}
	return experimentTestCases.Retrieve(tx.Tx, sql.Named("experiment_id", experimentID), sql.Named("test_case_version_id", testCaseVersionID))
}

func (tx *Txn) UpdateExperimentTestCase(row *models.ExperimentTestCase) error {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.UpdateExperimentTestCase(row)
	}
	return experimentTestCases.Update(tx.Tx, row)
}

func (tx *Txn) DeleteExperimentTestCase(experimentID, testCaseVersionID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.DeleteExperimentTestCase(experimentID, testCaseVersionID)
	}
	return experimentTestCases.Delete(tx.Tx, sql.Named("experiment_id", experimentID), sql.Named("test_case_version_id", testCaseVersionID))
}

// --- Store Methods ---

func (s *Store) ListExperimentTestCases(ctx context.Context, filter filter.ListFilter) (out []*models.ExperimentTestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.ExperimentTestCase]
		if cursor, terr = tx.ListExperimentTestCases(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateExperimentTestCase(ctx context.Context, row *models.ExperimentTestCase) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateExperimentTestCase(row)
		return err
	})
}

func (s *Store) RetrieveExperimentTestCase(ctx context.Context, experimentID, testCaseVersionID ulid.ULID) (row *models.ExperimentTestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveExperimentTestCase(experimentID, testCaseVersionID)
		return terr
	})
	return row, err
}

func (s *Store) UpdateExperimentTestCase(ctx context.Context, row *models.ExperimentTestCase) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateExperimentTestCase(row)
	})
}

func (s *Store) DeleteExperimentTestCase(ctx context.Context, experimentID, testCaseVersionID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteExperimentTestCase(experimentID, testCaseVersionID)
		return err
	})
}
