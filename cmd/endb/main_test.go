// Tests live in package main because cmd/endb is a main module: external test packages
// cannot import package main to reach unexported helpers like newBackupCommand.
package main

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

// TestBackup_requiresExactlyOneOutput asserts the CLI rejects missing or conflicting output targets.
func TestBackup_requiresExactlyOneOutput(t *testing.T) {
	// Not parallel: urfave/cli bool flags share mutable defaults across concurrent tests.
	app := cli.NewApp()
	app.Commands = []*cli.Command{newBackupCommand()}

	// Arrange: DSN only — no --out or --stdio. Assert: CLI must reject ambiguous output target.
	err := app.Run([]string{"endb", "backup", "--database-url=postgres://x/y"})
	require.Error(t, err)

	// Arrange: both file and stdio. Assert: mutually exclusive sinks must error.
	err = app.Run([]string{"endb", "backup", "--database-url=postgres://x/y", "--out=/tmp/a.zip", "--stdio"})
	require.Error(t, err)
}

// TestRestore_requiresExactlyOneInput asserts the CLI rejects missing or conflicting input sources.
func TestRestore_requiresExactlyOneInput(t *testing.T) {
	app := cli.NewApp()
	app.Commands = []*cli.Command{newRestoreCommand()}

	// Arrange: DSN only — no --in or --stdio. Assert: CLI must reject ambiguous input source.
	err := app.Run([]string{"endb", "restore", "--database-url=postgres://x/y"})
	require.Error(t, err)

	// Arrange: both file and stdio. Assert: mutually exclusive sources must error.
	err = app.Run([]string{"endb", "restore", "--database-url=postgres://x/y", "--in=/tmp/a.zip", "--stdio"})
	require.Error(t, err)
}
