package bolt

import (
	"github.com/rotationalio/endeavor/pkg/store/models"
	bolt "go.etcd.io/bbolt"
)

// PageCursor returns a cursor for iterating over a single page of results in a Bolt
// bucket.
type PageCursor struct {
	cursor   *bolt.Cursor
	page     *models.ULIDCursor
	key      []byte
	value    []byte
	forwards bool
}

// Create a new PageCursor. The caller should provide an end index for forwards
// pagination or a start index for backwards pagination. Otherwise, the default
// behavior is forwards pagination.
func NewPageCursor(bucket *bolt.Bucket, page *models.ULIDCursor) *PageCursor {
	pc := &PageCursor{
		page: page,
	}

	// If no page is provided then iterate over the entire bucket
	if page == nil {
		pc.cursor = bucket.Cursor()
		pc.forwards = true
		return pc
	}

	cursor := bucket.Cursor()
	if !page.EndIndex.IsZero() || page.StartIndex.IsZero() {
		cursor.Seek(page.EndIndex[:])
		pc.forwards = true
	} else {
		cursor.Seek(page.StartIndex[:])
		pc.forwards = false
	}
	pc.cursor = cursor
	return pc
}

// Advance the cursor and return true if there is a next object in the page.
func (pc *PageCursor) Next() bool {
	if pc.forwards {
		pc.key, pc.value = pc.cursor.Next()
	} else {
		pc.key, pc.value = pc.cursor.Prev()
	}

	return pc.key != nil
}

// Returns the value at the current cursor.
func (pc *PageCursor) Value() []byte {
	return pc.value
}
