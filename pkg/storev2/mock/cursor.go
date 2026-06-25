package mock

import (
	"errors"

	"go.rtnl.ai/tidal"
)

// SliceCursor returns an in-memory tidal cursor over rows.
//
// Example:
//
//	backend.OnListCofferKeys = func(filter.ListFilter) (tidal.Cursor[*models.CofferKey], error) {
//		rows := []*models.CofferKey{liveKeyRow(t, "", lck)}
//		return mock.SliceCursor(rows), nil
//	}
//
// TODO: move this to tidal?
func SliceCursor[M tidal.Model](rows []M) tidal.Cursor[M] {
	cp := append([]M(nil), rows...)
	return &sliceCursor[M]{rows: cp, idx: -1}
}

// sliceCursor is an in-memory [tidal.Cursor] implementation for tests.
type sliceCursor[M tidal.Model] struct {
	rows []M
	idx  int
}

// Next advances the cursor by one row.
func (c *sliceCursor[M]) Next() bool {
	if c.idx+1 >= len(c.rows) {
		return false
	}
	c.idx++
	return true
}

// Model returns the current row from the cursor.
func (c *sliceCursor[M]) Model() (M, error) {
	if c.idx < 0 || c.idx >= len(c.rows) {
		var zero M
		return zero, errors.New("cursor not positioned")
	}
	return c.rows[c.idx], nil
}

// List returns all rows currently buffered by the cursor.
func (c *sliceCursor[M]) List() ([]M, error) {
	return append([]M(nil), c.rows...), nil
}

// Close closes the cursor. sliceCursor always returns nil as this is a no-op.
func (c *sliceCursor[M]) Close() error {
	return nil
}

// CloseRows closes rows for cursor reuse. sliceCursor always returns nil as
// this is a no-op.
func (c *sliceCursor[M]) CloseRows() error {
	return nil
}

// Err returns the cursor error state. sliceCursor always returns nil as this is a no-op.
func (c *sliceCursor[M]) Err() error {
	return nil
}
