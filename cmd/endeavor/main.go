package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/joho/godotenv"
	"github.com/urfave/cli/v3"
	confire "go.rtnl.ai/confire/usage"
	"go.rtnl.ai/endeavor/pkg"
	clirunners "go.rtnl.ai/endeavor/pkg/cli"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/server"
)

func main() {
	_ = godotenv.Load()

	root := &cli.Command{
		Name:    "endeavor",
		Usage:   "start and manage the endeavor server",
		Version: pkg.Version(false),
		Flags: []cli.Flag{ // --- Global flags ---
			&cli.StringFlag{
				Name:    "dsn",
				Usage:   "for database operations, use this DSN instead of the configured one (defaults to ENDEAVOR_DATABASE_URL)",
				Sources: cli.EnvVars("ENDEAVOR_DATABASE_URL"),
			},
		},
		Commands: []*cli.Command{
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
				Usage:    "Database utilities",
				Category: "operator",
				Commands: []*cli.Command{
					{
						Name:   "fix-usage",
						Usage:  "Reset usage statistics that have invalid values",
						Action: runFixUsage,
						Flags: []cli.Flag{
							&cli.BoolFlag{
								Name:    "verbose",
								Aliases: []string{"v"},
								Usage:   "log updated usage IDs",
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
				Description: "Operator tools for namespace-scoped PKCS#8 keys used by coffer at rest. List keys in ENDEAVOR_COFFER_KEYS; startup verifies them and auto-registers namespaces with no live row. Use retire to rotate keys when the configured key id differs from the live row.",
				Commands: []*cli.Command{
					// --- Generate Key ---
					{
						Name:        "generate",
						Usage:       "create a new X25519 PKCS#8 PEM key file",
						ArgsUsage:   " ",
						Description: "Generate a purser v1 private key and write it to --output (mode 0600). By default this only writes the PEM file and prints key_id metadata on stderr. Use --print-env when you need a value for ENDEAVOR_COFFER_KEYS. Pass --register to insert a coffer_keys row before first startup (optional; the server auto-registers missing namespaces).",
						Action:      runCofferGenerate,
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:      "output",
								Required:  true,
								TakesFile: true,
								Usage:     "path for the PKCS#8 PEM private key file",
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
								Name:  "print-env",
								Usage: "print base64 PKCS#8 DER on stdout for ENDEAVOR_COFFER_KEYS (sensitive; not written to stderr)",
							},
							&cli.BoolFlag{
								Name:  "register",
								Usage: "insert a live coffer_keys row with shibboleth proof (requires --dsn or ENDEAVOR_DATABASE_URL set)",
							},
						},
					},
					// --- Register Key ---
					{
						Name:        "register",
						Usage:       "insert a live coffer_keys row with shibboleth proof (requires --dsn or ENDEAVOR_DATABASE_URL set)",
						ArgsUsage:   "--input PATH",
						Description: "Insert a live coffer_keys row with shibboleth proof (requires --dsn or ENDEAVOR_DATABASE_URL set).",
						Action:      runCofferRegister,
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:      "input",
								Required:  true,
								TakesFile: true,
								Usage:     "path to PKCS#8 PEM for the key to register",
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
								Name:  "print-env",
								Usage: "print base64 PKCS#8 DER on stdout for ENDEAVOR_COFFER_KEYS (sensitive; not written to stderr)",
							},
						},
					},
					// --- Retire Key ---
					{
						Name:        "retire",
						Usage:       "reseal secrets from an old key to a new key (dry-run by default)",
						ArgsUsage:   "--old PATH --new PATH",
						Description: "Rotate coffer secrets off a retiring PKCS#8 key onto a replacement key. Prints live coffer_keys, prompts for the first or last five hex characters of the retiring key ID, then runs Retire. Dry-run is the default: readonly listing and crypto validation only. Pass --no-dry-run to CAS-update secrets, insert the new key row, and retire the old row in one transaction.",
						Action:      runCofferRetire,
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:      "old",
								Required:  true,
								TakesFile: true,
								Usage:     "path to PKCS#8 PEM for the retiring key",
							},
							&cli.StringFlag{
								Name:      "new",
								Required:  true,
								TakesFile: true,
								Usage:     "path to PKCS#8 PEM for the replacement key",
							},
							&cli.BoolFlag{
								Name:  "no-dry-run",
								Usage: "perform database writes (default is dry-run: no locks, no CAS, no key-row changes)",
							},
						},
					},
				},
			},
		},
	}

	if err := root.Run(context.Background(), os.Args); err != nil {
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

// serve starts the endeavor HTTP server.
func serve(ctx context.Context, cmd *cli.Command) error {
	srv, err := server.New()
	if err != nil {
		return cli.Exit(err, 1)
	}
	if err = srv.Serve(); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

// usage prints the endeavor configuration guide.
func usage(ctx context.Context, cmd *cli.Command) error {
	tabs := tabwriter.NewWriter(os.Stdout, 1, 0, 4, ' ', 0)
	format := confire.DefaultTableFormat
	if cmd.Bool("list") {
		format = confire.DefaultListFormat
	}

	var conf config.Config
	if err := confire.Usagef(config.Prefix, &conf, tabs, format); err != nil {
		return cli.Exit(err, 1)
	}
	tabs.Flush()
	return nil
}

// runFixUsage runs the db fix-usage operator command.
func runFixUsage(ctx context.Context, cmd *cli.Command) error {
	opts := clirunners.DBFixUsageOptions{
		DSN:     cmd.String("dsn"),
		Verbose: cmd.Bool("verbose"),
	}
	if err := clirunners.RunDBFixUsage(ctx, opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

//===========================================================================
// Coffer utilities (encryption at rest)
//===========================================================================

// runCofferGenerate runs the coffer generate operator command.
func runCofferGenerate(ctx context.Context, cmd *cli.Command) error {
	register := cmd.Bool("register")
	dsn := cmd.String("dsn")
	if register && dsn == "" {
		return cli.Exit(fmt.Errorf("database DSN is required (pass --dsn or set ENDEAVOR_DATABASE_URL)"), 1)
	}

	opts := clirunners.CofferGenerateOptions{
		Output:    cmd.String("output"),
		Edition:   cmd.String("edition"),
		Register:  register,
		DSN:       dsn,
		Namespace: cmd.String("namespace"),
		PrintEnv:  cmd.Bool("print-env"),
	}
	if err := clirunners.RunCofferGenerate(ctx, opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

// runCofferRegister runs the coffer register operator command.
func runCofferRegister(ctx context.Context, cmd *cli.Command) error {
	dsn := cmd.String("dsn")
	if dsn == "" {
		return cli.Exit(fmt.Errorf("database DSN is required (pass --dsn or set ENDEAVOR_DATABASE_URL)"), 1)
	}

	opts := clirunners.CofferRegisterOptions{
		Input:     cmd.String("input"),
		Edition:   cmd.String("edition"),
		DSN:       dsn,
		Namespace: cmd.String("namespace"),
		PrintEnv:  cmd.Bool("print-env"),
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
	}
	if err := clirunners.RunCofferRegister(ctx, opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

// runCofferRetire runs the coffer retire operator command.
func runCofferRetire(ctx context.Context, cmd *cli.Command) error {
	dsn := cmd.String("dsn")
	if dsn == "" {
		return cli.Exit(fmt.Errorf("database DSN is required (pass --dsn or set ENDEAVOR_DATABASE_URL)"), 1)
	}

	opts := clirunners.CofferRetireOptions{
		OldPath:  cmd.String("old"),
		NewPath:  cmd.String("new"),
		DSN:      dsn,
		NoDryRun: cmd.Bool("no-dry-run"),
	}
	if err := clirunners.RunCofferRetire(ctx, opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}
