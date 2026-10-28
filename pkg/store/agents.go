package store

// Implements store and transaction operations for the Agent model.

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	agentTable        = "agents"
	agentExistsSQL    = "SELECT id FROM agents WHERE %s = :%s"
	agentTaskCountSQL = "SELECT COUNT(*) AS task_count, COUNT(DISTINCT CASE WHEN status = 'deployed' THEN id END) AS deployed_task_count FROM tasks WHERE agent_id = :id"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListAgents(filter filter.ListFilter) (tidal.Cursor[*models.Agent], error) {
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.ListAgents(filter)
	}
	return crud.Agents.List(tx.Tx, filter)
}

func (tx *Txn) CreateAgent(agent *models.Agent) (_ sql.Result, err error) {
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.CreateAgent(agent)
	}

	if agent.Slug, err = tx.uniqueSlug(agent.Name, agent.Slug, agentTable, agent.ID); err != nil {
		return nil, err
	}

	return crud.Agents.Create(tx.Tx, agent)
}

// AgentExists checks whether an agent exists and returns its ULID.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) AgentExists(ulidOrSlug any) (uid ulid.ULID, err error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return ulid.Zero, err
	}
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.AgentExists(arg)
	}
	if err = tx.QueryRow(fmt.Sprintf(agentExistsSQL, arg.Name, arg.Name), arg).Scan(&uid); err != nil {
		return ulid.Zero, err
	}
	return uid, nil
}

func (tx *Txn) RetrieveAgentInfo(agent *models.Agent) (info *models.AgentInfo, err error) {
	info = &models.AgentInfo{}
	if err = tx.QueryRow(agentTaskCountSQL, sql.Named("id", agent.ID)).Scan(&info.TaskCount, &info.DeployedTaskCount); err != nil {
		return nil, err
	}

	if !agent.UsageID.Valid {
		return info, nil
	}

	var usage *models.Usage
	if usage, err = tx.RetrieveUsage(agent.UsageID.ULID); err != nil {
		return nil, err
	}
	info.TokenCount = sql.NullInt64{Int64: usage.TotalTokens.Total(), Valid: true}
	info.TotalCost = sql.NullFloat64{Float64: usage.APICost.Total(), Valid: true}

	return info, nil
}

// RetrieveAgent returns an agent by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) RetrieveAgent(ulidOrSlug any) (agent *models.Agent, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(AgentStore); ok {
		return b.RetrieveAgent(arg)
	}

	if agent, err = crud.Agents.Retrieve(tx.Tx, arg); err != nil {
		return nil, err
	}

	// Retrieve the agent info.
	if agent.Info, err = tx.RetrieveAgentInfo(agent); err != nil {
		return nil, err
	}

	// Retrieve the BAO if it exists.
	if agent.BAOID.Valid {
		if agent.BAO, err = tx.RetrieveBAO(agent.BAOID.ULID); err != nil {
			return nil, err
		}
	}

	return agent, nil
}

func (tx *Txn) UpdateAgent(agent *models.Agent) (err error) {
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.UpdateAgent(agent)
	}

	if agent.Slug, err = tx.uniqueSlug(agent.Name, agent.Slug, agentTable, agent.ID); err != nil {
		return err
	}

	// Check if we need to create or update the BAO.
	if agent.BAOID.Valid {
		agent.BAO.ID = agent.BAOID.ULID
		agent.BAO.AgentID = ulid.NullULID{ULID: agent.ID, Valid: true}
		if err = tx.UpdateBAO(agent.BAO); err != nil {
			return err
		}
	} else if agent.BAO != nil {
		agent.BAO.AgentID = ulid.NullULID{ULID: agent.ID, Valid: true}
		if _, err = tx.CreateBAO(agent.BAO); err != nil {
			return err
		}
		agent.BAOID = ulid.NullULID{ULID: agent.BAO.ID, Valid: true}
	}

	return crud.Agents.Update(tx.Tx, agent)
}

// DeleteAgent deletes an agent by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) DeleteAgent(ulidOrSlug any) (_ sql.Result, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(AgentStore); ok {
		return b.DeleteAgent(arg)
	}

	return crud.Agents.Delete(tx.Tx, arg)
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListAgents method return a tidal.Page[*models.Agent] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of agents.
func (s *Store) ListAgents(ctx context.Context, filter filter.ListFilter) (out []*models.Agent, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Agent]
		if cursor, terr = tx.ListAgents(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateAgent(ctx context.Context, agent *models.Agent) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		if agent.BAO == nil {
			_, err := tx.CreateAgent(agent)
			return err
		}

		// Create the agent before its BAO to satisfy the agent_id foreign key,
		// then persist the association in the same transaction.
		bao := *agent.BAO
		agent.BAO = nil
		if _, err := tx.CreateAgent(agent); err != nil {
			agent.BAO = &bao
			return err
		}
		agent.BAO = &bao
		return tx.UpdateAgent(agent)
	})
}

// AgentExists checks whether an agent exists and returns its ULID.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) AgentExists(ctx context.Context, ulidOrSlug any) (uid ulid.ULID, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		uid, terr = tx.AgentExists(ulidOrSlug)
		return terr
	})
	return uid, err
}

// RetrieveAgent returns an agent by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) RetrieveAgent(ctx context.Context, ulidOrSlug any) (agent *models.Agent, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		agent, terr = tx.RetrieveAgent(ulidOrSlug)
		return terr
	})
	return agent, err
}

func (s *Store) UpdateAgent(ctx context.Context, agent *models.Agent) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateAgent(agent)
	})
}

// DeleteAgent deletes an agent by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) DeleteAgent(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteAgent(ulidOrSlug)
		return err
	})
}
