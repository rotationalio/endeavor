package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

//===========================================================================
// Agent Transaction Methods
//===========================================================================

const (
	listAgentsSQL = "SELECT id, name, description, slug, created, modified FROM agents"
)

func (t *Tx) ListAgents(page *models.ULIDCursor) (out *models.AgentPage, err error) {
	// TODO: Handle pagination
	out = &models.AgentPage{
		Agents: make([]*models.Agent, 0),
	}

	var rows pgx.Rows
	if rows, err = t.Query(listAgentsSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		agent := &models.Agent{}
		if err = agent.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Agents = append(out.Agents, agent)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	createAgentSQL = "INSERT INTO agents (id, name, description, slug, created, modified) VALUES ($1, $2, $3, $4, $5, $6)"
)

func (t *Tx) CreateAgent(in *models.Agent) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	// This might not be the right place to do this work ...
	in.ID = ulid.MakeSecure()
	in.Created = time.Now()
	in.Modified = in.Created

	if in.Slug == "" {
		in.Slug = slugify.Slugify(in.Name)
	}

	if _, err = t.Exec(createAgentSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	agentExistsByIDSQL   = "SELECT id FROM agents WHERE id = $1"
	agentExistsBySlugSQL = "SELECT id FROM agents WHERE slug = $1"
)

func (t *Tx) AgentExists(identifier any) (out ulid.ULID, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return out, errors.ErrMissingID
		}

		stmt = agentExistsByIDSQL
		arg = v
	case string:
		if v == "" {
			return out, errors.ErrMissingID
		}

		stmt = agentExistsBySlugSQL
		arg = v
	default:
		return out, errors.ErrInvalidIdentifier
	}

	if err = t.QueryRow(stmt, arg).Scan(&out); err != nil {
		return out, dbe(err)
	}

	return out, nil
}

const (
	retrieveAgentByIDSQL   = "SELECT id, name, description, slug, created, modified FROM agents WHERE id = $1"
	retrieveAgentBySlugSQL = "SELECT id, name, description, slug, created, modified FROM agents WHERE slug = $1"
)

func (t *Tx) RetrieveAgent(identifier any) (out *models.Agent, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil, errors.ErrMissingID
		}

		stmt = retrieveAgentByIDSQL
		arg = v
	case string:
		if v == "" {
			return nil, errors.ErrMissingID
		}

		stmt = retrieveAgentBySlugSQL
		arg = v
	default:
		return nil, errors.ErrInvalidIdentifier
	}

	out = &models.Agent{}
	if err = out.Scan(t.QueryRow(stmt, arg)); err != nil {
		return nil, dbe(err)
	}

	return out, nil

}

const (
	updateAgentSQL = "UPDATE agents SET name=$2, description=$3, slug=$4, modified=$5 WHERE id=$1"
)

func (t *Tx) UpdateAgent(in *models.Agent) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	// TODO: is this the right place to make data changes?
	in.Modified = time.Now()

	if in.Slug == "" {
		in.Slug = slugify.Slugify(in.Name)
	}

	var result pgconn.CommandTag
	if result, err = t.Exec(updateAgentSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteAgentSQL = "DELETE FROM agents WHERE id=$1"
)

func (t *Tx) DeleteAgent(agentID ulid.ULID) (err error) {
	if agentID.IsZero() {
		return errors.ErrMissingID
	}

	var result pgconn.CommandTag
	if result, err = t.Exec(deleteAgentSQL, agentID); err != nil {
		return dbe(err)
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Agent Store Methods
//===========================================================================

func (s *Store) ListAgents(ctx context.Context, page *models.ULIDCursor) (out *models.AgentPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListAgents(page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateAgent(ctx context.Context, in *models.Agent) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateAgent(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) AgentExists(ctx context.Context, identifier any) (agentID ulid.ULID, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return ulid.Zero, err
	}
	defer tx.Rollback()

	if agentID, err = tx.AgentExists(identifier); err != nil {
		return ulid.Zero, err
	}

	if err = tx.Commit(); err != nil {
		return ulid.Zero, err
	}
	return agentID, nil
}

func (s *Store) RetrieveAgent(ctx context.Context, identifier any) (out *models.Agent, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveAgent(identifier); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateAgent(ctx context.Context, in *models.Agent) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateAgent(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteAgent(ctx context.Context, agentID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteAgent(agentID); err != nil {
		return err
	}

	return tx.Commit()
}
