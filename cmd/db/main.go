package main

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"github.com/urfave/cli/v2"
	"go.etcd.io/bbolt"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/namespace"
	"go.rtnl.ai/endeavor/pkg/store/txn"
)

func main() {
	godotenv.Load()

	app := cli.NewApp()
	app.Name = "db"
	app.Usage = "database management commands for Endeavor"
	app.Version = pkg.Version(false)
	app.Flags = []cli.Flag{}
	app.Commands = []*cli.Command{
		{
			Name:   "import",
			Usage:  "import database objects from a JSONL file or a directory of JSON files",
			Action: importObjects,
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:     "db",
					Usage:    "the database DSN to connect to",
					EnvVars:  []string{"ENDEAVOR_DATABASE_URL"},
					Required: true,
				},
				&cli.StringFlag{
					Name:     "file",
					Aliases:  []string{"f"},
					Usage:    "the path to the JSONL file or directory of JSON files to import",
					Required: true,
				},
			},
			Before: connectDB,
		},
		{
			Name:   "export",
			Usage:  "export database objects to a zip file of JSONL files",
			Action: exportObjects,
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:     "db",
					Usage:    "the bolt DB to connect to (e.g. bolt://path/to/db.bolt)",
					EnvVars:  []string{"ENDEAVOR_DATABASE_URL"},
					Required: true,
				},
				&cli.StringFlag{
					Name:     "file",
					Aliases:  []string{"f"},
					Usage:    "the path to the output zip file",
					Required: true,
				},
			},
		},
	}

	app.Run(os.Args)
}

//===========================================================================
// Helper functions for CLI commands
//===========================================================================

var db store.Store

func connectDB(c *cli.Context) (err error) {
	if db, err = store.Open(c.String("db")); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

func createModel(ctx context.Context, tx txn.Txn, data []byte) (err error) {
	model := &api.LLM{}
	if err = json.Unmarshal(data, model); err != nil {
		return fmt.Errorf("error parsing model: %v", err)
	}

	if err = model.Validate(true); err != nil {
		return fmt.Errorf("invalid model: %v", err)
	}

	if err = tx.CreateLLM(ctx, model.Model()); err != nil {
		return fmt.Errorf("error creating model: %v", err)
	}

	return nil
}

func createObject(ctx context.Context, tx txn.Txn, data []byte) (t string, err error) {
	var obj map[string]any
	if err = json.Unmarshal(data, &obj); err != nil {
		return "", fmt.Errorf("error parsing object: %v", err)
	}

	var (
		objType string
		ok      bool
	)

	if objType, ok = obj["_type"].(string); !ok || objType == "" {
		return "", fmt.Errorf("expected _type field in object: %v", obj)
	}

	switch objType {
	case "model":
		return "model", createModel(ctx, tx, data)
	default:
		return "", fmt.Errorf("unknown object type: %s", objType)
	}
}

//===========================================================================
// Database mangement commands
//===========================================================================

func importJSONL(ctx context.Context, tx txn.Txn, path string) (counts map[string]int, err error) {
	var file *os.File
	if file, err = os.Open(path); err != nil {
		return nil, fmt.Errorf("error opening file %s: %v", path, err)
	}

	scanner := bufio.NewScanner(file)
	lines := 0

	counts = make(map[string]int)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		lines++
		var objType string
		if objType, err = createObject(ctx, tx, line); err != nil {
			return nil, fmt.Errorf("error importing model from file %s on line %d: %v", file.Name(), lines, err)
		}
		counts[objType]++
	}
	return counts, scanner.Err()
}

func importJSON(ctx context.Context, tx txn.Txn, path string) (objType string, err error) {
	var data []byte
	if data, err = os.ReadFile(path); err != nil {
		return "", fmt.Errorf("error reading file %s: %v", path, err)
	}

	if objType, err = createObject(ctx, tx, data); err != nil {
		return "", fmt.Errorf("error importing object from file %s: %v", path, err)
	}

	return objType, nil
}

func importFile(ctx context.Context, tx txn.Txn, path string) (counts map[string]int, err error) {
	counts = make(map[string]int)
	switch filepath.Ext(path) {
	case ".jsonl":
		var jsonlCounts map[string]int
		if jsonlCounts, err = importJSONL(ctx, tx, path); err != nil {
			return nil, fmt.Errorf("error importing JSONL file %s: %v", path, err)
		}
		for k, v := range jsonlCounts {
			counts[k] += v
		}
	case ".json":
		var objType string
		if objType, err = importJSON(ctx, tx, path); err != nil {
			return nil, fmt.Errorf("error importing JSON file %s: %v", path, err)
		}
		counts[objType]++
	default:
		return counts, nil
	}
	return counts, nil
}

