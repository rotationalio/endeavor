package store

// Implements store and transaction operations for the Agent model.

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var agents *tidal.CRUD[*models.Agent] = tidal.New[*models.Agent]("agents")

//===========================================================================
// SQL Statements
//===========================================================================

const agentExistsSQL = "SELECT id FROM agents WHERE %s=:id"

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
	return agents.Create(tx.Tx, agent)
}

// AgentExists checks if an agent exists by its ULID or string slug, returning the ULID.
func (tx *Txn) AgentExists(id any) (uid ulid.ULID, err error) {
	arg := sql.NamedArg{Value: id}
	switch v := id.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return ulid.Zero, errors.ErrMissingID
		}
		arg.Name = "id"
	case string:
		if v == "" {
			return ulid.Zero, errors.ErrMissingID
		}
		arg.Name = "slug"
	default:
		return ulid.Zero, errors.ErrInvalidIdentifier
	}

	if b, ok := tx.Tx.(AgentStore); ok {
		return b.AgentExists(arg)
	}

	if err = tx.QueryRow(fmt.Sprintf(agentExistsSQL, arg.Name), arg).Scan(&uid); err != nil {
		return ulid.Zero, err
	}
	return uid, nil
}

// RetrieveAgent retrieves an agent by its ULID or string slug.
func (tx *Txn) RetrieveAgent(id any) (*models.Agent, error) {
	arg := sql.NamedArg{Value: id}
	switch id.(type) {
	case ulid.ULID:
		arg.Name = "id"
	case string:
		arg.Name = "slug"
	default:
		return nil, errors.ErrInvalidIdentifier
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
	return agents.Update(tx.Tx, agent)
}

func (tx *Txn) DeleteAgent(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.DeleteAgent(sql.NamedArg{Name: "id", Value: id})
	}
	return agents.Delete(tx.Tx, sql.NamedArg{Name: "id", Value: id})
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

// AgentExists checks if an agent exists by its ULID or string slug, returning the ULID.
func (s *Store) AgentExists(ctx context.Context, id any) (uid ulid.ULID, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		uid, terr = tx.AgentExists(id)
		return terr
	})
	return uid, err
}

// RetrieveAgent retrieves an agent by its ULID or string slug.
func (s *Store) RetrieveAgent(ctx context.Context, id any) (agent *models.Agent, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		agent, terr = tx.RetrieveAgent(id)
		return terr
	})
	return agent, err
}

func (s *Store) UpdateAgent(ctx context.Context, agent *models.Agent) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateAgent(agent)
	})
}

func (s *Store) DeleteAgent(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteAgent(id)
		return err
	})
}
