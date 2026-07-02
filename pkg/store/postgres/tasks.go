package postgres

import (
	"context"
	"database/sql"
	"log/slog"
	"slices"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/randstr"
	"go.rtnl.ai/x/rlog"
	"go.rtnl.ai/x/slugify"
)

//===========================================================================
// Task Transaction Methods
//===========================================================================

const (
	listTasksSQL = "SELECT id, agent_id, name, slug, description, state, input_type, output_type, created, modified FROM tasks_v1 WHERE agent_id=$1"
)

func (t *Tx) ListTasks(agentID ulid.ULID, page *models.ULIDCursor) (out *models.TaskPage, err error) {
	span, spanEnd := t.Span("listTasks", concatAttrs(teltrace.UlidAttrs("agent.id", agentID), ulidCursorAttrs(page))...)
	defer func() { spanEnd("listed tasks", err) }()

	// TODO: handle pagination
	out = &models.TaskPage{
		Tasks: make([]*models.Task, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listTasksSQL, agentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		task := &models.Task{}
		if err = task.ScanSummary(rows); err != nil {
			return nil, dbe(err)
		}
		out.Tasks = append(out.Tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("tasks.count", len(out.Tasks)))
	return out, nil
}

const (
	createTaskSQL = "INSERT INTO tasks_v1 (id, agent_id, name, slug, description, state, input_type, output_type, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)"
)

func (t *Tx) CreateTask(in *models.Task) (err error) {
	span, spanEnd := t.Span("createTask", teltrace.UlidAttrs("agent.id", in.AgentID)...)
	defer func() { spanEnd("created task", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	// Before prepare (which will slugify the task title without uniqueness checks); perform the unique slug creation.
	if in.Slug == "" {
		if in.Slug, err = t.SlugifyTask(in.Name, in.AgentID); err != nil {
			return err
		}
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(slices.Concat(
		teltrace.UlidAttrs("task.id", in.ID),
		[]attribute.KeyValue{slugResultAttr(in.Slug)},
	)...)

	if _, err = t.Exec(createTaskSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	// Create any metrics or test cases associated with the task
	for _, metric := range in.Metrics() {
		metric.TaskID = in.ID
		if err = t.CreateMetric(metric); err != nil {
			return err
		}
	}

	for _, testcase := range in.TestCases() {
		testcase.TaskID = in.ID
		if err = t.CreateTestCase(testcase); err != nil {
			return err
		}
	}

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		rlog.DebugAttrs(t.ctx, "could not refresh dashboard summary",
			slog.String("operation", "CreateTask"),
			slog.Any("err", err),
		)
	}

	return nil
}

const (
	taskExistsByIDSQL   = "SELECT id FROM tasks_v1 WHERE id=$1"
	taskExistsBySlugSQL = "SELECT id FROM tasks_v1 WHERE slug=$1"
)

func (t *Tx) TaskExists(identifier any) (taskID ulid.ULID, err error) {
	_, spanEnd := t.Span("taskExists", teltrace.IdentifierAttrs(identifier)...)
	defer func() { spanEnd("checked task exists", err) }()

	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return taskID, errors.ErrMissingID
		}

		stmt = taskExistsByIDSQL
		arg = v
	case string:
		if v == "" {
			return taskID, errors.ErrMissingID
		}

		stmt = taskExistsBySlugSQL
		arg = v
	default:
		return taskID, errors.ErrInvalidIdentifier
	}

	if err = t.QueryRow(stmt, arg).Scan(&taskID); err != nil {
		return taskID, dbe(err)
	}

	return taskID, nil
}

const (
	taskSlugExistsSQL = "SELECT count(1) FROM tasks_v1 WHERE slug=$1"
	fetchAgentSlugSQL = "SELECT slug FROM agents_v1 WHERE id=$1"
)

// This is a transaction-only method to generate a unique slug from a task name. If the
// slug already exists, it will try first prepending the agent title the task is
// associated with, then appending a random suffix, up to three times. If no unique slug
// can be generated, it will return an error.
//
// NOTE: this method could be adapted to use an increasing numeric suffix instead.
func (t *Tx) SlugifyTask(title string, agentID ulid.ULID) (slug string, err error) {
	span, spanEnd := t.Span("slugifyTask", slices.Concat(
		teltrace.UlidAttrs("agent.id", agentID),
		[]attribute.KeyValue{titlePrefixAttr(title)},
	)...)
	defer func() { spanEnd("resolved task slug", err) }()

	if title == "" {
		return "", errors.ErrEmptySlug
	}

	// Create a closure for executing the slug existence check
	var exists bool
	checkSlugExists := func() {
		var count int
		if err = t.QueryRow(taskSlugExistsSQL, slug).Scan(&count); err != nil {
			exists = false
			err = dbe(err)
			return
		}
		exists = count > 0
	}

	// Try the base slug without modifications first
	slug = slugify.Slugify(title)
	checkSlugExists()
	if err != nil {
		return "", err
	} else if !exists {
		span.SetAttributes(slugResultAttr(slug))
		return slug, nil
	}

	// Try adding the agent slug as a prefix
	var prefix string
	if err = t.QueryRow(fetchAgentSlugSQL, agentID).Scan(&prefix); err != nil {
		rlog.WarnAttrs(t.ctx, "could not fetch agent slug for task slugification", slog.Any("err", err))
		teltrace.AddSpanEvent(t.ctx, "store.slugify.agent_prefix_unavailable",
			teltrace.EndeavorString("error", err.Error()),
		)
	} else {
		slug = slugify.Slugify(prefix + "-" + title)
		checkSlugExists()
		if err != nil {
			return "", err
		} else if !exists {
			span.SetAttributes(slugResultAttr(slug))
			return slug, nil
		}
	}

	// Try adding an alpha suffix up to three times
	for range 3 {
		slug = slugify.Slugify(title + " " + randstr.Alpha(4))
		checkSlugExists()
		if err != nil {
			return "", err
		} else if !exists {
			span.SetAttributes(slugResultAttr(slug))
			return slug, nil
		}
	}

	return "", errors.ErrSlugConstraint
}

const (
	retrieveTaskIDSQL = "SELECT id FROM tasks_v1 WHERE slug=$1"
	retrieveTaskSQL   = `WITH experiment_counts AS (
		SELECT task_id, COUNT(*) AS experiment_count
			FROM experiments_v1
		WHERE task_id=$1
		GROUP BY task_id
	), testcase_counts AS (
		SELECT task_id, COUNT(*) AS testcase_count
			FROM testcases_v1
		WHERE task_id=$1
		GROUP BY task_id
	), metric_counts AS (
		SELECT task_id, COUNT(*) AS metric_count
			FROM metrics_v1
		WHERE task_id=$1
		GROUP BY task_id
	)
	SELECT t.id, t.agent_id, t.name, t.slug, t.description, t.state, t.input_type, t.output_type, t.created, t.modified, ec.experiment_count, tc.testcase_count, mc.metric_count
		FROM tasks_v1 t
	LEFT JOIN experiment_counts ec ON t.id = ec.task_id
	LEFT JOIN testcase_counts tc ON t.id = tc.task_id
	LEFT JOIN metric_counts mc ON t.id = mc.task_id
		WHERE t.id=$1`
)

func (t *Tx) RetrieveTask(identifier any) (out *models.Task, err error) {
	span, spanEnd := t.Span("retrieveTask", teltrace.IdentifierAttrs(identifier)...)
	defer func() { spanEnd("retrieved task", err) }()

	var taskID ulid.ULID
	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil, errors.ErrMissingID
		}

		taskID = v
	case string:
		if v == "" {
			return nil, errors.ErrMissingID
		}

		if err = t.QueryRow(retrieveTaskIDSQL, v).Scan(&taskID); err != nil {
			return nil, dbe(err)
		}
	default:
		return nil, errors.ErrInvalidIdentifier
	}

	out = &models.Task{}
	if err = out.Scan(t.QueryRow(retrieveTaskSQL, taskID)); err != nil {
		return nil, dbe(err)
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("task.id", out.ID), teltrace.UlidAttrs("agent.id", out.AgentID))...)

	return out, nil
}

