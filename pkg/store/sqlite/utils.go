package sqlite

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/mattn/go-sqlite3"
	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
)

func dbe(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return dberr.ErrNotFound
	}

	var sqliteErr sqlite3.Error
	if errors.As(err, &sqliteErr) {
		if errors.Is(sqliteErr.Code, sqlite3.ErrConstraint) {
			fmt.Println("sqlite3 constraint error:", sqliteErr)
			return dberr.ErrAlreadyExists
		}
	}

	return fmt.Errorf("sqlite3 error: %w", err)
}

// Add filters to a base SQL query. This assumes that the base SQL already has a
// WHERE clause.
func addFilters(baseSQL string, baseParams []any, filterParams ...sql.NamedArg) (modifiedSQL string, modifiedParams []any) {
	// If no parameters are provided, return the base SQL as is
	if len(filterParams) == 0 {
		return baseSQL, baseParams
	}

	modifiedParams = make([]any, 0, len(baseParams)+len(filterParams))
	modifiedParams = append(modifiedParams, baseParams...)
	modifiedSQL = baseSQL
	for _, param := range filterParams {
		modifiedSQL += fmt.Sprintf(" AND %s = :%s", param.Name, param.Name)
		modifiedParams = append(modifiedParams, param)
	}
	return modifiedSQL, modifiedParams
}

// Helper to make a select SQL statement paginated based on the provided cursor,
// ordered by the `id` column in ascending order.
func makePaginated(baseSQL string, page *models.ULIDCursor, params ...any) (pagedSQL string, pageParams []any) {
	if page == nil {
		return baseSQL, params
	}

	// Add existing SQL parameters
	pageParams = make([]any, 0, len(params)+2)
	pageParams = append(pageParams, params...)

	if !page.EndIndex.IsZero() {
		pagedSQL = baseSQL + " AND id > :end_index"
		pageParams = append(params, sql.Named("end_index", page.EndIndex))
	} else {
		pagedSQL = baseSQL
	}
	pagedSQL += " ORDER BY id ASC LIMIT :limit"
	pageParams = append(pageParams, sql.Named("limit", page.PageSize()+1))
	return pagedSQL, pageParams
}
