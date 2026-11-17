package tools

import (
	"context"
	"encoding/json"
	"strings"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
)

// ExperimentID identifies an experiment by ULID or slug.
type ExperimentID struct {
	Experiment string `json:"experiment" jsonschema:"The ULID or slug of the experiment."`
}

// ListExperimentsInput carries required fields for the list_experiments tool.
type ListExperimentsInput struct {
	Task  string                   `json:"task" jsonschema:"The ULID or slug of the task to list experiments for."`
	Query *api.ExperimentListQuery `json:"query,omitempty" jsonschema:"Optional query parameters for filtering experiments."`
}

// UpdateExperimentTestCasesInput carries required fields for the update_experiment_test_cases tool.
type UpdateExperimentTestCasesInput struct {
	ExperimentID     ulid.ULID             `json:"experiment_id" jsonschema:"The ULID of the experiment to update the test cases for."`
	TestCaseVersions *api.TestCaseVersions `json:"test_case_versions" jsonschema:"The test case versions to associate with the experiment."`
}

// CreateExperimentTool registers the API-backed experiment create operation.
func CreateExperimentTool(st *store.Store) Tool {
	return typedTool(CreateExperimentToolName, "Create an experiment.",
		Behavior{ReadOnly: false, Destructive: false, Idempotent: false},
		func(ctx context.Context, in api.ExperimentCreate) (*api.Experiment, error) {
			// User ID is not applicable for tool use.
			out, err := operations.CreateExperiment(ctx, st, in.TaskID, ulid.ULID{}, in.API())
			return out, safeOperationError("invalid create_experiment arguments", err)
		},
		func(ctx context.Context, result json.RawMessage) (err error) {
			// Schedule the experiment to run if it is marked as ready.
			var experiment api.Experiment
			if err = json.Unmarshal(result, &experiment); err != nil {
				return err
			}
			if experiment.Status == enum.ExperimentStatusReady {
				if _, err = daikon.Enqueue(ctx, &gyro.EnqueueExperiment{ExperimentID: experiment.ID, EnqueueAll: true}); err != nil {
					return err
				}
			}
			return nil
		},
	)
}

// GetExperimentTool registers the API-backed experiment retrieval operation.
func GetExperimentTool(st *store.Store) Tool {
	return typedTool(GetExperimentToolName, "Get an experiment.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in ExperimentID) (*api.Experiment, error) {
			out, err := operations.GetExperiment(ctx, st, in.Experiment)
			return out, safeOperationError("invalid get_experiment arguments", err)
		},
		nil,
	)
}

// ListExperimentsTool registers the API-backed experiment list operation.
func ListExperimentsTool(st *store.Store) Tool {
	return typedTool(ListExperimentsToolName, "List experiments.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in ListExperimentsInput) (*api.ExperimentList, error) {
			if strings.TrimSpace(in.Task) == "" {
				return nil, NewToolError("task is required", nil).
					WithOutcome(OutcomeInvalidArgs).
					WithCategory(CategoryMissingField).
					WithField("task")
			}
			query := in.Query
			if query == nil {
				query = &api.ExperimentListQuery{}
			}
			out, err := operations.ListExperiments(ctx, st, in.Task, query)
			return out, safeOperationError("invalid list_experiments arguments", err)
		},
		nil,
	)
}

// UpdateExperimentTestCasesTool registers the API-backed experiment test case update operation.
func UpdateExperimentTestCasesTool(st *store.Store) Tool {
	return typedTool(UpdateExperimentTestCasesToolName, "Update the test cases for an experiment.",
		Behavior{ReadOnly: false, Destructive: false, Idempotent: true},
		func(ctx context.Context, in UpdateExperimentTestCasesInput) (*api.Experiment, error) {
			out, err := operations.UpdateExperimentTestCases(ctx, st, in.ExperimentID, in.TestCaseVersions)
			return out, safeOperationError("invalid update_experiment_test_cases arguments", err)
		},
		nil,
	)
}

// RunExperimentTool registers the API-backed experiment run operation.
func RunExperimentTool(st *store.Store) Tool {
	return typedTool(RunExperimentToolName, "Run an experiment.",
		Behavior{ReadOnly: false, Destructive: false, Idempotent: true},
		func(ctx context.Context, in ExperimentID) (*api.Experiment, error) {
			out, err := operations.RunExperiment(ctx, st, in.Experiment)
			return out, safeOperationError("invalid run_experiment arguments", err)
		},
		func(ctx context.Context, result json.RawMessage) (err error) {
			var experiment api.Experiment
			if err = json.Unmarshal(result, &experiment); err != nil {
				return err
			}
			if experiment.Status == enum.ExperimentStatusReady {
				if _, err = daikon.Enqueue(ctx, &gyro.EnqueueExperiment{ExperimentID: experiment.ID, EnqueueAll: true}); err != nil {
					return err
				}
			}
			return nil
		},
	)
}

// CloneExperimentTool registers the API-backed experiment clone operation.
func CloneExperimentTool(st *store.Store) Tool {
	return typedTool(CloneExperimentToolName, "Clone an experiment.",
		Behavior{ReadOnly: false, Destructive: false, Idempotent: false},
		func(ctx context.Context, in ExperimentID) (*api.Experiment, error) {
			out, err := operations.CloneExperiment(ctx, st, in.Experiment, ulid.ULID{})
			return out, safeOperationError("invalid clone_experiment arguments", err)
		},
		nil,
	)
}

// CompareExperimentsTool registers the API-backed experiment comparison operation.
func CompareExperimentsTool(st *store.Store) Tool {
	return typedTool(CompareExperimentsToolName, "Compare two experiments.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in api.EvaluationCompareQuery) (*api.EvaluationComparison, error) {
			out, err := operations.CompareExperiments(ctx, st, &in)
			return out, safeOperationError("invalid compare_experiments arguments", err)
		},
		nil,
	)
}
