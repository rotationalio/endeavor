package mock

import (
	"fmt"
	"sort"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Sortable is an interface for sorting database models by ID.
type Sortable interface {
	ULID() ulid.ULID
}

// Get a page of items from an unordered map of Sortable items.
func GetPage(items map[ulid.ULID]Sortable, page *models.ULIDCursor) (results []Sortable, prevPage, nextPage *models.ULIDCursor) {
	itemList := make([]Sortable, 0, len(items))
	for _, item := range items {
		itemList = append(itemList, item)
	}

	// Return full list if no cursor is provided
	if page == nil {
		sort.Slice(itemList, func(i, j int) bool {
			return itemList[i].ULID().Compare(itemList[j].ULID()) < 0
		})
		return itemList, nil, nil
	}

	// Sort by ID before creating the page
	if !page.EndIndex.IsZero() || page.StartIndex.IsZero() {
		sort.Slice(itemList, func(i, j int) bool {
			return itemList[i].ULID().Compare(itemList[j].ULID()) < 0
		})
	} else {
		sort.Slice(itemList, func(i, j int) bool {
			return itemList[i].ULID().Compare(itemList[j].ULID()) > 0
		})
	}

	// Handle pagination
	start := 0
	if !page.EndIndex.IsZero() || page.StartIndex.IsZero() {
		for i, item := range itemList {
			if item.ULID().Compare(page.EndIndex) > 0 {
				start = i
				break
			}
		}
	} else {
		for i, item := range itemList {
			if item.ULID().Compare(page.StartIndex) < 0 {
				start = i
				break
			}
		}
	}

	if len(itemList) > int(page.PageSize()) {
		end := min(start+int(page.PageSize()), len(itemList))
		fmt.Println(start, end, page.StartIndex, page.EndIndex)
		results = itemList[start:end]
		if !page.EndIndex.IsZero() || page.StartIndex.IsZero() {
			// Forward pagination
			if start > 0 {
				prevPage = models.NewULIDCursor(itemList[start].ULID(), ulid.Null, page.PageSize())
			}
			if end < len(itemList) {
				nextPage = models.NewULIDCursor(itemList[start].ULID(), itemList[end-1].ULID(), page.PageSize())
			}
		} else {
			// Backward pagination
			if start > 0 {
				nextPage = models.NewULIDCursor(itemList[end-1].ULID(), ulid.Null, page.PageSize())
			}
			if end < len(itemList) {
				prevPage = models.NewULIDCursor(itemList[end-1].ULID(), itemList[start].ULID(), page.PageSize())
			}
		}
	} else {
		results = itemList[start:]
		prevPage = nil
		nextPage = nil
	}
	return results, prevPage, nextPage
}
