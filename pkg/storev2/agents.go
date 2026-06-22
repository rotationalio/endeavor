package store

// Implements store and transaction operations for the Agent model.

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var agents *tidal.CRUD[*models.Agent] = tidal.New[*models.Agent]("agents")

//===========================================================================
// SQL Statements
//===========================================================================

const (
	agentExistsSQL = "SELECT id FROM agents WHERE %s = :%s"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListAgents(filter filter.ListFilter) (tidal.Cursor[*models.Agent], error) {
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.ListAgents(filter)
	}
	return agents.List(tx.Tx, filter)
}

func (tx *Txn) CreateAgent(agent *models.Agent) (sql.Result, error) {
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.CreateAgent(agent)
	}
	var err error
	if agent.Slug, err = tx.uniqueSlug(agent.Name, agent.Slug, "agents"); err != nil {
		return nil, err
	}
	return agents.Create(tx.Tx, agent)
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

// RetrieveAgent returns an agent by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) RetrieveAgent(ulidOrSlug any) (*models.Agent, error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return nil, err
	}
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.RetrieveAgent(arg)
	}
	return agents.Retrieve(tx.Tx, arg)
}

func (tx *Txn) UpdateAgent(agent *models.Agent) error {
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.UpdateAgent(agent)
	}
	var err error
	if agent.Slug, err = tx.uniqueSlug(agent.Name, agent.Slug, "agents"); err != nil {
		return err
	}
	return agents.Update(tx.Tx, agent)
}

// DeleteAgent deletes an agent by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) DeleteAgent(ulidOrSlug any) (sql.Result, error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return nil, err
	}
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.DeleteAgent(arg)
	}
	return agents.Delete(tx.Tx, arg)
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
		_, err := tx.CreateAgent(agent)
		return err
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
