package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/rotationalio/endeavor/pkg"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/kv"
	"github.com/rotationalio/endeavor/pkg/store/sql"
	"github.com/rotationalio/endeavor/pkg/tasks"
	"github.com/rotationalio/endeavor/pkg/web"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/urfave/cli/v2"
	"go.rtnl.ai/ulid"
)

func main() {
	godotenv.Load()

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
			Category: "server",
		},
		{
			Name:     "experiment:run",
			Usage:    "create and run a new experiment",
			Action:   experimentRun,
			Category: "client",
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:    "endpoint",
					Aliases: []string{"u"},
					Usage:   "the URL of the Endeavor server",
					Value:   "http://localhost:8000",
				},
				&cli.StringFlag{
					Name:     "name",
					Aliases:  []string{"n"},
					Usage:    "the name of the experiment",
					Required: true,
				},
				&cli.StringFlag{
					Name:     "prompts",
					Aliases:  []string{"p"},
					Usage:    "the path to the prompts file for the experiment",
					Required: true,
				},
				&cli.StringFlag{
					Name:     "testcases",
					Aliases:  []string{"t"},
					Usage:    "the path to the test cases file for the experiment",
					Required: true,
				},
				&cli.StringFlag{
					Name:     "models",
					Aliases:  []string{"m"},
					Usage:    "the path to the models file for the experiment",
					Required: true,
				},
				&cli.StringFlag{
					Name:  "params",
					Usage: "the path to the model parameters file for the experiment",
				},
				&cli.StringFlag{
					Name:    "output",
					Aliases: []string{"o"},
					Usage:   "the path to the output file for the experiment results",
					Value:   "results.jsonl",
				},
			},
			Before: connectClient,
		},
	}

	app.Run(os.Args)
}

//===========================================================================
// Helper functions for CLI commands
//===========================================================================

var client api.Client

func connectClient(c *cli.Context) (err error) {
	if client, err = api.New(c.String("endpoint")); err != nil {
		return cli.Exit(err, 1)
	}

	return nil
}

//===========================================================================
// Server CLI commands
//===========================================================================

func serve(c *cli.Context) (err error) {
	var conf config.Config
	if conf, err = config.New(); err != nil {
		return cli.Exit(err, 1)
	}

	var db sql.Store
	if db, err = sql.Open(conf.DatabaseURL); err != nil {
		return cli.Exit(err, 1)
	}
	defer db.Close()

	var docs kv.Store
	if docs, err = kv.Open(conf.DocumentsURL); err != nil {
		return cli.Exit(err, 1)
	}

	var tc tasks.AsyncTaskClient
	if tc, err = tasks.New(conf.Tasks); err != nil {
		return cli.Exit(err, 1)
	}

	srv, err := web.New(conf, db, docs, tc)
	if err != nil {
		return cli.Exit(err, 1)
	}

	shutdown := make(chan error, 1)
	if err = srv.Serve(shutdown); err != nil {
		return cli.Exit(err, 1)
	}
	defer srv.Shutdown()

	// Wait for shutdown signal
	err = <-shutdown
	if err != nil {
		return cli.Exit(err, 1)
	}

	return nil
}

//===========================================================================
// Experiment CLI commands
//===========================================================================

