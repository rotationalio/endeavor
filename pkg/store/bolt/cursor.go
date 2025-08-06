package bolt

import (
	bolt "go.etcd.io/bbolt"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

// PageCursor returns a cursor for iterating over a single page of results in a Bolt
// bucket.
type PageCursor struct {
	cursor   *bolt.Cursor
	page     *models.ULIDCursor
	key      []byte
	value    []byte
	seek     []byte
	forwards bool
}

// Create a new PageCursor. The caller should provide an end index for forwards
// pagination or a start index for backwards pagination. Otherwise, the default
// behavior is forwards pagination.
func NewPageCursor(bucket *bolt.Bucket, page *models.ULIDCursor) *PageCursor {
	pc := &PageCursor{
		page:   page,
		cursor: bucket.Cursor(),
	}

	// If no page is provided then iterate over the entire bucket
	switch {
	case page == nil:
		pc.forwards = true
	case page.EndIndex.IsZero() && !page.StartIndex.IsZero():
		pc.seek = page.StartIndex[:]
		pc.forwards = false
	default:
		pc.seek = page.EndIndex[:]
		pc.forwards = true
	}
	return pc
}

// Advance the cursor and return true if there is a next object in the page.
func (pc *PageCursor) Next() bool {
	switch {
	case pc.key == nil && pc.seek != nil:
		// We need to seek to the first object
		pc.key, pc.value = pc.cursor.Seek(pc.seek)
	case pc.forwards:
		pc.key, pc.value = pc.cursor.Next()
	default:
		pc.key, pc.value = pc.cursor.Prev()
	}

	return pc.key != nil
}

// Returns the value at the current cursor.
func (pc *PageCursor) Value() []byte {
	return pc.value
}
