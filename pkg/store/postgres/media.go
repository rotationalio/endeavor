package postgres

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

const (
	searchMediaSQL = `to_tsvector('english', name || ' ' || description) @@ to_tsquery('english', :query)`
)

func (tx *tx) SearchMedia(query string, listFilter filter.ListFilter) (cursor tidal.Cursor[*models.Media], err error) {
	// Empty search query defaults to list query.
	if query == "" {
		return crud.Media.List(tx.Tx, listFilter)
	}

	// TODO: The current custom filter does not allow ANDing SQL clauses together so
	// here the SQL is constructed manually.
	searchSQL := listFilter.Clause()
	if searchSQL == "" {
		searchSQL = "WHERE " + searchMediaSQL
	} else {
		searchSQL = searchSQL + " AND (" + searchMediaSQL + ")"
	}
	args := append(listFilter.Params(), sql.Named("query", query))
	customFilter := &filter.CustomFilter{
		SQL:  searchSQL,
		Args: args,
	}
	return crud.Media.List(tx.Tx, customFilter)
}
