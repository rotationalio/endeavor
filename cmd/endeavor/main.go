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
				Usage:    "Database utilities: backup, restore, and v1->v2 migration",
				Category: "operator",
				Commands: []*cli.Command{
					// --- Backup ---
					{
						Name:   "backup",
						Usage:  "Write a .endb.zip archive from the configured database",
						Action: runBackupCLI,
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:      "out",
								TakesFile: true,
								Usage:     "write archive to `PATH`",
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
								Name:      "validation-report",
								TakesFile: true,
								Usage:     "write ValidateReport JSON to `PATH`",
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
								Name:      "in",
								TakesFile: true,
								Usage:     "read archive from `PATH`",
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
							&cli.StringFlag{
								Name:  "to-version",
								Value: "v1",
								Usage: "restore target model version (v1|v2)",
							},
							&cli.BoolFlag{
								Name:  "dry-run",
								Usage: "validate and parse only; do not modify the database",
							},
							&cli.StringFlag{
								Name:      "validation-report",
								TakesFile: true,
								Usage:     "write ValidateReport JSON to `PATH`",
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
					// --- Migrate v1 -> v2 ---
					{
						Name:   "migrate-v1-to-v2",
						Usage:  "Create a temporary v1 backup and immediately restore translated rows into v2",
						Action: runMigrateV1ToV2CLI,
						Flags: []cli.Flag{
							&cli.BoolFlag{
								Name:  "include-media",
								Value: false,
								Usage: "include media blob files in the temporary v1 backup before v2 restore",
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
				Commands: []*cli.Command{
					// --- Generate Key ---
					{
						Name:        "generate",
						Usage:       "create a new X25519 PKCS#8 PEM key file",
						ArgsUsage:   " ",
						Description: "Generate a purser v1 private key and write it to --output (mode 0600). By default this only writes the PEM file and prints key_id metadata on stderr. Use --print-env when you need a value for ENDEAVOR_COFFER_KEYS. Pass --register to insert a coffer_keys row (requires --dsn). The server does not register keys at startup.",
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
			//===========================================================================
			// Provider utilities
			//===========================================================================
			{
				Name:     "provider",
				Usage:    "bootstrap provider rows and credentials",
				Category: "operator",
				Commands: []*cli.Command{
					{
						Name:   "add",
						Usage:  "create a provider row and optional credentials",
						Action: runProviderAddCLI,
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:      "jsonfile",
								TakesFile: true,
								Usage:     "read provider create payload from JSON file",
							},
							&cli.StringFlag{Name: "type", Usage: "provider type (e.g. openrouter, openai, custom)"},
							&cli.StringFlag{Name: "name", Usage: "provider name"},
							&cli.StringFlag{Name: "slug", Usage: "provider slug override"},
							&cli.StringFlag{Name: "link", Usage: "provider docs or website URL"},
							&cli.StringFlag{Name: "description", Usage: "provider description"},
							&cli.StringFlag{Name: "endpoint", Usage: "provider API endpoint URL"},
							&cli.StringFlag{Name: "catalog-url", Aliases: []string{"catalog_url"}, Usage: "provider catalog URL"},
							&cli.StringFlag{Name: "api-type", Aliases: []string{"api_type"}, Usage: "provider API type (e.g. oai_completions)"},
							&cli.StringFlag{Name: "api-key", Aliases: []string{"api_key"}, Usage: "the provider API key (auth type inferred as api_key)"},
							&cli.StringFlag{Name: "openrouter", Aliases: []string{"or"}, Usage: "creates an OpenRouter provider row using this API key (ignores other options and uses OpenRouter defaults for all other fields"},
						},
					},
					{
						Name:   "update-creds",
						Usage:  "rotate credentials for an existing provider",
						Action: runProviderUpdateCredsCLI,
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "id",
								Required: true,
								Usage:    "provider ULID to rotate credentials for",
							},
							&cli.StringFlag{
								Name:      "jsonfile",
								TakesFile: true,
								Usage:     "read credentials DTO from JSON file",
							},
							&cli.StringFlag{Name: "api-key", Aliases: []string{"api_key"}, Usage: "API key (auth type inferred as api_key)"},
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

//===========================================================================
// Backup / restore
//===========================================================================

// runBackupCLI runs the db backup operator command.
func runBackupCLI(ctx context.Context, cmd *cli.Command) error {
	opts := clirunners.DBBackupOptions{
		DSN:              cmd.String("dsn"),
		OutPath:          cmd.String("out"),
		Stdio:            cmd.Bool("stdio"),
		IncludeMedia:     cmd.Bool("include-media"),
		ValidationReport: cmd.String("validation-report"),
		Quiet:            cmd.Bool("quiet"),
		Verbose:          cmd.Bool("verbose"),
	}
	if err := clirunners.RunDBBackup(ctx, opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

// runRestoreCLI runs the db restore operator command.
func runRestoreCLI(ctx context.Context, cmd *cli.Command) error {
	opts := clirunners.DBRestoreOptions{
		DSN:              cmd.String("dsn"),
		InPath:           cmd.String("in"),
		Stdio:            cmd.Bool("stdio"),
		Mode:             cmd.String("mode"),
		ToVersion:        cmd.String("to-version"),
		DryRun:           cmd.Bool("dry-run"),
		ValidationReport: cmd.String("validation-report"),
		Quiet:            cmd.Bool("quiet"),
		Verbose:          cmd.Bool("verbose"),
	}
	if err := clirunners.RunDBRestore(ctx, opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

// runMigrateV1ToV2CLI runs the db migrate-v1-to-v2 operator command.
func runMigrateV1ToV2CLI(ctx context.Context, cmd *cli.Command) error {
	opts := clirunners.DBMigrateV1ToV2Options{
		DSN:          cmd.String("dsn"),
		IncludeMedia: cmd.Bool("include-media"),
		Quiet:        cmd.Bool("quiet"),
		Verbose:      cmd.Bool("verbose"),
	}
	if err := clirunners.RunDBMigrateV1ToV2(ctx, opts); err != nil {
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

//===========================================================================
// Provider utilities
//===========================================================================

// runProviderAddCLI runs the provider add operator command.
func runProviderAddCLI(ctx context.Context, cmd *cli.Command) error {
	opts := clirunners.ProviderAddOptions{
		DSN:              cmd.String("dsn"),
		JSONFile:         cmd.String("jsonfile"),
		Type:             cmd.String("type"),
		Name:             cmd.String("name"),
		Slug:             cmd.String("slug"),
		Link:             cmd.String("link"),
		Description:      cmd.String("description"),
		Endpoint:         cmd.String("endpoint"),
		CatalogURL:       cmd.String("catalog-url"),
		APIType:          cmd.String("api-type"),
		APIKey:           cmd.String("api-key"),
		OpenRouterAPIKey: cmd.String("openrouter"),
	}
	if err := clirunners.RunProviderAdd(ctx, opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

// runProviderUpdateCredsCLI runs the provider update-creds operator command.
func runProviderUpdateCredsCLI(ctx context.Context, cmd *cli.Command) error {
	opts := clirunners.ProviderUpdateCredsOptions{
		DSN:      cmd.String("dsn"),
		ID:       cmd.String("id"),
		JSONFile: cmd.String("jsonfile"),
		APIKey:   cmd.String("api-key"),
	}
	if err := clirunners.RunProviderUpdateCreds(ctx, opts); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}
