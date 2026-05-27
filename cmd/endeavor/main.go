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
		//===========================================================================
		// Server commands
		//===========================================================================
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
		//===========================================================================
		// Database utilities
		//===========================================================================
		{
			Name:     "db",
			Usage:    "Database utilities: backup and restore",
			Category: "operator",
			Subcommands: []*cli.Command{
				// --- Backup ---
				{
					Name:   "backup",
					Usage:  "Write a .endb.zip archive from the configured database",
					Action: runBackupCLI,
					Flags: []cli.Flag{
						&cli.StringFlag{
							Name:  "dsn",
							Usage: "backup from this database",
						},
						&cli.StringFlag{
							Name:  "out",
							Usage: "write archive to this file path",
						},
						&cli.BoolFlag{
							Name:  "stdio",
							Usage: "write archive to stdout",
						},
						&cli.BoolFlag{
							Name:  "include-media",
							Value: false,
							Usage: "include media blob files in the archive (default false; pass --include-media for a full archive with blob payloads)",
						},
						&cli.StringFlag{
							Name:  "validation-report",
							Usage: "write ValidateReport JSON to this path",
						},
						&cli.BoolFlag{
							Name:    "quiet",
							Aliases: []string{"q"},
							Usage:   "only errors and final summary",
						},
						&cli.BoolFlag{
							Name:    "verbose",
							Aliases: []string{"v"},
							Usage:   "extra progress and validation text on stderr",
						},
					},
				},
				// --- Restore ---
				{
					Name:   "restore",
					Usage:  "Load a .endb.zip archive into the configured database",
					Action: runRestoreCLI,
					Flags: []cli.Flag{
						&cli.StringFlag{
							Name:  "dsn",
							Usage: "restore to this database",
						},
						&cli.StringFlag{
							Name:  "in",
							Usage: "read archive from this file path",
						},
						&cli.BoolFlag{
							Name:  "stdio",
							Usage: "read archive from stdin (buffered to a temp file)",
						},
						&cli.StringFlag{
							Name:  "mode",
							Value: "require-empty",
							Usage: "require-empty|truncate-replace|upsert|skip-existing",
						},
						&cli.BoolFlag{
							Name:  "dry-run",
							Usage: "validate and parse only; do not modify the database",
						},
						&cli.StringFlag{
							Name:  "validation-report",
							Usage: "write ValidateReport JSON to this path",
						},
						&cli.BoolFlag{
							Name:    "quiet",
							Aliases: []string{"q"},
							Usage:   "only errors and final summary",
						},
						&cli.BoolFlag{
							Name:    "verbose",
							Aliases: []string{"v"},
							Usage:   "extra progress and validation text on stderr",
						},
					},
				},
			},
		},
		//===========================================================================
		// Coffer utilities (encryption at rest)
		//===========================================================================
		{
			Name:        "coffer",
			Usage:       "manage coffer encryption keys (generate, register, retire)",
			Category:    "operator",
			Description: "Operator tools for namespace-scoped PKCS#8 keys used by coffer at rest. Active keys must be registered in coffer_keys and listed in ENDEAVOR_COFFER_KEYS before the server starts; startup verifies rows but never auto-inserts keys.",
			Subcommands: []*cli.Command{
				// --- Generate Key ---
				{
					Name:        "generate",
					Usage:       "create a new X25519 PKCS#8 PEM key file",
					ArgsUsage:   " ",
					Description: "Generate a purser v1 private key and write it to --output (mode 0600). By default this only writes the PEM file and prints key_id metadata on stderr. Use --print-env-hex when you need a value for ENDEAVOR_COFFER_KEYS. Pass --register to insert a coffer_keys row (requires --dsn). The server does not register keys at startup.",
					Action:      runCofferGenerate,
					Flags: []cli.Flag{
						&cli.StringFlag{
							Name:     "output",
							Required: true,
							Usage:    "path for the PKCS#8 PEM private key file",
						},
						&cli.StringFlag{
							Name:  "edition",
							Value: "v1",
							Usage: "purser locker edition written into the key file and coffer_keys row (default 'v1')",
						},
						&cli.StringFlag{
							Name:  "namespace",
							Value: "",
							Usage: `namespace for --register ("" is the default write namespace)`,
						},
						&cli.BoolFlag{
							Name:  "print-env-hex",
							Usage: "print hex-encoded PEM on stdout for ENDEAVOR_COFFER_KEYS (sensitive; not written to stderr)",
						},
						&cli.BoolFlag{
							Name:  "register",
							Usage: "insert a live coffer_keys row with shibboleth proof (requires --dsn or ENDEAVOR_DATABASE_URL set)",
						},
						&cli.StringFlag{
							Name:    "dsn",
							Usage:   "Postgres URL for --register (defaults to ENDEAVOR_DATABASE_URL)",
							EnvVars: []string{"ENDEAVOR_DATABASE_URL"},
						},
					},
				},
				// --- Retire Key ---
				{
					Name:        "retire",
					Usage:       "reseal secrets from an old key to a new key (dry-run by default)",
					ArgsUsage:   "--old <hex-pem> --new <hex-pem>",
					Description: "Rotate coffer secrets off a retiring PKCS#8 key onto a replacement key. Prints live coffer_keys, prompts for the first or last five hex characters of the retiring key ID, then runs Retire. Dry-run is the default: readonly listing and crypto validation only. Pass --no-dry-run to CAS-update secrets, insert the new key row, and retire the old row in one transaction.",
					Action:      runCofferRetire,
					Flags: []cli.Flag{
						&cli.StringFlag{
							Name:     "old",
							Required: true,
							Usage:    "hex-encoded PKCS#8 PEM for the retiring key (ENDEAVOR_COFFER_KEYS format)",
						},
						&cli.StringFlag{
							Name:     "new",
							Required: true,
							Usage:    "hex-encoded PKCS#8 PEM for the replacement key (ENDEAVOR_COFFER_KEYS format)",
						},
						&cli.StringFlag{
							Name:    "dsn",
							Usage:   "Postgres URL (defaults to ENDEAVOR_DATABASE_URL)",
							EnvVars: []string{"ENDEAVOR_DATABASE_URL"},
						},
						&cli.BoolFlag{
							Name:  "no-dry-run",
							Usage: "perform database writes (default is dry-run: no locks, no CAS, no key-row changes)",
						},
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
// Backup / restore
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

//===========================================================================
// Coffer utilities (encryption at rest)
//===========================================================================

func runCofferGenerate(c *cli.Context) error {
	// Require --dsn or ENDEAVOR_DATABASE_URL when --register is set.
	var (
		register bool
		dsn      string
	)
	if register = c.Bool("register"); register {
		if dsn = c.String("dsn"); dsn == "" {
			return fmt.Errorf("database DSN is required (pass --dsn or set ENDEAVOR_DATABASE_URL)")
		}
	}

	// Run the generate command.
	opts := coffer.OperatorGenerateOptions{
		Output:      c.String("output"),
		Edition:     c.String("edition"),
		Register:    register,
		DSN:         dsn,
		Namespace:   c.String("namespace"),
		PrintEnvHex: c.Bool("print-env-hex"),
	}
	if err := coffer.RunOperatorGenerate(context.Background(), opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

func runCofferRetire(c *cli.Context) error {
	// Retire always opens Postgres (live key listing and secret scan, including dry-run).
	dsn := c.String("dsn")
	if dsn == "" {
		return fmt.Errorf("database DSN is required (pass --dsn or set ENDEAVOR_DATABASE_URL)")
	}

	// Run the retire command.
	opts := coffer.OperatorRetireOptions{
		OldPEM:   c.String("old"),
		NewPEM:   c.String("new"),
		DSN:      dsn,
		NoDryRun: c.Bool("no-dry-run"),
	}
	if err := coffer.RunOperatorRetire(context.Background(), opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}
