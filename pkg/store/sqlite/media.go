package sqlite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

const (
	searchMediaSQL = `LOWER(name) LIKE LOWER(:query) OR LOWER(description) LIKE LOWER(:query)`
)

func (tx *tx) SearchMedia(query string, listFilter filter.ListFilter) (cursor tidal.Cursor[*models.Media], err error) {
	// TODO: The current custom filter does not allow ANDing SQL clauses together so
	// here the SQL is constructed manually.
	searchSQL := listFilter.Clause()
	if searchSQL == "" {
		searchSQL = "WHERE " + searchMediaSQL
	} else {
		searchSQL = searchSQL + " AND (" + searchMediaSQL + ")"
	}
	args := append(listFilter.Params(), sql.Named("query", "%"+query+"%"))
	customFilter := &filter.CustomFilter{
		SQL:  searchSQL,
		Args: args,
	}
	return crud.Media.List(tx.Tx, customFilter)
}
