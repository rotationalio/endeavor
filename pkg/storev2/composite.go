package store

// Composite-key store helpers for junction and other multi-column primary-key tables.
//
// Junction models have no single id column; tidal.CRUD assumes an id for Retrieve
// and Delete. Composite wraps tidal.CRUD and builds multi-column WHERE clauses
// from the key columns passed to [NewComposite]. Update builds SET from
// Params(model.Update) and requires every key column to appear there.
//
// This is a temporary storev2 helper. When tidal grows first-class composite-key
// support, replace these wrappers and delete this file.
//
// Usage:
//
//	var taskTestCases = NewComposite[*models.TaskTestCase]("task_test_cases", "task_id", "test_case_id")
//	row, err := taskTestCases.Retrieve(tx,
//	    sql.Named("task_id", taskID),
//	    sql.Named("test_case_id", testCaseID),
//	)

import (
	"database/sql"
	"fmt"
	"strings"

	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/model"
)

// Composite runs list/create/retrieve/update/delete for tables keyed by multiple columns.
type Composite[M model.Model] struct {
	*tidal.CRUD[M]
	retrieveQuery string
	deleteQuery   string
	updateQuery   string
	updateIndexes []int
	keys          []string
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

	keys = append([]string(nil), keys...)
	where := compositeWhere(keys)
	crud := tidal.New[M](table)
	updateQuery, updateIndexes := compositeUpdateQuery(crud, table, keys, where)

	return &Composite[M]{
		CRUD:          crud,
		keys:          keys,
		retrieveQuery: crud.Queries.Retrieve + where,
		deleteQuery:   crud.Queries.Delete + where,
		updateQuery:   updateQuery,
		updateIndexes: updateIndexes,
	}
}

// Keys returns the composite key column names.
func (c *Composite[M]) Keys() []string {
	return append([]string(nil), c.keys...)
}

// Retrieve loads the row matching all key columns.
func (c *Composite[M]) Retrieve(tx conn.Tx, keys ...sql.NamedArg) (m M, err error) {
	if err = c.checkKeys(keys); err != nil {
		return m, err
	}
	m = model.Make[M]()
	err = m.Scan(model.Retrieve, tx.QueryRow(c.retrieveQuery, keys...))
	return m, err
}

// Update saves mutable columns on the row matching all key columns.
func (c *Composite[M]) Update(tx conn.Tx, m M) error {
	if prepare, ok := any(m).(model.Preparer); ok {
		prepare.Prepare(model.Update)
	}
	if validator, ok := any(m).(model.Validator); ok {
		if err := validator.Validate(model.Update); err != nil {
			return err
		}
	}

	if c.updateQuery == "" {
		return fmt.Errorf("store: composite %v: update has no mutable fields", c.keys)
	}

	execParams := make([]sql.NamedArg, len(c.updateIndexes))
	params := m.Params(model.Update)
	for i, index := range c.updateIndexes {
		execParams[i] = params[index]
	}

	result, err := tx.Exec(c.updateQuery, execParams...)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return eerrors.TidalErrNotFound
	}
	return nil
}

// Delete removes the row matching all key columns.
func (c *Composite[M]) Delete(tx conn.Tx, keys ...sql.NamedArg) (sql.Result, error) {
	if err := c.checkKeys(keys); err != nil {
		return nil, err
	}
	query := c.deleteQuery
	return tx.Exec(query, keys...)
}

//=============================================================================
// Helper Functions
//=============================================================================

// compositeWhere builds a WHERE clause for the given keys.
func compositeWhere(keys []string) string {
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + " = :" + k
	}
	return strings.Join(parts, " AND ")
}

// compositeUpdateQuery builds the UPDATE query and argument order used by [Composite.Update].
func compositeUpdateQuery[M model.Model](crud *tidal.CRUD[M], table string, keys []string, where string) (string, []int) {
	fields, placeholders := crud.Params(model.Update)

	keySet := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		keySet[k] = struct{}{}
	}

	setters := make([]string, 0, len(fields))
	argIndexes := make([]int, 0, len(fields))
	fieldIndexes := make(map[string]int, len(fields))
	for i, field := range fields {
		fieldIndexes[field] = i
		if _, isKey := keySet[field]; isKey {
			continue
		}
		setters = append(setters, field+"="+placeholders[i])
		argIndexes = append(argIndexes, i)
	}

	if len(setters) == 0 {
		return "", nil
	}

	for _, key := range keys {
		index, ok := fieldIndexes[key]
		if !ok {
			panic(fmt.Sprintf("store: composite %v: update missing key param %q", keys, key))
		}
		argIndexes = append(argIndexes, index)
	}
	return fmt.Sprintf("UPDATE %s SET %s WHERE %s", table, strings.Join(setters, ", "), where), argIndexes
}

// checkKeys checks that the given keys match the expected keys.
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
