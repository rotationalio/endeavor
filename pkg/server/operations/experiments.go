package operations

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"strings"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

// Create validates and persists an experiment created from an API request.
func CreateExperiment(ctx context.Context, st *store.Store, task string, userID ulid.ULID, in *api.Experiment) (out *api.Experiment, err error) {
	var identifier any
	if identifier, err = parseULIDOrSlug(task); err != nil {
		return nil, err
	}

	var experiment *models.Experiment

	if err = in.Validate(http.MethodPost); err != nil {
		return nil, err
	}

	if experiment, err = in.Model(); err != nil {
		return nil, err
	}

	// If the experiment is not marked as ready, mark it as draft.
	if experiment.Status != enum.ExperimentStatusReady {
		experiment.Status = enum.ExperimentStatusDraft
	}

	if err = st.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if experiment.TaskID, err = tx.TaskExists(identifier); err != nil {
			return err
		}

		if err = resolveExperimentModel(tx, experiment); err != nil {
			return err
		}

		// If the experiment doesn't have a name, generate a default name from the task.
		if experiment.Name == "" {
			if experiment.Name, err = tx.NextExperimentName(identifier); err != nil {
				return err
			}
		}

		if _, err = tx.CreateExperiment(experiment); err != nil {
			return err
		}

		// If this is a user, create a review for the experiment.
		if !userID.IsZero() {
			if _, err = tx.CreateReview(&models.Review{
				ExperimentID: experiment.ID,
				UserID:       userID,
				Status:       enum.ReviewStatusInvited,
			}); err != nil {
				return err
			}
		}

		// If there are capabilities, reconcile them with the database.
		if in.Capabilities != nil {
			var capabilities models.ExperimentCapabilities
			if capabilities, err = tx.ReconcileExperimentCapabilities(experiment.ID, *experiment.Capabilities); err != nil {
				return err
			}
			experiment.Capabilities = &capabilities
		}

		// If the experiment is marked as ready, check if it can be run. If not,
		// rollback the transaction and return an error. Note: readiness must be done
		// in the database layer, not the API layer.
		if experiment.Status == enum.ExperimentStatusReady {
			if err = tx.ExperimentReady(experiment.ID); err != nil {
				return err
			}

			// Perform preflight check to ensure the experiment can be run.
			if err = gyro.ExperimentPreflight(ctx, tx, experiment); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return api.NewExperiment(experiment), nil
}

// Uses an explicit model ID when present; otherwise, resolves the name only
// when it uniquely matches a selectable model.
func resolveExperimentModel(tx *store.Txn, experiment *models.Experiment) error {
	if experiment.ModelID.Valid && !experiment.ModelID.ULID.IsZero() {
		return nil
	}

	modelName := strings.TrimSpace(experiment.ModelName.String)
	if modelName == "" {
		return nil
	}

	query := (&api.ModelListQuery{}).Filter("-created").And("name", filter.Eq, modelName)
	cursor, err := tx.ListModels(query)
	if err != nil {
		return errors.Fmt("resolve experiment model: %w", err)
	}
	defer cursor.CloseRows()

	matches, err := cursor.List()
	if err != nil {
		return errors.Fmt("resolve experiment model: %w", err)
	}
	if len(matches) != 1 {
		return errors.ValidationError(nil, validation.Incorrect("model_name", "must match exactly one available model"))
	}

	experiment.ModelID = ulid.NullULID{ULID: matches[0].ID, Valid: true}
	experiment.ModelName = sql.NullString{String: matches[0].Name, Valid: true}
	return nil
}

// GetExperiment retrieves an experiment from the database.
func GetExperiment(ctx context.Context, st *store.Store, ulidOrSlug string) (out *api.Experiment, err error) {
	var identifier any
	if identifier, err = parseULIDOrSlug(ulidOrSlug); err != nil {
		return nil, err
	}

	var experiment *models.Experiment
	if experiment, err = st.RetrieveExperiment(ctx, identifier); err != nil {
		return nil, err
	}
	return api.NewExperiment(experiment), nil
}

// ListExperiments lists experiments from the database.
func ListExperiments(ctx context.Context, st *store.Store, task string, in *api.ExperimentListQuery) (out *api.ExperimentList, err error) {
	var identifier any
	if identifier, err = parseULIDOrSlug(task); err != nil {
		return nil, err
	}

	var experiments []*models.Experiment

	if err = st.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		// Check that the task exists and fetch the ULID.
		var taskID ulid.ULID
		if taskID, err = tx.TaskExists(identifier); err != nil {
			return err
		}

		// Fetch the list of experiments from the database.
		filter := in.Filter("-created").And("task_id", filter.Eq, taskID)
		if cursor, err := tx.ListExperiments(filter); err != nil {
			return err
		} else {
			if experiments, err = cursor.List(); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return api.NewExperimentList(experiments, &in.PageQuery), nil
}

// UpdateExperimentTestCases updates the test cases for an experiment.
func UpdateExperimentTestCases(ctx context.Context, st *store.Store, experimentID ulid.ULID, in *api.TestCaseVersions) (out *api.Experiment, err error) {
	var experiment *models.Experiment

	query := filter.New()
	query = query.Where("experiment_id", filter.Eq, experimentID)

	if err = st.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		// Retrieve the list of test case versions for the experiment.
		var cursor tidal.Cursor[*models.ExperimentTestCase]
		if cursor, err = tx.ListExperimentTestCases(query); err != nil {
			return err
		}
		defer cursor.CloseRows()

		var etcs []*models.ExperimentTestCase
		if etcs, err = cursor.List(); err != nil {
			return err
		}

		// Remove any test case versions that are not in the list.
		exists := make(map[ulid.ULID]bool)
		for _, etc := range etcs {
			exists[etc.TestCaseVersionID] = true

			if !slices.Contains(in.TestCaseVersionIDs, etc.TestCaseVersionID) {
				if _, err = tx.DeleteExperimentTestCase(etc.ExperimentID, etc.TestCaseVersionID); err != nil {
					return err
				}
			}
		}

		// Add any test case version that need to be associated.
		for _, id := range in.TestCaseVersionIDs {
			if !exists[id] {
				etc := &models.ExperimentTestCase{
					ExperimentID:      experimentID,
					TestCaseVersionID: id,
					Status:            status.Pending,
				}
				if _, err = tx.CreateExperimentTestCase(etc); err != nil && !errors.Is(err, errors.ErrAlreadyExists) {
					return err
				}
			}
		}

		if experiment, err = tx.RetrieveExperiment(experimentID); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return api.NewExperiment(experiment), nil
}

// RunExperiment sets an experiment to ready status.
func RunExperiment(ctx context.Context, st *store.Store, ulidOrSlug string) (out *api.Experiment, err error) {
	var identifier any
	if identifier, err = parseULIDOrSlug(ulidOrSlug); err != nil {
		return nil, err
	}

	var experiment *models.Experiment

	if err = st.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if experiment, err = tx.RetrieveExperiment(identifier); err != nil {
			return err
		}

		// Only draft experiments can be set to ready.
		if experiment.Status != enum.ExperimentStatusDraft {
			return errors.ErrImmutableExperiment
		}

		experiment.Status = enum.ExperimentStatusReady
		if err = tx.UpdateExperiment(experiment); err != nil {
			return err
		}

		// Ensure experiment is ready to be run.
		if err = tx.ExperimentReady(experiment.ID); err != nil {
			return err
		}

		if err = gyro.ExperimentPreflight(ctx, tx, experiment); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return api.NewExperiment(experiment), nil
}

// CloneExperiment clones an experiment from an existing experiment.
func CloneExperiment(ctx context.Context, st *store.Store, experiment string, userID ulid.ULID) (out *api.Experiment, err error) {
	var identifier any
	if identifier, err = parseULIDOrSlug(experiment); err != nil {
		return nil, err
	}

	var clone *models.Experiment

	if err = st.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		// Retrieve the original experiment from the database
		var original *models.Experiment
		if original, err = tx.RetrieveExperiment(identifier); err != nil {
			return err
		}

		// Create a new usage record for the cloned experiment.
		usage := &models.Usage{}
		if _, err = tx.CreateUsage(usage); err != nil {
			return err
		}

		// Clone the original experiment, replacing fields as necessary.
		clone = original.Clone()
		clone.UsageID = ulid.NullULID{ULID: usage.ID}
		fmt.Println(clone.ID.String())

		if _, err = tx.CreateExperiment(clone); err != nil {
			return err
		}

		if !userID.IsZero() {
			if _, err = tx.CreateReview(&models.Review{
				ExperimentID: clone.ID,
				UserID:       userID,
				Status:       enum.ReviewStatusInvited,
			}); err != nil {
				return err
			}
		}

		// Handle experiment associations by cloning those as well.
		listFilter := filter.Where("experiment_id", filter.Eq, original.ID)

		// Clone Test Cases (and remove associated generation)
		// NOTE: Keeping the cursor open while reusing the transaction can invalidate the
		// PostgreSQL connection. Materialize the rows before cloning the test cases.
		// TODO: can this be made into a SQL query to avoid the extra round trips?
		var testcases []*models.ExperimentTestCase
		if testcases, err = tx.MaterializeExperimentTestCases(listFilter); err != nil {
			return err
		}

		for _, testcase := range testcases {
			if _, err = tx.CreateExperimentTestCase(testcase.Clone(clone.ID)); err != nil {
				return err
			}
		}

		// Clone MCP Prompts
		// NOTE: Keeping the cursor open while reusing the transaction can invalidate the
		// PostgreSQL connection. Materialize the rows before cloning the prompts.
		// TODO: can this be made into a SQL query to avoid the extra round trips?
		var prompts []*models.ExperimentPrompt
		if prompts, err = tx.MaterializeExperimentPrompts(listFilter); err != nil {
			return err
		}

		for _, prompt := range prompts {
			if _, err = tx.CreateExperimentPrompt(prompt.Clone(clone.ID)); err != nil {
				return err
			}
		}

		// Clone MCP Resources
		// NOTE: Keeping the cursor open while reusing the transaction can invalidate the
		// PostgreSQL connection. Materialize the rows before cloning the resources.
		// TODO: can this be made into a SQL query to avoid the extra round trips?
		var resources []*models.ExperimentResource
		if resources, err = tx.MaterializeExperimentResources(listFilter); err != nil {
			return err
		}

		for _, resource := range resources {
			if _, err = tx.CreateExperimentResource(resource.Clone(clone.ID)); err != nil {
				return err
			}
		}

		// Clone MCP Tools
		// NOTE: Keeping the cursor open while reusing the transaction can invalidate the
		// PostgreSQL connection. Materialize the rows before cloning the tools.
		// TODO: can this be made into a SQL query to avoid the extra round trips?
		var tools []*models.ExperimentTool
		if tools, err = tx.MaterializeExperimentTools(listFilter); err != nil {
			return err
		}

		for _, tool := range tools {
			if _, err = tx.CreateExperimentTool(tool.Clone(clone.ID)); err != nil {
				return err
			}
		}

		// Load experiment capability associations
		if err = tx.LoadExperimentCapabilities(clone); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return api.NewExperiment(clone), nil
}

// CompareExperiments compares two experiments from their IDs.
func CompareExperiments(ctx context.Context, st *store.Store, in *api.EvaluationCompareQuery) (out *api.EvaluationComparison, err error) {
	var (
		experiment        *models.Experiment
		experiments       []*models.Experiment
		experimentList    *api.ExperimentList
		comparedTo        *models.Experiment
		experimentSummary *models.EvaluationSummary
		comparedToSummary *models.EvaluationSummary
	)

	if err = in.Validate(); err != nil {
		return nil, err
	}

	if err = st.WithReadOnly(ctx, func(tx *store.Txn) error {
		if experiment, err = tx.RetrieveExperiment(in.ExperimentID); err != nil {
			return err
		}

		experimentFilter := filter.New().Where("task_id", filter.Eq, experiment.TaskID)
		var cursor tidal.Cursor[*models.Experiment]
		if cursor, err = tx.ListExperiments(experimentFilter); err != nil {
			return err
		}
		defer cursor.CloseRows()

		if experiments, err = cursor.List(); err != nil {
			return err
		}

		if in.CompareExperimentID.IsZero() {
			for _, exp := range experiments {
				if exp != nil && !exp.ID.Equals(in.ExperimentID) {
					in.CompareExperimentID = exp.ID
					break
				}
			}
		}

		if in.CompareExperimentID.IsZero() {
			return api.Error(http.StatusPreconditionFailed, err, "no other experiments to compare to")
		}

		// Retrieve the experiment to compare
		if comparedTo, err = tx.RetrieveExperiment(in.CompareExperimentID); err != nil {
			return err
		}

		if !experiment.TaskID.Equals(comparedTo.TaskID) {
			return api.Error(http.StatusUnprocessableEntity, err, "experiments must belong to the same task")
		}

		// Retrieve the experiment summaries
		if experimentSummary, err = tx.EvaluationSummary(in.ExperimentID); err != nil {
			return err
		}

		if comparedToSummary, err = tx.EvaluationSummary(in.CompareExperimentID); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	experimentList = api.NewExperimentList(experiments, nil)
	if out, err = api.NewEvaluationComparison(experiment.TaskID, api.NewExperiment(experiment), api.NewExperiment(comparedTo), experimentList.Experiments, experimentSummary, comparedToSummary); err != nil {
		return nil, err
	}

	return out, nil
}
