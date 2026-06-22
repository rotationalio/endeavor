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
	"go.rtnl.ai/x/randstr"
	"go.rtnl.ai/x/slugify"
)

var agents *tidal.CRUD[*models.Agent] = tidal.New[*models.Agent]("agents")

//===========================================================================
// SQL Statements
//===========================================================================

const (
	agentExistsSQL     = "SELECT id FROM agents WHERE %s = :%s"
	agentSlugExistsSQL = "SELECT EXISTS(SELECT 1 FROM agents WHERE slug = :slug)"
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
	if agent.Slug == "" {
		slug, err := tx.slugifyAgent(agent.Name)
		if err != nil {
			return nil, err
		}
		agent.Slug = slug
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

	if err = tx.QueryRow(fmt.Sprintf(agentExistsSQL, arg.Name, arg.Name), arg).Scan(&uid); err != nil {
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
	if agent.Slug == "" {
		slug, err := tx.slugifyAgent(agent.Name)
		if err != nil {
			return err
		}
		agent.Slug = slug
	}
	return agents.Update(tx.Tx, agent)
}

func (tx *Txn) DeleteAgent(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(AgentStore); ok {
		return b.DeleteAgent(sql.NamedArg{Name: "id", Value: id})
	}
	return agents.Delete(tx.Tx, sql.NamedArg{Name: "id", Value: id})
}

// slugifyAgent returns a globally unique agent slug for title, retrying with a
// random suffix when the base slug is already taken.
func (tx *Txn) slugifyAgent(name string) (string, error) {
	if name == "" {
		return "", errors.ErrEmptySlug
	}

	slug := slugify.Slugify(name)
	exists, err := tx.agentSlugExists(slug)
	if err != nil {
		return "", err
	}
	if !exists {
		return slug, nil
	}

	for range 3 {
		slug = slugify.Slugify(name + " " + randstr.Alpha(4))
		exists, err = tx.agentSlugExists(slug)
		if err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
	}

	return "", errors.ErrSlugConstraint
}

// agentSlugExists checks if a slug exists in the database by querying the
// agents table for the slug.
func (tx *Txn) agentSlugExists(slug string) (bool, error) {
	var exists bool
	if err := tx.QueryRow(agentSlugExistsSQL, sql.Named("slug", slug)).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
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
