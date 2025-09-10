package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"github.com/urfave/cli/v2"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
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
			Name:   "migrateSlugs",
			Usage:  "migrate existing objects to ensure they have slugs and are valid",
			Action: migrateSlugs,
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:     "db",
					Usage:    "the database DSN to connect to",
					EnvVars:  []string{"ENDEAVOR_DATABASE_URL"},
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

var db store.Store

func connectDB(c *cli.Context) (err error) {
	if db, err = store.Open(c.String("db")); err != nil {
		return cli.Exit(err, 1)
	}
	return nil
}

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

func createTaskTemplate(ctx context.Context, tx txn.Txn, data []byte) (err error) {
	req := &api.TaskTemplate{}
	if err = json.Unmarshal(data, req); err != nil {
		return fmt.Errorf("error parsing task template: %v", err)
	}

	if err = req.Validate(true); err != nil {
		return fmt.Errorf("invalid task template: %v", err)
	}

	var template *models.TaskTemplate
	if template, err = req.Model(); err != nil {
		return fmt.Errorf("error converting task template to model: %v", err)
	}

	if err = tx.CreateTaskTemplate(ctx, template); err != nil {
		return fmt.Errorf("error creating task template: %v", err)
	}

	return nil
}

func createObject(ctx context.Context, tx txn.Txn, data []byte, path string) (t string, err error) {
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
	case "document":
		return "document", createDocument(ctx, tx, path)
	case "model":
		return "model", createModel(ctx, tx, data)
	case "task_template":
		return "task_template", createTaskTemplate(ctx, tx, data)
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
		if objType, err = createObject(ctx, tx, line, path); err != nil {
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

	if objType, err = createObject(ctx, tx, data, path); err != nil {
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

func migrateSlugs(c *cli.Context) (err error) {
	var tx txn.Txn
	if tx, err = db.Begin(true); err != nil {
		return cli.Exit(fmt.Errorf("error starting transaction: %v", err), 1)
	}

	// Get the list of agents
	var agents *models.AgentPage
	if agents, err = tx.ListAgents(c.Context, nil); err != nil {
		return cli.Exit(fmt.Errorf("error listing agents: %v", err), 1)
	}

	var (
		updatedAgents      int
		updatedTasks       int
		updatedExperiments int
	)
	for _, agent := range agents.Agents {
		// Ensure the agent has a slug
		if agent.Slug == "" {
			agent.MakeSlug()

			// Update the agent in the database
			if err = tx.UpdateAgent(c.Context, agent); err != nil {
				return cli.Exit(fmt.Errorf("error updating agent %s: %v", agent.ID, err), 1)
			}
			updatedAgents++
		}

		// Get the tasks for this agent
		var tasks *models.TaskPage
		if tasks, err = tx.ListTasks(c.Context, agent.ID, nil); err != nil {
			return cli.Exit(fmt.Errorf("error listing tasks for agent %s: %v", agent.ID, err), 1)
		}

		for _, task := range tasks.Tasks {
			// Set default output type
			if task.OutputType == enum.MimeTypeUnknown {
				task.OutputType = enum.MimeTypeTextPlain
			}

			// Ensure the task has a slug
			if task.Slug == "" {
				task.MakeSlug()
			}

			// Update the task in the database
			if err = tx.UpdateTask(c.Context, task); err != nil {
				return cli.Exit(fmt.Errorf("error updating task %s: %v", task.ID, err), 1)
			}
			updatedTasks++

			// Ensure all experiments for this task have slugs
			var experiments *models.ExperimentPage
			if experiments, err = tx.ListExperiments(c.Context, task.ID, nil); err != nil {
				return cli.Exit(fmt.Errorf("error listing experiments for task %s: %v", task.ID, err), 1)
			}

			for _, experiment := range experiments.Experiments {
				if experiment.Slug == "" {
					experiment.MakeSlug()

					// Update the experiment in the database
					if err = tx.UpdateExperiment(c.Context, experiment); err != nil {
						return cli.Exit(fmt.Errorf("error updating experiment %s: %v", experiment.ID, err), 1)
					}
					updatedExperiments++
				}
			}
		}
	}

	if err = tx.Commit(); err != nil {
		return cli.Exit(fmt.Errorf("error committing transaction: %v", err), 1)
	}

	fmt.Printf("Updated %d agents, %d tasks, and %d experiments\n", updatedAgents, updatedTasks, updatedExperiments)
	return nil
}
