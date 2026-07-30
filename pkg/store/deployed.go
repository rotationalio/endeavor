package store

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	latestDeployedTaskSQL = `
	SELECT dt.* FROM deployed_tasks dt
		JOIN task_versions tv ON tv.id = dt.task_version_id
	WHERE dt.environment_id=:environment_id AND tv.task_id=:task_id AND is_deprecated='f'
	ORDER BY tv.created DESC
	LIMIT 1
	`
)

//===========================================================================
// DeployedTask
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListDeployedTasks(filter filter.ListFilter) (tidal.Cursor[*models.DeployedTask], error) {
	if b, ok := tx.Tx.(DeployedTaskStore); ok {
		return b.ListDeployedTasks(filter)
	}
	return crud.DeployedTasks.List(tx.Tx, filter)
}

func (tx *Txn) CreateDeployedTask(row *models.DeployedTask) (sql.Result, error) {
	if b, ok := tx.Tx.(DeployedTaskStore); ok {
		return b.CreateDeployedTask(row)
	}
	return crud.DeployedTasks.Create(tx.Tx, row)
}

// Returns the latest deployed task for the given task ULID or slug and the environment ID.
// If no deployed task is found, a not found error is returned.
//
// NOTE: deployed tasks that are deprecated are not returned.
// NOTE: ordering is by the task version created date, not the task version since
// semantic versions cannot be sorted lexicographically.
func (tx *Txn) LatestDeployedTask(taskULIDorSlug any, environmentID ulid.ULID) (out *models.DeployedTask, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(taskULIDorSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(DeployedTaskStore); ok {
		return b.LatestDeployedTask(arg, environmentID)
	}

	var taskID ulid.ULID
	if taskID, err = tx.TaskExists(arg); err != nil {
		return nil, err
	}

	out = &models.DeployedTask{}
	if err = out.Scan(tidal.Retrieve, tx.QueryRow(latestDeployedTaskSQL, sql.Named("task_id", taskID), sql.Named("environment_id", environmentID))); err != nil {
		return nil, err
	}

	if out.TaskVersion, err = crud.TaskVersions.Retrieve(tx.Tx, sql.Named("id", out.TaskVersionID)); err != nil {
		return nil, err
	}
	if out.TaskVersion.ExperimentID.Valid {
		if out.TaskVersion.Experiment, err = crud.Experiments.Retrieve(tx.Tx, sql.Named("id", out.TaskVersion.ExperimentID.ULID)); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (tx *Txn) RetrieveDeployedTask(taskVersionID, environmentID ulid.ULID) (out *models.DeployedTask, err error) {
	if b, ok := tx.Tx.(DeployedTaskStore); ok {
		return b.RetrieveDeployedTask(taskVersionID, environmentID)
	}

	// Get the deployed task from the database
	if out, err = crud.DeployedTasks.Retrieve(tx.Tx, sql.Named("task_version_id", taskVersionID), sql.Named("environment_id", environmentID)); err != nil {
		return nil, err
	}

	// Retrieve the associations and store them with the deployed task
	if out.TaskVersion, err = crud.TaskVersions.Retrieve(tx.Tx, sql.NamedArg{Name: "id", Value: taskVersionID}); err != nil {
		return nil, err
	}
	if out.TaskVersion.ExperimentID.Valid {
		if out.TaskVersion.Experiment, err = crud.Experiments.Retrieve(tx.Tx, sql.Named("id", out.TaskVersion.ExperimentID.ULID)); err != nil {
			return nil, err
		}
	}

	if out.Environment, err = crud.Environments.Retrieve(tx.Tx, sql.NamedArg{Name: "id", Value: environmentID}); err != nil {
		return nil, err
	}

	if out.ProviderID.Valid {
		if out.Provider, err = crud.Providers.Retrieve(tx.Tx, sql.Named("id", out.ProviderID.ULID)); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (tx *Txn) UpdateDeployedTask(row *models.DeployedTask) error {
	if b, ok := tx.Tx.(DeployedTaskStore); ok {
		return b.UpdateDeployedTask(row)
	}
	return crud.DeployedTasks.Update(tx.Tx, row)
}

func (tx *Txn) DeleteDeployedTask(taskVersionID, environmentID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(DeployedTaskStore); ok {
		return b.DeleteDeployedTask(taskVersionID, environmentID)
	}
	return crud.DeployedTasks.Delete(tx.Tx, sql.Named("task_version_id", taskVersionID), sql.Named("environment_id", environmentID))
}

// --- Store Methods ---

func (s *Store) ListDeployedTasks(ctx context.Context, filter filter.ListFilter) (out []*models.DeployedTask, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.DeployedTask]
		if cursor, terr = tx.ListDeployedTasks(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateDeployedTask(ctx context.Context, row *models.DeployedTask) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateDeployedTask(row)
		return err
	})
}

func (s *Store) RetrieveDeployedTask(ctx context.Context, taskVersionID, environmentID ulid.ULID) (row *models.DeployedTask, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveDeployedTask(taskVersionID, environmentID)
		return terr
	})
	return row, err
}

func (s *Store) UpdateDeployedTask(ctx context.Context, row *models.DeployedTask) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateDeployedTask(row)
	})
}

func (s *Store) DeleteDeployedTask(ctx context.Context, taskVersionID, environmentID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteDeployedTask(taskVersionID, environmentID)
		return err
	})
}