func importObjects(c *cli.Context) (err error) {
	path := c.String("file")

	var info os.FileInfo
	if info, err = os.Stat(path); err != nil {
		return fmt.Errorf("error checking file %s: %v", path, err)
	}

	var tx txn.Txn
	if tx, err = db.Begin(true); err != nil {
		return cli.Exit(fmt.Errorf("error starting transaction: %v", err), 1)
	}

	counts := make(map[string]int)
	if info.IsDir() {
		if err = filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
			if err != nil {
				return fmt.Errorf("error walking directory %s: %v", path, err)
			}

			if info.IsDir() {
				return nil
			}

			var fileCounts map[string]int
			if fileCounts, err = importFile(c.Context, tx, filePath); err != nil {
				return fmt.Errorf("error importing file %s: %v", filePath, err)
			}
			for k, v := range fileCounts {
				counts[k] += v
			}
			return nil
		}); err != nil {
			return cli.Exit(fmt.Errorf("error importing files from directory %s: %v", path, err), 1)
		}
	} else {
		var fileCounts map[string]int
		if fileCounts, err = importFile(c.Context, tx, path); err != nil {
			return cli.Exit(fmt.Errorf("error importing file %s: %v", path, err), 1)
		}

		for k, v := range fileCounts {
			counts[k] += v
		}
	}

	if err = tx.Commit(); err != nil {
		return cli.Exit(fmt.Errorf("error committing transaction: %v", err), 1)
	}

	total := 0
	for objType, count := range counts {
		if count > 0 {
			total += count
			fmt.Printf("Imported %d %s(s)\n", count, objType)
		}
	}
	if total == 0 {
		fmt.Println("No objects imported")
	} else {
		fmt.Printf("Successfully imported %d objects\n", total)
	}

	return nil
}

func addJSONL(writer *zip.Writer, objects []any, name string) (err error) {
	var file io.Writer
	if file, err = writer.Create(name); err != nil {
		return fmt.Errorf("error creating file %s in zip: %v", name, err)
	}

	w := bufio.NewWriter(file)
	for _, obj := range objects {
		var data []byte
		if data, err = json.Marshal(obj); err != nil {
			return fmt.Errorf("error marshaling object to JSON: %v", err)
		}

		if _, err = w.Write(data); err != nil {
			return fmt.Errorf("error writing object to file %s in zip: %v", name, err)
		}

		if _, err = w.Write([]byte("\n")); err != nil {
			return fmt.Errorf("error writing newline to file %s in zip: %v", name, err)
		}
	}

	if err = w.Flush(); err != nil {
		return fmt.Errorf("error flushing data to file %s in zip: %v", name, err)
	}

	return nil
}

func writeLLMs(tx *bbolt.Tx, writer *zip.Writer) (err error) {
	var objects []any
	if err = tx.Bucket([]byte(namespace.LLMs)).ForEach(func(k, v []byte) error {
		var model models.LLM
		if err = json.Unmarshal(v, &model); err != nil {
			return fmt.Errorf("error unmarshaling model %s: %v", k, err)
		}
		objects = append(objects, &model)
		return nil
	}); err != nil {
		return fmt.Errorf("error reading models from database: %v", err)
	}

	if err = addJSONL(writer, objects, "llms.jsonl"); err != nil {
		return fmt.Errorf("error adding models to zip: %v", err)
	}
	return nil
}

func writeAgents(tx *bbolt.Tx, writer *zip.Writer) (err error) {
	var objects []any
	if err = tx.Bucket([]byte(namespace.Agents)).ForEach(func(k, v []byte) error {
		var agent models.Agent
		if err = json.Unmarshal(v, &agent); err != nil {
			return fmt.Errorf("error unmarshaling agent %s: %v", k, err)
		}
		objects = append(objects, &agent)
		return nil
	}); err != nil {
		return fmt.Errorf("error reading agents from database: %v", err)
	}

	if err = addJSONL(writer, objects, "agents.jsonl"); err != nil {
		return fmt.Errorf("error adding agents to zip: %v", err)
	}
	return nil
}

func writeTasks(tx *bbolt.Tx, writer *zip.Writer) (err error) {
	var objects []any
	if err = tx.Bucket([]byte(namespace.Tasks)).ForEach(func(k, v []byte) error {
		var task models.Task
		if err = json.Unmarshal(v, &task); err != nil {
			return fmt.Errorf("error unmarshaling task %s: %v", k, err)
		}
		objects = append(objects, &task)
		return nil
	}); err != nil {
		return fmt.Errorf("error reading tasks from database: %v", err)
	}

	if err = addJSONL(writer, objects, "tasks.jsonl"); err != nil {
		return fmt.Errorf("error adding tasks to zip: %v", err)
	}
	return nil
}

func writeExperiments(tx *bbolt.Tx, writer *zip.Writer) (err error) {
	var objects []any
	if err = tx.Bucket([]byte(namespace.Experiments)).ForEach(func(k, v []byte) error {
		var exp models.Experiment
		if err = json.Unmarshal(v, &exp); err != nil {
			return fmt.Errorf("error unmarshaling experiment %s: %v", k, err)
		}
		objects = append(objects, &exp)
		return nil
	}); err != nil {
		return fmt.Errorf("error reading experiments from database: %v", err)
	}

	if err = addJSONL(writer, objects, "experiments.jsonl"); err != nil {
		return fmt.Errorf("error adding experiments to zip: %v", err)
	}
	return nil
}

