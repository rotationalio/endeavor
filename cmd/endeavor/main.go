package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/joho/godotenv"
	"github.com/urfave/cli/v2"
	confire "go.rtnl.ai/confire/usage"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/backup"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/server"
)

func main() {
	_ = godotenv.Load()

	app := cli.NewApp()
	app.Name = "endeavor"
	app.Usage = "start and manage the endeavor server"
	app.Version = pkg.Version(false)
	app.Flags = []cli.Flag{}
	app.Commands = []*cli.Command{
		{
			Name:     "serve",
			Usage:    "start the endeavor server",
			Action:   serve,
			Category: "service",
		},
		{
			Name:     "config",
			Usage:    "print endeavor configuration guide",
			Category: "service",
			Action:   usage,
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:    "list",
					Aliases: []string{"l"},
					Usage:   "print in list mode instead of table mode",
				},
			},
		},
		{
			Name:     "backup",
			Usage:    "Write a .endb.zip archive from the configured database",
			Category: "operator",
			Action:   runBackupCLI,
			Flags: []cli.Flag{
				&cli.StringFlag{Name: "dsn", Usage: "backup from this database"},
				&cli.StringFlag{Name: "out", Usage: "write archive to this file path"},
				&cli.BoolFlag{Name: "stdio", Usage: "write archive to stdout"},
				&cli.BoolFlag{Name: "include-media", Value: false, Usage: "include media blob files in the archive (default false; pass --include-media for a full archive with blob payloads)"},
				&cli.StringFlag{Name: "validation-report", Usage: "write ValidateReport JSON to this path"},
				&cli.BoolFlag{Name: "quiet", Aliases: []string{"q"}, Usage: "only errors and final summary"},
				&cli.BoolFlag{Name: "verbose", Aliases: []string{"v"}, Usage: "extra progress and validation text on stderr"},
			},
		},
		{
			Name:     "restore",
			Usage:    "Load a .endb.zip archive into the configured database",
			Category: "operator",
			Action:   runRestoreCLI,
			Flags: []cli.Flag{
				&cli.StringFlag{Name: "dsn", Usage: "restore to this database"},
				&cli.StringFlag{Name: "in", Usage: "read archive from this file path"},
				&cli.BoolFlag{Name: "stdio", Usage: "read archive from stdin (buffered to a temp file)"},
				&cli.StringFlag{Name: "mode", Value: "require-empty", Usage: "require-empty|truncate-replace|upsert|skip-existing"},
				&cli.BoolFlag{Name: "dry-run", Usage: "validate and parse only; do not modify the database"},
				&cli.StringFlag{Name: "validation-report", Usage: "write ValidateReport JSON to this path"},
				&cli.BoolFlag{Name: "quiet", Aliases: []string{"q"}, Usage: "only errors and final summary"},
				&cli.BoolFlag{Name: "verbose", Aliases: []string{"v"}, Usage: "extra progress and validation text on stderr"},
			},
		},
		{
			Name:     "coffer",
			Usage:    "manage the coffer key generations",
			Category: "operator",
			Subcommands: []*cli.Command{
				{
					Name:   "retirekey",
					Usage:  "re-encrypt secrets under a generation to the active key, then mark it retired",
					Action: runCofferRetireKey,
					Flags: []cli.Flag{
						&cli.IntFlag{Name: "generation", Aliases: []string{"g"}, Required: true},
						&cli.StringFlag{Name: "dsn", Usage: "Postgres DSN; defaults to ENDEAVOR_DATABASE_URL"},
						&cli.IntFlag{Name: "batch", Value: 500, Usage: "rows per re-encryption batch"},
						&cli.BoolFlag{Name: "dry-run", Usage: "verify decrypt/re-seal only; do not write"},
					},
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		if ec, ok := err.(cli.ExitCoder); ok {
			os.Exit(ec.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

//===========================================================================
// Server commands
//===========================================================================

func serve(c *cli.Context) (err error) {
	var srv *server.Server
	if srv, err = server.New(); err != nil {
		return cli.Exit(err, 1)
	}

	if err = srv.Serve(); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

func usage(c *cli.Context) (err error) {
	tabs := tabwriter.NewWriter(os.Stdout, 1, 0, 4, ' ', 0)
	format := confire.DefaultTableFormat
	if c.Bool("list") {
		format = confire.DefaultListFormat
	}

	var conf config.Config
	if err := confire.Usagef(config.Prefix, &conf, tabs, format); err != nil {
		return cli.Exit(err, 1)
	}
	tabs.Flush()
	return nil
}

//===========================================================================
// Backup / restore (operator CLI)
//===========================================================================

func runBackupCLI(c *cli.Context) error {
	opts := backup.OperatorBackupOptions{
		DSN:              c.String("dsn"),
		OutPath:          c.String("out"),
		Stdio:            c.Bool("stdio"),
		IncludeMedia:     c.Bool("include-media"),
		ValidationReport: c.String("validation-report"),
		Quiet:            c.Bool("quiet"),
		Verbose:          c.Bool("verbose"),
	}
	if err := backup.RunOperatorBackup(context.Background(), opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

func runCofferRetireKey(c *cli.Context) error {
	opts := coffer.OperatorRetireKeyOptions{
		DSN:        c.String("dsn"),
		Generation: c.Int("generation"),
		Batch:      c.Int("batch"),
		DryRun:     c.Bool("dry-run"),
	}
	if err := coffer.RunOperatorRetireKey(context.Background(), opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

func runRestoreCLI(c *cli.Context) error {
	opts := backup.OperatorRestoreOptions{
		DSN:              c.String("dsn"),
		InPath:           c.String("in"),
		Stdio:            c.Bool("stdio"),
		Mode:             c.String("mode"),
		DryRun:           c.Bool("dry-run"),
		ValidationReport: c.String("validation-report"),
		Quiet:            c.Bool("quiet"),
		Verbose:          c.Bool("verbose"),
	}
	if err := backup.RunOperatorRestore(context.Background(), opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}
