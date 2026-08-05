package usage

import (
	"database/sql"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/utils"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

const (
	existsGlobalUsageSQL         = `SELECT EXISTS(SELECT 1 FROM usage WHERE id = :id)`
	selectExperimentUsageSQL     = `SELECT usage_id, task_id FROM experiments WHERE id = :id`
	selectTaskVersionUsageSQL    = `SELECT usage_id, task_id, experiment_id FROM task_versions WHERE id = :id`
	selectTaskUsageSQL           = `SELECT usage_id, agent_id FROM tasks WHERE id = :id`
	selectAgentUsageSQL          = `SELECT usage_id FROM agents WHERE id = :id`
	selectResourceUsageByIDSQL   = `SELECT id, usage_id FROM %s WHERE id = :id`
	selectResourceUsageBySlugSQL = `SELECT id, usage_id FROM %s WHERE slug = :slug`
	selectExperimentUsageOnlySQL = `SELECT usage_id FROM experiments WHERE id = :id`
	updateResourceUsageSQL       = `UPDATE %s SET usage_id = :usage_id, modified = :modified WHERE id = :id`
)

// CollectUsageIDs returns the usage IDs for the given generation's parent tree,
// creating fresh usage rows if necessary.
func CollectUsageIDs(tx conn.Tx, in *models.Generation, provider, model string) ([]ulid.ULID, error) {
	if in.TaskVersionID.Valid == in.ExperimentID.Valid {
		return nil, errors.ErrGenerationParent
	}

	usageIDs := make([]ulid.ULID, 0, 8)

	// The global aggregate uses a stable, configured ID. Create the row lazily
	// because installations may not have recorded any usage yet.
	var globalExists bool
	if err := tx.QueryRow(existsGlobalUsageSQL, sql.Named("id", config.GlobalUsageMetricsID)).Scan(&globalExists); err != nil {
		return nil, err
	}
	if !globalExists {
		if err := CreateFresh(tx, config.GlobalUsageMetricsID); err != nil {
			return nil, err
		}
	}
	usageIDs = append(usageIDs, config.GlobalUsageMetricsID)

	// Resolve the generation's direct parent. A generation has either an
	// experiment parent or a task-version parent, never both. Record the direct
	// parent's usage ID and retain the task/experiment IDs needed to walk upward.
	var taskID ulid.ULID
	var experimentID ulid.NullULID
	if in.ExperimentID.Valid {
		var usageID ulid.NullULID
		if err := tx.QueryRow(selectExperimentUsageSQL, sql.Named("id", in.ExperimentID.ULID)).Scan(&usageID, &taskID); err != nil {
			return nil, err
		}
		collectedID, err := Ensure(tx, usageID, "experiments", in.ExperimentID.ULID)
		if err != nil {
			return nil, err
		}
		usageIDs = append(usageIDs, collectedID)
		experimentID = in.ExperimentID
	} else if in.TaskVersionID.Valid {
		var usageID ulid.NullULID
		if err := tx.QueryRow(selectTaskVersionUsageSQL, sql.Named("id", in.TaskVersionID.ULID)).Scan(&usageID, &taskID, &experimentID); err != nil {
			return nil, err
		}
		collectedID, err := Ensure(tx, usageID, "task_versions", in.TaskVersionID.ULID)
		if err != nil {
			return nil, err
		}
		usageIDs = append(usageIDs, collectedID)
	}

	// A task version can itself belong to an experiment. Include that indirect
	// experiment usage in addition to the task-version usage.
	if experimentID.Valid && !in.ExperimentID.Valid {
		var usageID ulid.NullULID
		if err := tx.QueryRow(selectExperimentUsageOnlySQL, sql.Named("id", experimentID.ULID)).Scan(&usageID); err != nil {
			return nil, err
		}
		collectedID, err := Ensure(tx, usageID, "experiments", experimentID.ULID)
		if err != nil {
			return nil, err
		}
		usageIDs = append(usageIDs, collectedID)
	}

	// Resolve the task above the experiment or task version, then ensure its
	// usage row exists and add it to the aggregation set. Collect the agent ID
	// for looking up the agent-level usage.
	var agentID ulid.ULID
	if !taskID.IsZero() {
		var usageID ulid.NullULID
		if err := tx.QueryRow(selectTaskUsageSQL, sql.Named("id", taskID)).Scan(&usageID, &agentID); err != nil {
			return nil, err
		}
		collectedID, err := Ensure(tx, usageID, "tasks", taskID)
		if err != nil {
			return nil, err
		}
		usageIDs = append(usageIDs, collectedID)
	}

	// Resolve the task's agent and include the agent-level aggregate.
	if !agentID.IsZero() {
		var usageID ulid.NullULID
		if err := tx.QueryRow(selectAgentUsageSQL, sql.Named("id", agentID)).Scan(&usageID); err != nil {
			return nil, err
		}
		collectedID, err := Ensure(tx, usageID, "agents", agentID)
		if err != nil {
			return nil, err
		}
		usageIDs = append(usageIDs, collectedID)
	}

	// Provider and model are optional associations. Each value may identify the
	// resource by ULID or slug, so query using the appropriate lookup form.
	for _, resource := range []struct {
		table string
		value string
	}{
		{"providers", strings.TrimSpace(provider)},
		{"models", strings.TrimSpace(model)},
	} {
		if resource.value == "" {
			continue
		}

		var resourceID, usageID ulid.NullULID
		var err error
		if id, parseErr := ulid.Parse(resource.value); parseErr == nil {
			err = tx.QueryRow(fmt.Sprintf(selectResourceUsageByIDSQL, resource.table), sql.Named("id", id)).Scan(&resourceID, &usageID)
		} else {
			err = tx.QueryRow(fmt.Sprintf(selectResourceUsageBySlugSQL, resource.table), sql.Named("slug", resource.value)).Scan(&resourceID, &usageID)
		}
		if err != nil {
			return nil, err
		}

		// Attach a newly created usage row to the provider/model when its
		// usage_id is currently null, then collect the resulting ID.
		collectedID, err := Ensure(tx, usageID, resource.table, resourceID.ULID)
		if err != nil {
			return nil, err
		}
		usageIDs = append(usageIDs, collectedID)
	}

	// The same usage row can be reached through multiple relationships (for
	// example, a task version and its experiment), so remove duplicates before
	// handing the IDs to the backend.
	return utils.UniqueULIDs(usageIDs), nil
}

// CreateFresh creates a zeroed usage row with the given ID.
func CreateFresh(tx conn.Tx, id ulid.ULID) error {
	usage := &models.Usage{BaseModel: tidal.BaseModel{ID: id}}
	usage.Created = fields.TimeNow()
	usage.Modified = usage.Created
	_, err := tx.Exec(crud.Usage.Queries.Create, usage.Params(tidal.Create)...)
	return err
}

// Ensure returns usageID when valid, otherwise creates and attaches a fresh
// usage row to the resource and returns the new usage ID.
func Ensure(tx conn.Tx, usageID ulid.NullULID, table string, resourceID ulid.ULID) (ulid.ULID, error) {
	if usageID.Valid {
		return usageID.ULID, nil
	}
	id := ulid.MakeSecure()
	if err := CreateFresh(tx, id); err != nil {
		return ulid.ULID{}, err
	}
	if _, err := tx.Exec(fmt.Sprintf(updateResourceUsageSQL, table),
		sql.Named("usage_id", id), sql.Named("modified", fields.TimeNow()), sql.Named("id", resourceID)); err != nil {
		return ulid.ULID{}, err
	}
	return id, nil
}

// LockFunc runs update while applying the backend's row-locking strategy.
type LockFunc func(ulid.ULID, func() error) error

// AggregateUsages merges delta into each usage ID. The selectSQL must use the
// backend's locking syntax when row locks are provided by the database.
func AggregateUsages(tx conn.Tx, delta *models.Usage, usageIDs []ulid.ULID, selectSQL string, withLock LockFunc) error {
	if withLock == nil {
		withLock = func(_ ulid.ULID, update func() error) error {
			return update()
		}
	}
	for _, id := range usageIDs {
		if err := withLock(id, func() error {
			row := &models.Usage{}
			if err := row.Scan(tidal.Retrieve, tx.QueryRow(selectSQL, sql.Named("id", id))); err != nil {
				return err
			}
			row.Merge(*delta)
			return crud.Usage.Update(tx, row)
		}); err != nil {
			return err
		}
	}
	return nil
}
