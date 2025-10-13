package postgres

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// BAO Transaction Methods
//===========================================================================

const (
	createBAOSQL = "INSERT INTO business_aligned_objectives (id, agent_id, task_id, objectives, status, kpis, end_users, sponsor, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)"
)

func (t *Tx) CreateBAO(in *models.BAO) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createBAOSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	baoExistsSQL = "SELECT id FROM business_aligned_objectives WHERE agent_id=$1 OR task_id=$2"
)

func (t *Tx) BAOExists(agentID, taskID ulid.ULID) (baoID ulid.ULID, err error) {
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
	retrieveBAOSQL = "SELECT id, agent_id, task_id, objectives, status, kpis, end_users, sponsor, created, modified FROM business_aligned_objectives WHERE id=$1"
)

func (t *Tx) RetrieveBAO(baoID ulid.ULID) (out *models.BAO, err error) {
	if baoID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.BAO{}
	if err = out.Scan(t.QueryRow(retrieveBAOSQL, baoID)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateBAOSQL = "UPDATE business_aligned_objectives SET objectives=$1, status=$2, kpis=$3, end_users=$4, sponsor=$5, modified=$6 WHERE id=$7 OR (agent_id=$8 AND task_id=$9)"
)

func (t *Tx) UpdateBAO(in *models.BAO) (err error) {
	if in.ID.IsZero() && in.AgentID.ULID.IsZero() && in.TaskID.ULID.IsZero() {
		return errors.Join(errors.ErrMissingID, errors.New("either ID, agentID, or taskID must be provided"))
	}

	if !in.ID.IsZero() && (!in.AgentID.ULID.IsZero() || !in.TaskID.ULID.IsZero()) {
		return errors.Join(errors.ErrConstraint, errors.New("only one of ID, agentID, or taskID should be provided"))
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateBAOSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	nRows, _ := result.RowsAffected()
	switch nRows {
	case 0:
		return errors.ErrNotFound
	case 1:
		return nil
	default:
		return errors.Join(errors.ErrConstraint, errors.New("multiple BAO records updated, expected only one"))
	}
}
