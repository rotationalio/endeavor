package store

// Composite-key store helpers for junction tables.
//
// Junction models have no single id column; tidal.CRUD assumes an id for Retrieve
// and Delete. Composite wraps tidal.CRUD and builds multi-column WHERE clauses
// from the key columns passed to [NewComposite].
//
// This is a temporary storev2 helper. When tidal grows first-class composite-key
// support, replace these wrappers and delete this file.
//
// Usage:
//
//	var taskTestCases = NewComposite[*models.TaskTestCase]("task_test_cases", "task_id", "test_case_id")
//	row, err := taskTestCases.Retrieve(tx,
//	    sql.Named("task_id", taskID),
//	    sql.Named("task_case_id", testCaseID),
//	)

import (
	"database/sql"
	"fmt"
	"strings"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/model"
)

// Composite runs list/create/retrieve/delete for tables keyed by multiple columns.
type Composite[M model.Model] struct {
	*tidal.CRUD[M]
	keys []string
}

// NewComposite builds store helpers for table. keys are the composite primary-key columns
// in the order used for Retrieve and Delete argument validation. Panics if no keys
// are provided.
func NewComposite[M model.Model](table string, keys ...string) *Composite[M] {
	if len(keys) == 0 {
		// These should be created by hard-coding the keys into the store
		// implementation, so a panic is appropriate; if this is ever used
		// with dynamic keys, then refactor it to return an error instead.
		panic("store: composite requires at least one key column")
	}
	return &Composite[M]{
		CRUD: tidal.New[M](table),
		keys: keys,
	}
}

// Keys returns the composite key column names.
func (c *Composite[M]) Keys() []string {
	return c.keys
}

// Retrieve loads the row matching all key columns.
func (c *Composite[M]) Retrieve(tx conn.Tx, keys ...sql.NamedArg) (m M, err error) {
	if err = c.checkKeys(keys); err != nil {
		return m, err
	}
	m = model.Make[M]()
	query := c.CRUD.Queries.Retrieve + compositeWhere(c.keys)
	err = m.Scan(model.Retrieve, tx.QueryRow(query, keys...))
	return m, err
}

// Delete removes the row matching all key columns.
func (c *Composite[M]) Delete(tx conn.Tx, keys ...sql.NamedArg) (sql.Result, error) {
	if err := c.checkKeys(keys); err != nil {
		return nil, err
	}
	query := c.CRUD.Queries.Delete + compositeWhere(c.keys)
	return tx.Exec(query, keys...)
}

// Builds a WHERE clause for the given keys.
func compositeWhere(keys []string) string {
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + " = :" + k
	}
	return strings.Join(parts, " AND ")
}

// Checks that the given keys match the expected keys.
func (c *Composite[M]) checkKeys(got []sql.NamedArg) error {
	if len(got) != len(c.keys) {
		return fmt.Errorf("store: composite %v: got %d key args, want %d", c.keys, len(got), len(c.keys))
	}
	for i, want := range c.keys {
		if got[i].Name != want {
			return fmt.Errorf("store: composite key %q: got named arg %q", want, got[i].Name)
		}
	}
	return nil
}
