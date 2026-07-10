package postgres

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/rlog"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const (
	lastAppliedSQL          = `SELECT id FROM %s ORDER BY id DESC LIMIT 1;`
	insertMigrationSQL      = `INSERT INTO %s (id, name, version) VALUES ($1, $2, $3);`
	checkMigrationsTableSQL = `SELECT to_regclass($1) IS NOT NULL AS migrations_exists;`
	acquireMigrationLockSQL = `SELECT pg_advisory_lock($1);`
	releaseMigrationLockSQL = `SELECT pg_advisory_unlock($1);`

	initializeTimeout = 90 * time.Second
	AdvisoryLockID    = int64(4006367007158143198)
)

const (
	// migrationsLegacyTable is created by migration 0000 on fresh databases.
	migrationsLegacyTable = "migrations"
	// migrationsV1Table is the post-0015 renamed table used by the runtime.
	migrationsV1Table = "migrations_v1"
)

// Initialize schema applies any unapplied migrations to the database and should be run
// when the database is first connected to. If empty is true then the migration table is
// created and all migrations are applied. If it is not true then the current migration
// of the database is fetched and all unapplied migrations are applied.
//
// This method is called on Open() and should not be directly applied by the user.
func (s *Store) InitializeSchema(ctx context.Context) (err error) {
	// Acquire a single connection so that we can acquire the advisory lock.
	var conn *sql.Conn
	if conn, err = s.conn.Conn(ctx); err != nil {
		return errors.Fmt("could not get connection: %w", err)
	}
	defer conn.Close()

	// Acquire the advisory lock.
	if _, err = conn.ExecContext(ctx, acquireMigrationLockSQL, AdvisoryLockID); err != nil {
		return errors.Fmt("could not acquire advisory lock: %w", err)
	}

	// Ensure the advisory lock is released.
	defer func() {
		if _, err := conn.ExecContext(ctx, releaseMigrationLockSQL, AdvisoryLockID); err != nil {
			rlog.ErrorAttrs(ctx, "could not release advisory lock", slog.Any("err", err))
		}
	}()

	// Load the migrations from the embedded file system.
	var migrations []*Migration
	if migrations, err = Migrations(); err != nil {
		return err
	}

	// Determine the current migrations table name.
	lastApplied := -1
	migrationsTable := ""
	if migrationsTable, err = currentMigrationsTable(ctx, conn); err != nil {
		return err
	}

	// Fetch the latest migration applied to the database.
	if migrationsTable != "" {
		if err = conn.QueryRowContext(ctx, fmt.Sprintf(lastAppliedSQL, migrationsTable)).Scan(&lastApplied); err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return errors.Fmt("could not fetch last applied migration: %w", err)
			}
			lastApplied = -1
		}
	}

	for _, migration := range migrations {
		if migration.ID > lastApplied {
			var query string
			if query, err = migration.SQL(); err != nil {
				return err
			}

			if _, err = conn.ExecContext(ctx, query); err != nil {
				return errors.Fmt("could not apply schema %d: %w", migration.ID, err)
			}

			// Resolve the ledger table after each migration because 0015 renames
			// migrations -> migrations_v1 in the middle of this loop.
			if migrationsTable, err = currentMigrationsTable(ctx, conn); err != nil {
				return err
			}
			if migrationsTable == "" {
				return errors.Fmt("could not insert migration record for %d: migrations table does not exist", migration.ID)
			}

			if _, err = conn.ExecContext(ctx, fmt.Sprintf(insertMigrationSQL, migrationsTable), migration.ID, migration.Name, pkg.Version(true)); err != nil {
				return errors.Fmt("could not insert migration record for %d: %w", migration.ID, err)
			}
		}
	}

	return nil
}

// Migrations contains the SQL commands from the migrations directory and is used to
// ensure that the database has the most current and up to date schema.
//
//go:embed migrations/*.sql
var migrations embed.FS

// Process migration file names
var (
	caser  = cases.Title(language.English)
	pathre = regexp.MustCompile(`^(\d+)_(\w+)\.sql$`)
)

// Migration is used to represent both a SQL migration from the embedded file system and
// a migration record in the database. These records are compared to ensure the database
// is as up to date as possible before the application starts.
type Migration struct {
	ID      int       // The unique sequence ID of the migration
	Name    string    // The human readable name of the migration
	Version string    // The package version when the migration was applied
	Created time.Time // The timestamp when the migration was applied
	Path    string    // The path of the migration in the filesystem
}

// Migrations returns the migration files from the embedded file system.
func Migrations() (data []*Migration, err error) {
	var entries []fs.DirEntry
	if entries, err = migrations.ReadDir("migrations"); err != nil {
		return nil, err
	}

	data = make([]*Migration, 0, len(entries))
	for _, entry := range entries {
		groups := pathre.FindStringSubmatch(entry.Name())
		if len(groups) != 3 {
			return nil, errors.Fmt("could not parse %q into migration", entry.Name())
		}

		var id int
		if id, err = strconv.Atoi(groups[1]); err != nil {
			return nil, errors.Fmt("could not parse %q into migration", entry.Name())
		}

		data = append(data, &Migration{
			ID:   id,
			Name: caser.String(strings.Join(strings.Split(groups[2], "_"), " ")),
			Path: entry.Name(),
		})
	}
	return data, nil
}

// SQL loads the schema sql query from the embedded file on disk.
func (m *Migration) SQL() (_ string, err error) {
	if m.Path == "" {
		return "", errors.Fmt("cannot fetch sql for migration %d", m.ID)
	}

	var data []byte
	if data, err = migrations.ReadFile(filepath.Join("migrations", m.Path)); err != nil {
		return "", errors.Fmt("could not read sql for migration %d: %s", m.ID, err)
	}

	return string(data), nil
}

// currentMigrationsTable returns the active migrations table name for the connected database.
func currentMigrationsTable(ctx context.Context, conn *sql.Conn) (_ string, err error) {
	var exists bool

	if err = conn.QueryRowContext(ctx, checkMigrationsTableSQL, migrationsV1Table).Scan(&exists); err != nil {
		return "", errors.Fmt("could not check if %s table exists: %w", migrationsV1Table, err)
	}
	if exists {
		return migrationsV1Table, nil
	}

	if err = conn.QueryRowContext(ctx, checkMigrationsTableSQL, migrationsLegacyTable).Scan(&exists); err != nil {
		return "", errors.Fmt("could not check if %s table exists: %w", migrationsLegacyTable, err)
	}
	if exists {
		return migrationsLegacyTable, nil
	}

	return "", nil
}
