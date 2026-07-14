//go:build endeavor_horizon_runner

// FIXME: (endeavor-horizon-runner) enable and update this DB exporter when the
// Endeavor Horizon runner is implemented.

package db

import (
	"context"
	"database/sql"
	"fmt"
	"iter"

	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
)

// Exporter wraps a read transaction to the Endeavor database to export agents and
// transactions to an import destination such as a file.
// TODO: exporter tests from a mock store.
type Exporter struct {
	tx  txn.Txn
	err error
	ctx context.Context
}

func NewExporter(ctx context.Context, store store.Store) (e *Exporter, err error) {
	e = &Exporter{ctx: ctx}
	if e.tx, err = store.Begin(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, fmt.Errorf("could not begin read transaction: %w", err)
	}
	return e, nil
}

var _ horizon.Exporter = (*Exporter)(nil)

func (e *Exporter) Close() error {
	// If there is an error, rollback the transaction.
	if e.err != nil {
		return e.tx.Rollback()
	}
	return e.tx.Commit()
}

// Agents reads the agents from the database and yields them to the caller.
// TODO: be able to filter or list the agents to export.
func (e *Exporter) Agents() iter.Seq[*horizon.Agent] {
	// There is already an error, do not attempt to load the agents.
	if e.err != nil {
		return empty[*horizon.Agent]()
	}

	// Avoid a nil panic if there is no transaction.
	if e.tx == nil {
		e.err = ErrTransactionNotStarted
		return empty[*horizon.Agent]()
	}

	// Create a database cursor to iterate over the agents.
	// TODO: Handle pagination or implement streaming reads over the database.
	var page *models.AgentPage
	if page, e.err = e.tx.ListAgents(nil); e.err != nil {
		return empty[*horizon.Agent]()
	}

	return func(yield func(*horizon.Agent) bool) {
		for _, agent := range page.Agents {
			// TODO: Unify database models and horizon models.
			out := &horizon.Agent{
				ID:          agent.ID,
				Slug:        agent.Slug,
				Name:        agent.Name,
				Description: agent.Description,
			}

			if !yield(out) {
				break
			}
		}
	}
}

// Tasks reads the tasks from the database and yields them to the caller.
// TODO: be able to filter or list the tasks to export.
func (e *Exporter) Tasks() iter.Seq[*horizon.Task] {
	// There is already an error, do not attempt to load the agents.
	if e.err != nil {
		return empty[*horizon.Task]()
	}

	// Avoid a nil panic if there is no transaction.
	if e.tx == nil {
		e.err = ErrTransactionNotStarted
		return empty[*horizon.Task]()
	}

	// Create a database cursor to iterate over the tasks.
	// TODO: Do not start by querying the agents, but instead iterate over all the tasks.
	// TODO: Handle pagination or implement streaming reads over the database.
	// NOTE: in order to use the current store interface, we need to query the agents first.
	var page *models.AgentPage
	if page, e.err = e.tx.ListAgents(nil); e.err != nil {
		return empty[*horizon.Task]()
	}

	return func(yield func(*horizon.Task) bool) {
		for _, agent := range page.Agents {
			// TODO: Handle pagination or implement streaming reads over the database.
			var page *models.TaskPage
			if page, e.err = e.tx.ListTasks(agent.ID, nil); e.err != nil {
				return
			}

			for _, task := range page.Tasks {
				// TODO: Unify database models and horizon models.
				// TODO: Handle task state from the promoted experiments.
				out := &horizon.Task{
					ID:          task.ID,
					Slug:        task.Slug,
					Name:        task.Name,
					Description: task.Description,
				}

				if !yield(out) {
					return
				}
			}
		}
	}
}

func (e *Exporter) Err() error {
	return e.err
}

//============================================================================
// Helper Functions
//============================================================================

// Return an empty sequence of the given type.
func empty[T any]() iter.Seq[T] {
	return func(yield func(T) bool) {}
}
