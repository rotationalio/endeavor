// Package migrations embeds and loads Endeavor storev2 schema migrations.
package migrations

import (
	"embed"
	"io/fs"

	"go.rtnl.ai/endeavor/pkg/errors"
	tmigrations "go.rtnl.ai/tidal/migrations"
	"go.rtnl.ai/x/dsn"
)

// SQLiteMigrationFS embeds SQLite schema migrations applied at store open.
//
//go:embed sqlite/*.sql
var SQLiteMigrationFS embed.FS

// PostgresMigrationFS embeds Postgres schema migrations applied at store open.
//
//go:embed postgres/*.sql
var PostgresMigrationFS embed.FS

// LoadMigrations returns embedded migrations for provider (dsn.SQLite3 or dsn.Postgres).
func LoadMigrations(provider string) (tmigrations.Migrations, error) {
	var files fs.FS
	switch provider {
	case dsn.SQLite3:
		files = SQLiteMigrationFS
	case dsn.Postgres:
		files = PostgresMigrationFS
	default:
		return nil, errors.Fmt("unhandled database provider %q: %w", provider, errors.ErrUnknownScheme)
	}
	return tmigrations.Load(files)
}
