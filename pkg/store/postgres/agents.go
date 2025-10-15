package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/randstr"
	"go.rtnl.ai/x/slugify"
)

//===========================================================================
// Agent Transaction Methods
//===========================================================================

const (
	listAgentsSQL = "SELECT id, name, description, slug, bao_id, created, modified FROM agents"
)

func (t *Tx) ListAgents(page *models.ULIDCursor) (out *models.AgentPage, err error) {
	// TODO: Handle pagination
	out = &models.AgentPage{
		Agents: make([]*models.Agent, 0),
	}

	var rows *sql.Rows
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
	createAgentSQL    = "INSERT INTO agents (id, name, description, slug, bao_id, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7)"
	createAgentBAOSQL = "UPDATE agents SET bao_id=$1 WHERE id=$2"
)

func (t *Tx) CreateAgent(in *models.Agent) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	// Before prepare (which will slugify the agent title without uniqueness checks); perform the unique slug creation.
	if in.Slug == "" {
		if in.Slug, err = t.SlugifyAgent(in.Name); err != nil {
			return err
		}
	}

	// Prepare the agent to insert into the database.
	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createAgentSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	// Create the BAO if it was provided
	if bao, _ := in.BAO(); bao != nil {
		bao.AgentID = ulid.NullULID{ULID: in.ID, Valid: true}
		if err = t.CreateBAO(bao); err != nil {
			return err
		}

		// Update the agent with the new BAO ID
		if _, err = t.Exec(createAgentBAOSQL, bao.ID, in.ID); err != nil {
			return dbe(err)
		}

		// Make sure the internal model has the correct reference
		if err = in.SetBAO(bao); err != nil {
			return err
		}
	}

	return nil
}

const (
	agentExistsByIDSQL   = "SELECT id FROM agents WHERE id = $1"
	agentExistsBySlugSQL = "SELECT id FROM agents WHERE slug = $1"
)

func (t *Tx) AgentExists(identifier any) (agentID ulid.ULID, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return agentID, errors.ErrMissingID
		}

		stmt = agentExistsByIDSQL
		arg = v
	case string:
		if v == "" {
			return agentID, errors.ErrMissingID
		}

		stmt = agentExistsBySlugSQL
		arg = v
	default:
		return agentID, errors.ErrInvalidIdentifier
	}

	if err = t.QueryRow(stmt, arg).Scan(&agentID); err != nil {
		return agentID, dbe(err)
	}

	return agentID, nil
}

const (
	agentSlugExistsSQL = "SELECT COUNT(id) AS exists FROM agents WHERE slug=$1"
)

// This is a transaction-only method to generate a unique slug from an agent title,
// checking the database to make sure the slug does not exist. The agent title is
// slugified, and if that does not exist in the database, it is returned. If it does
// exist, then an alpha suffix is added to the slug until a unique slug is found (three
// attempts maximum).
//
// NOTE: it would be easy to adapt to this add a numeric suffix instead, counting up,
// e.g. "-1", "-2", etc. But we're prefering the alpha suffix for now.
func (t *Tx) SlugifyAgent(title string) (slug string, err error) {
	if title == "" {
		return "", errors.ErrEmptySlug
	}

	// Create a closure for executing the slug existence check
	var exists bool
	checkSlugExists := func() {
		var count int
		if err = t.QueryRow(agentSlugExistsSQL, slug).Scan(&count); err != nil {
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
		return slug, nil
	}

	// Try adding an alpha suffix up to three times
	for range 3 {
		slug = slugify.Slugify(title + " " + randstr.Alpha(4))
		checkSlugExists()
		if err != nil {
			return "", err
		} else if !exists {
			return slug, nil
		}
	}

	return "", errors.ErrSlugConstraint
}

const (
	retrieveAgentByIDSQL   = "SELECT id, name, description, slug, bao_id, created, modified FROM agents WHERE id = $1"
	retrieveAgentBySlugSQL = "SELECT id, name, description, slug, bao_id, created, modified FROM agents WHERE slug = $1"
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

	// Retrieve the BAO if it exists
	if out.BAOID.Valid {
		var bao *models.BAO
		if bao, err = t.RetrieveBAO(out.BAOID.ULID); err != nil {
			return nil, err
		}

		if err = out.SetBAO(bao); err != nil {
			return nil, err
		}
	}
	return out, nil

}

const (
	updateAgentSQL = "UPDATE agents SET name=$1, description=$2, slug=$3, bao_id=$4, modified=$5 WHERE id=$6"
)

func (t *Tx) UpdateAgent(in *models.Agent) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	// Handle the BAO if it was provided
	var baoID ulid.ULID
	if baoID, err = t.BAOExists(in.ID, ulid.Zero); err != nil && !errors.Is(err, errors.ErrNotFound) {
		return err
	}

	// If the agent has a BAO assigned, we need to ensure the provided BAO matches.
	// TODO: if the baoID is zero then it was deleted from the database; but how?
	if in.BAOID.Valid && in.BAOID.ULID != baoID {
		return errors.Join(errors.ErrConstraint, errors.New("the provided BAO does not match the one assigned to the agent"))
	}

	// Ensure the BAO ID is set on the model
	in.BAOID = ulid.NullULID{ULID: baoID, Valid: !baoID.IsZero()}

	// NOTE: if the BAO is nil then it is ignored, even if it exists in the database.
	// E.g. setting the BAO to nil on the agent will not delete it from the database.
	if bao, _ := in.BAO(); bao != nil {
		// Create the BAO if it does not exist
		if !in.BAOID.Valid {
			bao.AgentID = ulid.NullULID{ULID: in.ID, Valid: true}
			if err = t.CreateBAO(bao); err != nil {
				return err
			}

			in.BAOID = ulid.NullULID{ULID: bao.ID, Valid: true}
			if err = in.SetBAO(bao); err != nil {
				return err
			}
		} else {
			// Otherwise update the BAO if it exists
			bao.ID = in.BAOID.ULID
			if err = t.UpdateBAO(bao); err != nil {
				return err
			}

			if err = in.SetBAO(bao); err != nil {
				return err
			}
		}
	}

	// Before prepare (which will slugify the agent title without uniqueness checks); perform the unique slug creation.
	if in.Slug == "" {
		if in.Slug, err = t.SlugifyAgent(in.Name); err != nil {
			return err
		}
	}

	// Prepare the agent to update in the database.
	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateAgentSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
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

	var result sql.Result
	if result, err = t.Exec(deleteAgentSQL, agentID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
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