func experimentRun(c *cli.Context) (err error) {
	promptPath := c.String("prompts")
	testCasePath := c.String("testcases")
	modelPath := c.String("models")
	paramsPath := c.String("params")
	outputPath := c.String("output")

	// Load prompts file
	var data []byte
	var prompts []*api.PromptTemplate
	if data, err = os.ReadFile(promptPath); err != nil {
		return cli.Exit(err, 1)
	}
	if err = json.Unmarshal(data, &prompts); err != nil {
		return cli.Exit(err, 1)
	}

	// Load models file
	var modelsList []*api.Model
	if data, err = os.ReadFile(modelPath); err != nil {
		return cli.Exit(err, 1)
	}
	if err = json.Unmarshal(data, &modelsList); err != nil {
		return cli.Exit(err, 1)
	}

	// Load model parameters if provided
	var modelParams []map[string]any
	if paramsPath != "" {
		if data, err = os.ReadFile(paramsPath); err != nil {
			return cli.Exit(err, 1)
		}
		if err = json.Unmarshal(data, &modelParams); err != nil {
			return cli.Exit(err, 1)
		}
	}

	// Load test cases file
	var testCases []*api.TestCase
	if data, err = os.ReadFile(testCasePath); err != nil {
		return cli.Exit(err, 1)
	}
	if err = json.Unmarshal(data, &testCases); err != nil {
		return cli.Exit(err, 1)
	}

	// Read input files for test cases
	for _, tc := range testCases {
		for _, v := range tc.Inputs {
			if v.Type == enum.DataTypeUnknown {
				if path, ok := v.Value.(string); ok {
					var fileData []byte
					if fileData, err = os.ReadFile(path); err != nil {
						return cli.Exit(err, 1)
					}
					v.Value = string(fileData)
				} else {
					return cli.Exit(fmt.Errorf("invalid input value for test case %s: expected string path, got %T", tc.ID, v.Value), 1)
				}
			}
		}
	}

	// Create models for the experiment
	var modelIDs []ulid.ULID
	for _, req := range modelsList {
		var model *api.Model
		if model, err = client.CreateModel(c.Context, req); err != nil {
			return cli.Exit(err, 1)
		}
		modelIDs = append(modelIDs, model.ID)
	}

	// Create the output file for results
	var resultsFile *os.File
	if resultsFile, err = os.Create(outputPath); err != nil {
		return cli.Exit(err, 1)
	}
	defer resultsFile.Close()

	// Create the experiment
	req := &api.Experiment{
		Name:        c.String("name"),
		Description: "Experiment created via CLI",
		Tasks: []*api.Task{
			{
				Name:            c.String("name"),
				Description:     "Task created via CLI",
				Type:            enum.TaskCustom.String(),
				PromptTemplates: prompts,
				TestCases:       testCases,
				Metrics: []*api.Metric{
					{
						Name:        "helpfulness",
						Description: "Helpfulness of the response",
						Type:        enum.MetricTypeFivePointLikert.String(),
					},
				},
			},
		},
	}

	var exp *api.Experiment
	if exp, err = client.CreateExperiment(c.Context, req); err != nil {
		return cli.Exit(err, 1)
	}

	// Retrieve prompt templates for the experiment
	listQuery := &api.PromptTemplateListQuery{
		PageQuery: api.PageQuery{
			PageSize: 100,
		},
	}
	var templates *api.PromptTemplateList
	if templates, err = client.ListPromptTemplates(c.Context, exp.Tasks[0].ID, listQuery); err != nil {
		return cli.Exit(err, 1)
	}

	// Run the experiment
	runRequest := &api.CreateRunRequest{
		ModelIDs:        modelIDs,
		ModelParameters: modelParams,
	}

	for _, template := range templates.PromptTemplates {
		runRequest.PromptTemplateIDs = append(runRequest.PromptTemplateIDs, template.ID)
	}

	var run *api.Run
	if run, err = client.CreateRun(c.Context, exp.Tasks[0].ID, runRequest); err != nil {
		return cli.Exit(err, 1)
	}

	// Wait for the run to complete
	var completed *api.Run
	if completed, err = waitUntilComplete(c.Context, run); err != nil {
		return cli.Exit(err, 1)
	}

	// Fetch model results
	query := &api.ModelResultListQuery{
		PageQuery: api.PageQuery{
			PageSize: 100,
		},
	}

	var results *api.ModelResultList
	if results, err = client.ListModelResults(c.Context, completed.ID, query); err != nil {
		return cli.Exit(err, 1)
	}

	// Write results to the output file
	for _, result := range results.ModelResults {
		if data, err = json.Marshal(result); err != nil {
			return cli.Exit(err, 1)
		}
		if _, err = resultsFile.Write(data); err != nil {
			return cli.Exit(err, 1)
		}
		if _, err = resultsFile.WriteString("\n"); err != nil {
			return cli.Exit(err, 1)
		}
	}

	fmt.Printf("Experiment run completed. Results written to %s\n", outputPath)
	return nil
}

func waitUntilComplete(ctx context.Context, run *api.Run) (completed *api.Run, err error) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		var r *api.Run
		if r, err = client.GetRun(ctx, run.ID); err != nil {
			return nil, err
		}

		switch r.Status {
		case enum.TaskStatusCompleted.String():
			return r, nil
		case enum.TaskStatusFailed.String(), enum.TaskStatusCancelled.String():
			return nil, fmt.Errorf("experiment run failed or cancelled with status: %s", r.Status)
		}

		fmt.Printf("Experiment run %s is in progress... %d active, %d completed, %d failed\n", r.ID, r.NumActive, r.NumCompleted, r.NumFailed)
	}

	return nil, fmt.Errorf("experiment run did not complete within the timeout period")
}
