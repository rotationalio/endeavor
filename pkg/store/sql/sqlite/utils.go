package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/mattn/go-sqlite3"
	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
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
// ordered by `idColumn`. The caller should provide an end index for forwards pagination or a
// start index for backwards pagination. Otherwise, the default behavior is forwards
// pagination.
func makePaginated(baseSQL, idColumn string, page *models.ULIDCursor, params ...any) (pagedSQL string, pageParams []any) {
	if page == nil {
		return baseSQL, params
	}

	// Add existing SQL parameters
	pageParams = make([]any, 0, len(params)+2)
	pageParams = append(pageParams, params...)

	var sb strings.Builder
	sb.WriteString(baseSQL)

	// Ensure the base SQL has a WHERE clause to add pagination conditions
	if !strings.Contains(baseSQL, "WHERE") {
		sb.WriteString(" WHERE ")
	} else {
		sb.WriteString(" AND ")
	}

	// Seek forwards if an end index is provided
	if !page.EndIndex.IsZero() || page.StartIndex.IsZero() {
		sb.WriteString(idColumn + " > :end_index")
		pageParams = append(pageParams, sql.Named("end_index", page.EndIndex))
	} else {
		sb.WriteString(idColumn + " < :start_index")
		pageParams = append(pageParams, sql.Named("start_index", page.StartIndex))
	}

	// Order by pagination direction
	sb.WriteString(" GROUP BY " + idColumn + " ORDER BY " + idColumn)
	if !page.EndIndex.IsZero() || page.StartIndex.IsZero() {
		sb.WriteString(" ASC")
	} else {
		sb.WriteString(" DESC")
	}

	// Limit results to page size + 1 so caller can determine if there is a next page
	sb.WriteString(" LIMIT :limit")
	pageParams = append(pageParams, sql.Named("limit", page.PageSize()+1))
	return sb.String(), pageParams
}

// Helper to make an arbitrary number of SQL placeholders for a query.
func makePlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	placeholders := make([]string, n)
	for i := 0; i < n; i++ {
		placeholders[i] = "?"
	}
	return strings.Join(placeholders, ", ")
}

// Helper to make a SQL IN clause with named parameters.
func makeNamedInClause(baseSQL, paramName string, ids []ulid.ULID) (clause string, params []any) {
	if len(ids) == 0 {
		return "", nil
	}

	placeholders := makePlaceholders(len(ids))
	if placeholders == "" {
		return "", nil
	}
	clause = baseSQL + fmt.Sprintf(" WHERE %s IN (%s)", paramName, placeholders)
	params = make([]any, len(ids))
	for i, id := range ids {
		params[i] = id
	}
	return clause, params
}
