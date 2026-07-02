package postgres

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// BAO Transaction Methods
//===========================================================================

const (
	createBAOSQL = "INSERT INTO business_aligned_objectives_v1 (id, agent_id, task_id, objectives, status, kpis, end_users, sponsor, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)"
)

func (t *Tx) CreateBAO(in *models.BAO) (err error) {
	pre := concatAttrs()
	if in.AgentID.Valid {
		pre = concatAttrs(pre, teltrace.UlidAttrs("agent.id", in.AgentID.ULID))
	}
	if in.TaskID.Valid {
		pre = concatAttrs(pre, teltrace.UlidAttrs("task.id", in.TaskID.ULID))
	}
	span, spanEnd := t.Span("createBAO", pre...)
	defer func() { spanEnd("created BAO", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	post := teltrace.UlidAttrs("bao.id", in.ID)
	if in.AgentID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("agent.id", in.AgentID.ULID))
	}
	if in.TaskID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("task.id", in.TaskID.ULID))
	}
	span.SetAttributes(post...)

	if _, err = t.Exec(createBAOSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	baoExistsSQL = "SELECT id FROM business_aligned_objectives_v1 WHERE agent_id=$1 OR task_id=$2"
)

func (t *Tx) BAOExists(agentID, taskID ulid.ULID) (baoID ulid.ULID, err error) {
	_, spanEnd := t.Span("baoExists", concatAttrs(teltrace.UlidAttrs("agent.id", agentID), teltrace.UlidAttrs("task.id", taskID))...)
	defer func() { spanEnd("checked BAO exists", err) }()

	if agentID.IsZero() && taskID.IsZero() {
		return ulid.ULID{}, errors.Join(errors.ErrMissingID, errors.New("either agentID or taskID must be provided"))
	}

	if !agentID.IsZero() && !taskID.IsZero() {
		return ulid.ULID{}, errors.Join(errors.ErrConstraint, errors.New("only one of agentID or taskID should be provided"))
	}

	params := make([]any, 0, 2)
	if !agentID.IsZero() {
		params = append(params, agentID)
	} else {
		params = append(params, ulid.NullULID{Valid: false})
	}

	if !taskID.IsZero() {
		params = append(params, taskID)
	} else {
		params = append(params, ulid.NullULID{Valid: false})
	}

	if err = t.QueryRow(baoExistsSQL, params...).Scan(&baoID); err != nil {
		return baoID, dbe(err)
	}

	return baoID, nil
}

const (
	retrieveBAOSQL = "SELECT id, agent_id, task_id, objectives, status, kpis, end_users, sponsor, created, modified FROM business_aligned_objectives_v1 WHERE id=$1"
)

func (t *Tx) RetrieveBAO(baoID ulid.ULID) (out *models.BAO, err error) {
	span, spanEnd := t.Span("retrieveBAO", teltrace.UlidAttrs("bao.id", baoID)...)
	defer func() { spanEnd("retrieved BAO", err) }()

	if baoID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.BAO{}
	if err = out.Scan(t.QueryRow(retrieveBAOSQL, baoID)); err != nil {
		return nil, dbe(err)
	}
	post := teltrace.UlidAttrs("bao.id", out.ID)
	if out.AgentID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("agent.id", out.AgentID.ULID))
	}
	if out.TaskID.Valid {
		post = concatAttrs(post, teltrace.UlidAttrs("task.id", out.TaskID.ULID))
	}
	span.SetAttributes(post...)
	return out, nil
}

const (
	updateBAOSQL = "UPDATE business_aligned_objectives_v1 SET objectives=$1, status=$2, kpis=$3, end_users=$4, sponsor=$5, modified=$6 WHERE id=$7"
)

func (t *Tx) UpdateBAO(in *models.BAO) (err error) {
	_, spanEnd := t.Span("updateBAO", teltrace.UlidAttrs("bao.id", in.ID)...)
	defer func() { spanEnd("updated BAO", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateBAOSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}
	return nil
}