func writeGenerations(tx *bbolt.Tx, writer *zip.Writer) (err error) {
	var objects []any
	if err = tx.Bucket([]byte(namespace.Generations)).ForEach(func(k, v []byte) error {
		var gen models.Generation
		if err = json.Unmarshal(v, &gen); err != nil {
			return fmt.Errorf("error unmarshaling generation %s: %v", k, err)
		}
		objects = append(objects, &gen)
		return nil
	}); err != nil {
		return fmt.Errorf("error reading generations from database: %v", err)
	}

	if err = addJSONL(writer, objects, "generations.jsonl"); err != nil {
		return fmt.Errorf("error adding generations to zip: %v", err)
	}
	return nil
}

func writeMetrics(tx *bbolt.Tx, writer *zip.Writer) (err error) {
	var objects []any
	if err = tx.Bucket([]byte(namespace.Metrics)).ForEach(func(k, v []byte) error {
		var metric models.Metric
		if err = json.Unmarshal(v, &metric); err != nil {
			return fmt.Errorf("error unmarshaling metric %s: %v", k, err)
		}
		objects = append(objects, &metric)
		return nil
	}); err != nil {
		return fmt.Errorf("error reading metrics from database: %v", err)
	}

	if err = addJSONL(writer, objects, "metrics.jsonl"); err != nil {
		return fmt.Errorf("error adding metrics to zip: %v", err)
	}
	return nil
}

func writeTestCases(tx *bbolt.Tx, writer *zip.Writer) (err error) {
	var objects []any
	if err = tx.Bucket([]byte(namespace.TestCases)).ForEach(func(k, v []byte) error {
		var tc models.TestCase
		if err = json.Unmarshal(v, &tc); err != nil {
			return fmt.Errorf("error unmarshaling test case %s: %v", k, err)
		}
		objects = append(objects, &tc)
		return nil
	}); err != nil {
		return fmt.Errorf("error reading test cases from database: %v", err)
	}

	if err = addJSONL(writer, objects, "test_cases.jsonl"); err != nil {
		return fmt.Errorf("error adding test cases to zip: %v", err)
	}
	return nil
}

func writeReviews(tx *bbolt.Tx, writer *zip.Writer) (err error) {
	var objects []any
	if err = tx.Bucket([]byte(namespace.Reviews)).ForEach(func(k, v []byte) error {
		var review models.Review
		if err = json.Unmarshal(v, &review); err != nil {
			return fmt.Errorf("error unmarshaling review %s: %v", k, err)
		}
		objects = append(objects, &review)
		return nil
	}); err != nil {
		return fmt.Errorf("error reading reviews from database: %v", err)
	}

	if err = addJSONL(writer, objects, "reviews.jsonl"); err != nil {
		return fmt.Errorf("error adding reviews to zip: %v", err)
	}
	return nil
}

func writeFeedback(tx *bbolt.Tx, writer *zip.Writer) (err error) {
	var objects []any
	if err = tx.Bucket([]byte(namespace.Feedback)).ForEach(func(k, v []byte) error {
		var fb models.Feedback
		if err = json.Unmarshal(v, &fb); err != nil {
			return fmt.Errorf("error unmarshaling feedback %s: %v", k, err)
		}
		objects = append(objects, &fb)
		return nil
	}); err != nil {
		return fmt.Errorf("error reading feedback from database: %v", err)
	}

	if err = addJSONL(writer, objects, "feedback.jsonl"); err != nil {
		return fmt.Errorf("error adding feedback to zip: %v", err)
	}
	return nil
}

func exportObjects(c *cli.Context) (err error) {
	path := c.String("file")

	// Create the zip file
	var f *os.File
	if f, err = os.Create(path); err != nil {
		return fmt.Errorf("error creating file %s: %v", path, err)
	}
	defer f.Close()

	writer := zip.NewWriter(f)
	defer writer.Close()

	// Open the bolt database directly
	var u *dsn.DSN
	if u, err = dsn.Parse(c.String("db")); err != nil {
		return cli.Exit(fmt.Errorf("error parsing database DSN: %v", err), 1)
	}

	var db *bbolt.DB
	if db, err = bbolt.Open(u.Path, 0600, nil); err != nil {
		return cli.Exit(fmt.Errorf("error opening database: %v", err), 1)
	}
	defer db.Close()

	if err = db.View(func(tx *bbolt.Tx) error {
		if err = writeLLMs(tx, writer); err != nil {
			return err
		}
		if err = writeAgents(tx, writer); err != nil {
			return err
		}
		if err = writeTasks(tx, writer); err != nil {
			return err
		}
		if err = writeExperiments(tx, writer); err != nil {
			return err
		}
		if err = writeGenerations(tx, writer); err != nil {
			return err
		}
		if err = writeMetrics(tx, writer); err != nil {
			return err
		}
		if err = writeTestCases(tx, writer); err != nil {
			return err
		}
		if err = writeReviews(tx, writer); err != nil {
			return err
		}
		if err = writeFeedback(tx, writer); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return cli.Exit(fmt.Errorf("error exporting objects: %v", err), 1)
	}

	fmt.Printf("Successfully exported objects to %s\n", path)
	return nil
}
