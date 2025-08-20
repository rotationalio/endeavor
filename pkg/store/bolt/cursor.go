package bolt

import (
	bolt "go.etcd.io/bbolt"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

// PageCursor returns a cursor for iterating over a single page of results in a Bolt
// bucket.
type PageCursor struct {
	cursor  *bolt.Cursor
	page    *models.ULIDCursor
	key     []byte
	value   []byte
	seek    []byte
	reverse bool
}

// Create a new PageCursor. The caller should provide an end index for forwards
// pagination or a start index for backwards pagination. Otherwise, the default
// behavior is forwards pagination.
func NewPageCursor(bucket *bolt.Bucket, page *models.ULIDCursor) *PageCursor {
	pc := &PageCursor{
		page:   page,
		cursor: bucket.Cursor(),
	}

	if page == nil {
		return pc
	}

	// Set pagination direction
	switch {
	case page.EndIndex.IsZero() && !page.StartIndex.IsZero():
		pc.seek = page.StartIndex[:]
		pc.reverse = true
	case !page.EndIndex.IsZero():
		pc.seek = page.EndIndex[:]
	}
	return pc
}

// Advance the cursor and return true if there is a next object in the page.
func (pc *PageCursor) Next() bool {
	// Check if we have to seek to the start of the page
	if pc.key == nil {
		if pc.seek != nil {
			// The first object is after the seek index
			pc.cursor.Seek(pc.seek)
		} else {
			// Return the first object in the bucket
			pc.key, pc.value = pc.cursor.First()
			return pc.key != nil
		}
	}

	if pc.reverse {
		pc.key, pc.value = pc.cursor.Prev()
	} else {
		pc.key, pc.value = pc.cursor.Next()
	}

	return pc.key != nil
}

// Returns the value at the current cursor.
func (pc *PageCursor) Value() []byte {
	return pc.value
}