const (
	updateTaskSQL = "UPDATE tasks_v1 SET name=$1, slug=$2, description=$3, state=$4, input_type=$5, output_type=$6, modified=$7 WHERE id=$8"
)

func (t *Tx) UpdateTask(in *models.Task) (err error) {
	span, spanEnd := t.Span("updateTask", concatAttrs(teltrace.UlidAttrs("task.id", in.ID), teltrace.UlidAttrs("agent.id", in.AgentID))...)
	defer func() { spanEnd("updated task", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	// Before prepare (which will slugify the task title without uniqueness checks); perform the unique slug creation.
	if in.Slug == "" {
		if in.Slug, err = t.SlugifyTask(in.Name, in.AgentID); err != nil {
			return err
		}
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(slugResultAttr(in.Slug))

	var result sql.Result
	if result, err = t.Exec(updateTaskSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteTaskSQL = "DELETE FROM tasks_v1 WHERE id=$1"
)

func (t *Tx) DeleteTask(taskID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteTask", teltrace.UlidAttrs("task.id", taskID)...)
	defer func() { spanEnd("deleted task", err) }()

	if taskID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteTaskSQL, taskID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		rlog.DebugAttrs(t.ctx, "could not refresh dashboard summary",
			slog.String("operation", "DeleteTask"),
			slog.Any("err", err),
		)
	}

	return nil
}

const (
	verifyTaskStateSQL = `SELECT
	(SELECT COUNT(*) FROM experiments_v1 WHERE task_id=$1) AS experiment_count,
	(SELECT COUNT(*) FROM testcases_v1 WHERE task_id=$1)  AS testcase_count,
	(SELECT COUNT(*) FROM metrics_v1 WHERE task_id=$1) AS metric_count,
	state
	FROM tasks_v1
	WHERE id=$1`
)

// TODO: VerifyAndUpdateTaskState currently only supports updating the draft and experimenting states.
// The deployed state will need to be handled once we have a way to deploy tasks.
func (t *Tx) VerifyAndUpdateTaskState(taskID ulid.ULID) (err error) {
	span, spanEnd := t.Span("verifyAndUpdateTaskState", teltrace.UlidAttrs("task.id", taskID)...)
	defer func() { spanEnd("verified and updated task state", err) }()

	var experimentCount, testcaseCount, metricCount int64
	var currentTaskState enum.TaskState
	if err = t.QueryRow(verifyTaskStateSQL, taskID).Scan(&experimentCount, &testcaseCount, &metricCount, &currentTaskState); err != nil {
		return dbe(err)
	}

	// Set the task state to experimenting if there is at least one experiment, test case, and metric.
	// If not ensure that the task state remains set to draft.
	var newTaskState enum.TaskState
	if experimentCount > 0 && testcaseCount > 0 && metricCount > 0 {
		newTaskState = enum.TaskStateExperimenting
	} else {
		newTaskState = enum.TaskStateDraft
	}
	span.SetAttributes(
		enumStringAttr("task.state.current", currentTaskState),
		enumStringAttr("task.state.new", newTaskState),
	)

	// Determine if the task state needs to be updated before performing the update.
	if currentTaskState == newTaskState {
		return nil
	}

	const updateTaskStateSQL = "UPDATE tasks_v1 SET state=$1, modified=NOW() WHERE id=$2"
	if _, err = t.Exec(updateTaskStateSQL, newTaskState.String(), taskID); err != nil {
		return dbe(err)
	}

	return nil
}

//===========================================================================
// Task Store Methods
//===========================================================================

func (s *Store) ListTasks(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (out *models.TaskPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListTasks(agentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateTask(ctx context.Context, in *models.Task) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateTask(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) CreateCompassAgentTasks(ctx context.Context, tasks []*models.Task) (created []*models.Task, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	created = make([]*models.Task, 0, len(tasks))
	for _, task := range tasks {
		if task == nil {
			continue
		}
		if err = tx.CreateTask(task); err != nil {
			return nil, err
		}
		created = append(created, task)
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Store) TaskExists(ctx context.Context, identifier any) (taskID ulid.ULID, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return ulid.ULID{}, err
	}
	defer tx.Rollback()

	if taskID, err = tx.TaskExists(identifier); err != nil {
		return ulid.ULID{}, err
	}

	if err = tx.Commit(); err != nil {
		return ulid.ULID{}, err
	}
	return taskID, nil
}

func (s *Store) RetrieveTask(ctx context.Context, identifier any) (out *models.Task, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveTask(identifier); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateTask(ctx context.Context, in *models.Task) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateTask(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteTask(ctx context.Context, taskID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteTask(taskID); err != nil {
		return err
	}

	return tx.Commit()
}
