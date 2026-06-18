package postgres

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
)

// ============================================================
// Backup / restore: registry-driven Iterate and Load
// ============================================================
//
// SQL text comes from v1.Registry column lists, not hand-written per table. Callers wrap
// Iterate in a REPEATABLE READ read-only transaction for a consistent snapshot; Load runs inside
// the restore transaction with deferred foreign keys.

// Iterate streams rows with SELECT over the registry columns in PK (or entry.OrderBy) order.
// That order matches backup hashing and keeps JSONL deterministic for a given database state.
func (t *Tx) Iterate(ctx context.Context, table string, visitor txn.RowVisitor) (err error) {
	_ = ctx
	entry, ok := models.Lookup(table)
	if !ok {
		return errors.Fmt("unknown backup table %q", table)
	}

	// Stable row order for reproducible JSONL hashes (default to primary key when unset).
	if entry.OrderBy == "" {
		entry.OrderBy = "id"
	}

	cols := make([]string, len(entry.Columns))
	for i, c := range entry.Columns {
		cols[i] = pgx.Identifier{c}.Sanitize()
	}
	q := fmt.Sprintf(
		`SELECT %s FROM %s ORDER BY %s`,
		strings.Join(cols, ", "),
		pgx.Identifier{entry.Table}.Sanitize(),
		entry.OrderBy,
	)

	rows, err := t.Query(q)
	if err != nil {
		return dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		m := entry.New()
		if err = entry.Scan(m, rows); err != nil {
			return dbe(err)
		}
		if err = visitor(m); err != nil {
			return err
		}
	}
	return dbe(rows.Err())
}

// Load inserts a single deserialized row as-is (IDs and timestamps preserved). Mode chooses plain
// INSERT, upsert, or skip semantics; require-empty and truncate-replace both use plain INSERT because
// the restorer already verified emptiness or truncated tables.
func (t *Tx) Load(ctx context.Context, table string, mode txn.RestoreMode, m models.Model) (err error) {
	_ = ctx
	entry, ok := models.Lookup(table)
	if !ok {
		return errors.Fmt("unknown backup table %q", table)
	}

	// ON CONFLICT targets default to primary key "id" when the registry entry omits ConflictColumns.
	conflictCols := entry.ConflictColumns
	if len(conflictCols) == 0 {
		conflictCols = []string{"id"}
	}

	pholders := make([]string, len(entry.Columns))
	for i := range entry.Columns {
		pholders[i] = fmt.Sprintf("$%d", i+1)
	}

	// Local quoter keeps the INSERT builders readable without repeating pgx.Identifier.Sanitize.
	qi := func(s string) string { return pgx.Identifier{s}.Sanitize() }
	tname := qi(entry.Table)
	colQuoted := make([]string, len(entry.Columns))
	for i, c := range entry.Columns {
		colQuoted[i] = qi(c)
	}
	colList := strings.Join(colQuoted, ", ")
	valList := strings.Join(pholders, ", ")

	switch mode {
	// Plain INSERT: restorer already checked empty tables or ran TRUNCATE for truncate-replace.
	case txn.ModeRequireEmpty, txn.ModeTruncateReplace:
		q := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, tname, colList, valList)
		_, err = t.Exec(q, m.Params()...)
		return dbe(err)

	// Skip duplicates: first row wins for each conflict key.
	case txn.ModeSkipExisting:
		cc := make([]string, len(conflictCols))
		for i, c := range conflictCols {
			cc[i] = qi(c)
		}
		q := fmt.Sprintf(
			`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s) DO NOTHING`,
			tname, colList, valList, strings.Join(cc, ", "),
		)
		_, err = t.Exec(q, m.Params()...)
		return dbe(err)

	// Upsert: update non-key columns from EXCLUDED; if there are no updatable columns, DO NOTHING.
	case txn.ModeUpsert:
		cc := make([]string, len(conflictCols))
		for i, c := range conflictCols {
			cc[i] = qi(c)
		}
		setParts := make([]string, 0, len(entry.Columns))
		for _, c := range entry.Columns {
			isConflict := slices.Contains(conflictCols, c)
			if !isConflict {
				qc := qi(c)
				setParts = append(setParts, fmt.Sprintf("%s = EXCLUDED.%s", qc, qc))
			}
		}
		if len(setParts) == 0 {
			q := fmt.Sprintf(
				`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s) DO NOTHING`,
				tname, colList, valList, strings.Join(cc, ", "),
			)
			_, err = t.Exec(q, m.Params()...)
			return dbe(err)
		}
		q := fmt.Sprintf(
			`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s) DO UPDATE SET %s`,
			tname, colList, valList, strings.Join(cc, ", "), strings.Join(setParts, ", "),
		)
		_, err = t.Exec(q, m.Params()...)
		return dbe(err)

	default:
		return errors.Fmt("unknown restore mode %v", mode)
	}
}
