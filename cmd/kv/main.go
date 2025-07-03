package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"github.com/rotationalio/endeavor/pkg"
	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/kv"
	"github.com/rotationalio/endeavor/pkg/store/kv/txn"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/urfave/cli/v2"
)

func main() {
	godotenv.Load()

	app := cli.NewApp()
	app.Name = "kv"
	app.Usage = "key-value store management commands for Endeavor"
	app.Version = pkg.Version(false)
	app.Flags = []cli.Flag{}
	app.Commands = []*cli.Command{
		{
			Name:   "import",
			Usage:  "import objects into the Endeavor key-value store",
			Action: importObjects,
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:     "db",
					Usage:    "the database DSN to connect to",
					EnvVars:  []string{"ENDEAVOR_DOCUMENTS_URL"},
					Required: true,
				},
				&cli.StringFlag{
					Name:     "file",
					Aliases:  []string{"f"},
					Usage:    "the path to the file or directory of files to import",
					Required: true,
				},
			},
			Before: connectDB,
		},
	}

	app.Run(os.Args)
}

//===========================================================================
// Helper functions for CLI commands
//===========================================================================

var db kv.Store

func connectDB(c *cli.Context) (err error) {
	if db, err = kv.Open(c.String("db")); err != nil {
		return cli.Exit(err, 1)
	}

	return nil
}

//===============================================================================
// Database management commands
//===============================================================================

func createDocument(ctx context.Context, tx txn.Txn, path string) (err error) {
	in := &api.Document{
		Name:     filepath.Base(path),
		MimeType: enum.ParseFileExt(path),
	}

	// Read the file content
	var data []byte
	if data, err = os.ReadFile(path); err != nil {
		return fmt.Errorf("error reading file %q: %v", path, err)
	}

	in.Size = int64(len(data))
	in.Content = string(data)

	if err = in.Validate(true); err != nil {
		return fmt.Errorf("invalid document: %v", err)
	}

	if err = tx.CreateDocument(ctx, in.Model()); err != nil {
		return fmt.Errorf("error creating document %q: %v", in.Name, err)
	}

	return nil
}

func importObjects(c *cli.Context) (err error) {
	path := c.String("file")

	var info os.FileInfo
	if info, err = os.Stat(path); err != nil {
		return cli.Exit(fmt.Errorf("failed to stat file %q: %v", path, err), 1)
	}

	// Create documents in a transaction
	var tx txn.Txn
	if tx, err = db.Begin(true); err != nil {
		return cli.Exit(fmt.Errorf("failed to begin transaction: %v", err), 1)
	}
	defer tx.Rollback()

	var count int
	if info.IsDir() {
		if err = filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
			if err != nil {
				return fmt.Errorf("error walking path %q: %v", filePath, err)
			}

			// Skip subdirectories
			if info.IsDir() {
				return nil
			}

			if err = createDocument(c.Context, tx, filePath); err != nil {
				return fmt.Errorf("error reading document %q: %v", filePath, err)
			}
			count++

			return nil
		}); err != nil {
			return cli.Exit(fmt.Errorf("error walking directory %q: %v", path, err), 1)
		}
	} else {
		if err = createDocument(c.Context, tx, path); err != nil {
			return cli.Exit(fmt.Errorf("error reading document %q: %v", path, err), 1)
		}
		count = 1
	}

	if err = tx.Commit(); err != nil {
		return cli.Exit(fmt.Errorf("failed to commit transaction: %v", err), 1)
	}

	if count == 0 {
		fmt.Println("No documents found to import")
	} else {
		fmt.Printf("Successfully imported %d documents\n", count)
	}

	return nil
}
