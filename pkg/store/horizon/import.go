package horizon

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
)

// Importer wraps a write transaction to the Endeavor database to import agents and
// tasks from an exported source such as a file.
// TODO: importer tests from a mock store.
type Importer struct {
	tx  *store.Txn
	err error
	ctx context.Context
}

var _ horizon.Importer = (*Importer)(nil)

func NewImporter(ctx context.Context, store store.Store) (i *Importer, err error) {
	i = &Importer{ctx: ctx}
	if i.tx, err = store.Begin(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		return nil, fmt.Errorf("could not begin write transaction: %w", err)
	}
	return i, nil
}

func (i *Importer) Close() error {
	// If there is an error, rollback the transaction.
	if i.err != nil {
		return i.tx.Rollback()
	}
	return i.tx.Commit()
}

func (i *Importer) Agent(agents ...*horizon.Agent) error {
	// There is already an error, do not attempt to import the agents.
	if i.err != nil {
		return i.err
	}

	// Avoid a nil panic if there is no transaction.
	if i.tx == nil {
		i.err = ErrTransactionNotStarted
		return i.err
	}

	for _, agent := range agents {
		// TODO: Unify database models and horizon models.
		// TODO: Handle environments defined by the agent.
		in := &models.Agent{
			BaseModel: tidal.BaseModel{
				ID: agent.ID,
			},
			Slug:        agent.Slug,
			Name:        agent.Name,
			Description: sql.NullString{String: agent.Description, Valid: agent.Description != ""},
		}

		if _, i.err = i.tx.CreateAgent(in); i.err != nil {
			return i.err
		}
	}

	return nil
}

func (i *Importer) Task(tasks ...*horizon.Task) error {
	// There is already an error, do not attempt to import the agents.
	if i.err != nil {
		return i.err
	}

	// Avoid a nil panic if there is no transaction.
	if i.tx == nil {
		i.err = ErrTransactionNotStarted
		return i.err
	}

	for _, task := range tasks {
		// TODO: Unify database models and horizon models.
		// TODO: Handle task state from the promoted experiments.
		// TODO: Ensure the task is associated with an agent.
		in := &models.Task{
			BaseModel: tidal.BaseModel{
				ID: task.ID,
			},
			Slug:        task.Slug,
			Name:        task.Name,
			Description: sql.NullString{String: task.Description, Valid: task.Description != ""},
		}

		if _, i.err = i.tx.CreateTask(in); i.err != nil {
			return i.err
		}
	}

	return nil
}
