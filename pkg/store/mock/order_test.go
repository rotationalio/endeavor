package mock_test

import (
	"fmt"
	"testing"

	"github.com/rotationalio/endeavor/pkg/store/mock"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

type Item struct {
	ID ulid.ULID
}

func (i *Item) ULID() ulid.ULID {
	return i.ID
}

func TestGetPage(t *testing.T) {
	// Create a map of items to test pagination
	ids := []ulid.ULID{
		ulid.MustParse("01JXWKW5VD0J9MM5X6A6PFJ5SX"),
		ulid.MustParse("01JXWKXSJQ9SY2H9EARHB0ZWFF"),
		ulid.MustParse("01JXWKXXYYXWJMZV7T2ZV37BPQ"),
	}
	items := make(map[ulid.ULID]mock.Sortable)
	for _, id := range ids {
		items[id] = &Item{ID: id}
	}

	t.Run("NoCursor", func(t *testing.T) {
		// Get a page without a cursor
		sorted, prevPage, nextPage := mock.GetPage(items, nil)
		require.Len(t, sorted, 3, "should return all items")
		require.Nil(t, prevPage, "should not return a previous page")
		require.Nil(t, nextPage, "should not return a next page")
	})

	t.Run("SinglePage", func(t *testing.T) {
		// All the items on one page
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 3)
		sorted, prevPage, nextPage := mock.GetPage(items, cursor)
		require.Len(t, sorted, 3, "should return all items")
		require.Nil(t, prevPage, "should not return a previous page")
		require.Nil(t, nextPage, "should not return a next page")
		for i, id := range ids {
			require.Equal(t, id, sorted[i].ULID(), "item IDs should match")
		}
	})

	t.Run("MultiplePages", func(t *testing.T) {
		// Create a cursor that results in multiple pages
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 2)
		sorted, prevPage, nextPage := mock.GetPage(items, cursor)
		require.Len(t, sorted, 2, "should return two items")
		require.Equal(t, ids[0], sorted[0].ULID(), "first item ID should match")
		require.Equal(t, ids[1], sorted[1].ULID(), "second item ID should match")
		require.Nil(t, prevPage, "should not return a cursor for the previous page")
		require.NotNil(t, nextPage, "should return a cursor for the next page")

		// Fetch the next page
		sorted, prevPage, nextPage = mock.GetPage(items, nextPage)
		require.Len(t, sorted, 1, "should return one item on the next page")
		require.Equal(t, ids[2], sorted[0].ULID(), "next item ID should match")
		require.NotNil(t, prevPage, "should return a cursor for the previous page")
		require.Nil(t, nextPage, "should not return a next page cursor")
		fmt.Println("Prev Page:", prevPage, "Next Page:", nextPage)

		// Paginate backwards to the first page
		sorted, prevPage, nextPage = mock.GetPage(items, prevPage)
		require.Len(t, sorted, 2, "should return two items on the first page")
		require.Equal(t, ids[1].String(), sorted[0].ULID().String(), "first item ID should match")
		require.Equal(t, ids[0].String(), sorted[1].ULID().String(), "second item ID should match")
		require.Nil(t, prevPage, "should not return a previous page cursor")
		require.NotNil(t, nextPage, "should return a cursor for the next page")
	})
}
