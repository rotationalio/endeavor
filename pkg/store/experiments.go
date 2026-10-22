package store

// Implements store and transaction operations for the Experiment model.

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//===========================================================================
// Experiment
//===========================================================================

const (
	experimentTable     = "experiments"
	experimentExistsSQL = "SELECT id FROM experiments WHERE %s = :%s"

	nonDeployedExperimentsSQL = `
		SELECT *
		FROM experiments e
		WHERE e.task_id = :task_id
		  AND e.status = 'review'
		  AND e.id NOT IN (
			SELECT r.experiment_id
			FROM releases r
			WHERE r.task_id = e.task_id
		  )
		ORDER BY e.name`

	// Loads the experiment's MCP capability associations in one query.
	experimentCapabilitiesSQL = `
		SELECT capability_type, capability_id
		FROM (
			SELECT
				1 AS capability_order,
				'integration_prompt' AS capability_type,
				prompt_id AS capability_id
			FROM experiment_prompts
			WHERE experiment_id = :experiment_id

			UNION ALL

			SELECT
				2,
				'integration_resource',
				resource_id
			FROM experiment_resources
			WHERE experiment_id = :experiment_id

			UNION ALL

			SELECT
				3,
				'integration_tool',
				tool_id
			FROM experiment_tools
			WHERE experiment_id = :experiment_id
		) AS capabilities
		ORDER BY capability_order, capability_id`
)

// --- Txn Methods ---

func (tx *Txn) ListExperiments(filter filter.ListFilter) (tidal.Cursor[*models.Experiment], error) {
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.ListExperiments(filter)
	}
	return crud.Experiments.List(tx.Tx, filter)
}

func (tx *Txn) MaterializeExperiments(filter filter.ListFilter) (out []*models.Experiment, err error) {
	var cursor tidal.Cursor[*models.Experiment]
	if cursor, err = tx.ListExperiments(filter); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()
	return cursor.List()
}

// Returns a cursor of experiments that are not associated with any release for
// the specified task ID. This is a helper function that is specific to the user
// interface and not to the core API or listing mechanism.
//
// NOTE: because this is a helper function, it does not use the ExperimentStore interface.
//
// TODO: this method requires a tidal.NotIn operator in order to use the subselect
// method. Since it doesn't have this operator, we're using a custom query instead.
// Replace the custom query with the subselect method when tidal.NotIn is supported.
func (tx *Txn) NonDeployedExperiments(ulidOrSlug any) (out []*models.Experiment, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	var taskID ulid.ULID
	if taskID, err = tx.TaskExists(arg.Value); err != nil {
		return nil, err
	}

	// TODO: this commented code requires a filter.NotIn operator to use the subselect.
	// flt := filter.Where("task_id", filter.Eq, taskID).
	// 	And("id", tidal.NotIn, "(SELECT experiment_id FROM releases WHERE task_id = :task_id)").
	// 	OrderBy("name")

	// return crud.Experiments.List(tx.Tx, flt)

	var rows *sql.Rows
	if rows, err = tx.Query(nonDeployedExperimentsSQL, sql.Named("task_id", taskID)); err != nil {
		return nil, err
	}
	defer rows.Close()

	cursor := store.Rows[*models.Experiment](tx.Tx, rows)
	for cursor.Next() {
		var experiment *models.Experiment
		if experiment, err = cursor.Model(); err != nil {
			return nil, err
		}
		out = append(out, experiment)
	}

	return out, nil
}

func (tx *Txn) CreateExperiment(experiment *models.Experiment) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.CreateExperiment(experiment)
	}

	var err error
	if experiment.Slug, err = tx.uniqueSlug(experiment.Name, experiment.Slug, experimentTable, experiment.ID); err != nil {
		return nil, err
	}

	result, err := crud.Experiments.Create(tx.Tx, experiment)
	if err != nil {
		return nil, err
	}

	if err = tx.VerifyAndUpdateTaskState(experiment.TaskID); err != nil {
		return result, err
	}

	return result, nil
}

// Create multiple experiments in a single transaction.
func (tx *Txn) CreateExperiments(experiments []*models.Experiment) (err error) {
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.CreateExperiments(experiments)
	}

	for _, experiment := range experiments {
		if _, err = tx.CreateExperiment(experiment); err != nil {
			return err
		}
	}
	return nil
}

// ExperimentExists checks whether an experiment exists and returns its ULID.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) ExperimentExists(ulidOrSlug any) (uid ulid.ULID, err error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return ulid.Zero, err
	}
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.ExperimentExists(arg)
	}
	if err = tx.QueryRow(fmt.Sprintf(experimentExistsSQL, arg.Name, arg.Name), arg).Scan(&uid); err != nil {
		return ulid.Zero, err
	}
	return uid, nil
}

// RetrieveExperiment returns an experiment by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) RetrieveExperiment(ulidOrSlug any) (experiment *models.Experiment, err error) {
	// TODO: Load Experiment associations for detail retrieval.
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.RetrieveExperiment(arg)
	}

	if experiment, err = crud.Experiments.Retrieve(tx.Tx, arg); err != nil {
		return nil, err
	}

	// Load experiment info association
	experiment.Info = &models.ExperimentInfo{}
	if err = experiment.Info.Scan(tx.QueryRow(countExperimentTestCasesSQL, sql.Named("experiment_id", experiment.ID))); err != nil {
		return nil, err
	}

	// Load experiment capabilities association
	if err = tx.LoadExperimentCapabilities(experiment); err != nil {
		return nil, err
	}

	// TODO: load the TODO'ed associations that are commented on the models.Experiment

	return experiment, nil
}

// EvaluationSummary returns a summary of the evaluations for an experiment.
func (tx *Txn) EvaluationSummary(experimentID ulid.ULID) (summary *models.EvaluationSummary, err error) {
	summary = &models.EvaluationSummary{}

	// Ensure the experiment exists
	var experiment *models.Experiment
	if experiment, err = tx.RetrieveExperiment(experimentID); err != nil {
		return nil, err
	}

	// List metrics for the experiment
	var metricCursor tidal.Cursor[*models.Metric]
	if metricCursor, err = tx.ListMetricsForTask(experiment.TaskID, filter.Where("is_system", filter.Is, tidal.False)); err != nil {
		return nil, err
	}
	defer metricCursor.CloseRows()

	if summary.Metrics, err = metricCursor.List(); err != nil {
		return nil, err
	}

	// List generations for the experiment
	var generationCursor tidal.Cursor[*models.Generation]
	if generationCursor, err = tx.ListGenerations(filter.Where("experiment_id", filter.Eq, experimentID)); err != nil {
		return nil, err
	}
	defer generationCursor.CloseRows()

	if summary.Generations, err = generationCursor.List(); err != nil {
		return nil, err
	}

	// Create a map of generation IDs to avoid duplicate generations.
	generationIDs := make(map[ulid.ULID]struct{}, len(summary.Generations))
	for _, generation := range summary.Generations {
		if generation == nil {
			continue
		}
		generationIDs[generation.ID] = struct{}{}
	}

	// List scores for each metric
	summary.MetricScores = make(map[ulid.ULID][]*models.ScoreSummary)
	for _, metric := range summary.Metrics {
		var scores []*models.ScoreSummary
		if scores, err = tx.ListScoreSummaries(metric.ID); err != nil {
			return nil, err
		}

		// Filter out scores for duplicate generations.
		filtered := make([]*models.ScoreSummary, 0, len(scores))
		for _, scoreSummary := range scores {
			if scoreSummary == nil || scoreSummary.GenerationID.IsZero() {
				continue
			}
			if _, ok := generationIDs[scoreSummary.GenerationID]; !ok {
				continue
			}
			filtered = append(filtered, scoreSummary)
		}
		summary.MetricScores[metric.ID] = filtered
	}
	return summary, nil
}

func (tx *Txn) UpdateExperiment(experiment *models.Experiment) error {
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.UpdateExperiment(experiment)
	}
	var err error
	if experiment.Slug, err = tx.uniqueSlug(experiment.Name, experiment.Slug, experimentTable, experiment.ID); err != nil {
		return err
	}
	return crud.Experiments.Update(tx.Tx, experiment)
}

// DeleteExperiment deletes an experiment by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) DeleteExperiment(ulidOrSlug any) (sql.Result, error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return nil, err
	}
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.DeleteExperiment(arg)
	}
	return crud.Experiments.Delete(tx.Tx, arg)
}

const (
	experimentStatusSQL = "SELECT status FROM experiments WHERE id=:id"
	experimentInfoSQL   = `SELECT
	(SELECT COUNT(*) FROM experiment_test_cases WHERE experiment_id=:id) AS testcase_count,
	(SELECT COUNT(*) FROM experiment_test_cases WHERE experiment_id=:id AND status='pending') AS pending_count,
	(SELECT COUNT(*) FROM experiment_test_cases WHERE experiment_id=:id AND status='running') AS running_count,
	(SELECT COUNT(*) FROM experiment_test_cases WHERE experiment_id=:id AND status='failed') AS failed_count,
	(SELECT COUNT(*) FROM experiment_test_cases WHERE experiment_id=:id AND status='succeeded') AS completed_count
	`
	countExperimentTestCasesSQL = "SELECT COUNT(*) FROM experiment_test_cases WHERE experiment_id=:experiment_id"
	updateExperimentStatusSQL   = "UPDATE experiments SET status=:status WHERE id=:id"
)

// UpdateExperimentStatus checks the status of an experiment and updates it according
// to the statuses of all its associated test cases. This is a complex operation that
// requires several queries, which is why it is a helper method on the store.
func (tx *Txn) UpdateExperimentStatus(experimentID ulid.ULID) (err error) {
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.UpdateExperimentStatus(experimentID)
	}

	// Check the current status of the experiment
	var currentStatus enum.ExperimentStatus
	if err = tx.QueryRow(experimentStatusSQL, sql.Named("id", experimentID)).Scan(&currentStatus); err != nil {
		return err
	}

	// If the experiment is in draft state or is in a completed, errored, or archived state,
	// there are no checks or further action that needs to be performed.
	if currentStatus < enum.ExperimentStatusReady || currentStatus >= enum.ExperimentStatusCompleted {
		return nil
	}

	// Check to see if all test cases have had generations
	var testcases, pending, running, failed, completed int64
	if err = tx.QueryRow(experimentInfoSQL, sql.Named("id", experimentID)).Scan(&testcases, &pending, &running, &failed, &completed); err != nil {
		return err
	}

	// Determine the experiment status
	if pending+running+failed+completed != testcases {
		rlog.WarnAttrs(context.Background(), "experiment has test cases in an unexpected state", slog.Int64("testcases", testcases), slog.Int64("pending", pending), slog.Int64("running", running), slog.Int64("failed", failed), slog.Int64("completed", completed))
	}

	switch {
	case pending > 0 || running > 0:
		currentStatus = enum.ExperimentStatusActive
	case failed > 0:
		currentStatus = enum.ExperimentStatusError
	case testcases > 0 && completed == testcases:
		currentStatus = enum.ExperimentStatusReview
	}

	// TODO: advance experiments from review to completed when all reviews are complete.

	if _, err = tx.Exec(updateExperimentStatusSQL, sql.Named("id", experimentID), sql.Named("status", currentStatus)); err != nil {
		return err
	}

	return nil
}

// ExperimentReady returns true if an experiment has all of the elements required for
// execution. Readiness checks that the status is Ready, that there is a an associated
// model, that there is a context type, that the input and output modalities match the
// models' modalities, that there is a renderer, that there are prompts, and that there
// are at least one associated test case. Because of all of the association checks, this
// function must be called in the database layer, not the API layer.
//
// NOTE: no errors are returned if the experiment is ready.
func (tx *Txn) ExperimentReady(experimentID ulid.ULID) (err error) {
	if b, ok := tx.Tx.(ExperimentStore); ok {
		return b.ExperimentReady(experimentID)
	}

	var experiment *models.Experiment
	if experiment, err = tx.RetrieveExperiment(experimentID); err != nil {
		return err
	}

	if experiment.Status != enum.ExperimentStatusReady {
		return errors.ErrNotRunnableState
	}

	if !experiment.ModelID.Valid || experiment.ModelID.ULID.IsZero() {
		return errors.ErrMissingModel
	}

	if experiment.InputModality.IsZero() {
		return errors.ErrMissingInputModality
	}

	if experiment.InputModality.IsText() && experiment.ContextType.String == "" {
		return errors.ErrMissingContextType
	}

	if experiment.OutputModality.IsZero() {
		return errors.ErrMissingOutputModality
	}

	if experiment.Renderer == render.Unknown {
		return errors.ErrMissingRenderer
	}

	if !experiment.Prompts.Valid || experiment.Prompts.JSONB.IsNull() {
		return errors.ErrMissingPrompts
	}

	// Unmarshal the prompts to check if they are valid.
	var messages prompts.Prompts
	if err = experiment.Prompts.JSONB.UnmarshalTo(&messages); err != nil {
		return errors.ErrMissingPrompts
	}

	if len(messages) == 0 {
		return errors.ErrMissingPrompts
	}

	for _, message := range messages {
		if message.Role == prompts.RoleUnknown || message.Content == "" {
			return errors.ErrMissingPrompts
		}
	}

	// Fetch the associated model to check its modalities.
	var model *models.Model
	if model, err = tx.RetrieveModel(experiment.ModelID.ULID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return errors.ErrMissingModel
		}
		return err
	}

	// Check the modalities
	var unsupported []string
	if model.InputModality.Valid {
		// The model must support every modality requested by the experiment. A
		// multimodal model may support additional modalities.
		if missing := experiment.InputModality &^ model.InputModality.Modality; missing != 0 {
			unsupported = append(unsupported, fmt.Sprintf("%s input", missing.String()))
		}
	}

	if model.OutputModality.Valid {
		// The model must support every modality requested by the experiment. A
		// multimodal model may support additional modalities.
		if missing := experiment.OutputModality &^ model.OutputModality.Modality; missing != 0 {
			unsupported = append(unsupported, fmt.Sprintf("%s output", missing.String()))
		}
	}

	if len(unsupported) > 0 {
		modalityLabel := "modality"
		if len(unsupported) > 1 {
			modalityLabel = "modalities"
		}
		return errors.ModalityMismatchError(fmt.Sprintf(
			"model %q does not support %s",
			model.Name,
			strings.Join(unsupported, " or "),
		) + " " + modalityLabel)
	}

	// If there are tool integrations, the model must support the tools capability.
	if experiment.Capabilities.HasTool() {
		// TODO: Check for tool capabilities.
		/*
			if model.Capabilities.Valid && model.Capabilities.Capability&capabilities.Tools != capabilities.Tools {
				return errors.ErrNoToolsCapability
			}*/
	}

	// Check that test cases are associated with the experiment.
	if experiment.Info == nil || !experiment.Info.TestCaseCount.Valid || experiment.Info.TestCaseCount.Int64 == 0 {
		return errors.ErrNoTestCases
	}

	return nil
}

// --- Experiment Capability Transaction Helpers ---

// Populates the experiment's MCP capability associations.
func (tx *Txn) LoadExperimentCapabilities(experiment *models.Experiment) error {
	if experiment == nil {
		return nil
	}

	capabilities := make(models.ExperimentCapabilities, 0)
	rows, err := tx.Query(experimentCapabilitiesSQL, sql.Named("experiment_id", experiment.ID))
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		capability := &models.ExperimentCapability{}
		if err := rows.Scan(&capability.Type, &capability.ID); err != nil {
			return err
		}
		capabilities = append(capabilities, capability)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	experiment.Capabilities = &capabilities
	return nil
}

// Updates the experiment's capability associations to exactly match the desired
// set and returns the canonical deduplicated selection. The operation is
// intended to be called inside the transaction that creates or updates the
// experiment. Validates that the desired capabilities are valid before
// updating.
func (tx *Txn) ReconcileExperimentCapabilities(experimentID ulid.ULID, desired models.ExperimentCapabilities) (models.ExperimentCapabilities, error) {
	if experimentID.IsZero() {
		return nil, fmt.Errorf("experiment capability reconciliation requires an experiment ID")
	}

	desiredByType := map[resource.Resource]map[ulid.ULID]struct{}{
		resource.IntegrationPrompt:   {},
		resource.IntegrationResource: {},
		resource.IntegrationTool:     {},
	}
	canonical := make(models.ExperimentCapabilities, 0, len(desired))

	// Validate every requested reference before changing any association.
	for _, capability := range desired {
		if capability == nil {
			continue
		}
		if capability.ID.IsZero() {
			return nil, fmt.Errorf("experiment capability ID is required")
		}

		switch capability.Type {
		case resource.IntegrationPrompt,
			resource.IntegrationResource,
			resource.IntegrationTool:
			// Supported capability types
		default:
			return nil, fmt.Errorf("unsupported experiment capability type %d", capability.Type)
		}

		// A map makes duplicate request entries idempotent.
		if _, ok := desiredByType[capability.Type][capability.ID]; !ok {
			desiredByType[capability.Type][capability.ID] = struct{}{}
			canonical = append(canonical, &models.ExperimentCapability{
				Type: capability.Type,
				ID:   capability.ID,
			})
		}
	}

	if err := tx.validateExperimentCapabilityReferences(desiredByType); err != nil {
		return nil, err
	}

	currentByType := map[resource.Resource]map[ulid.ULID]struct{}{
		resource.IntegrationPrompt:   {},
		resource.IntegrationResource: {},
		resource.IntegrationTool:     {},
	}

	// Load all curExp associations with the same single query used for
	// experiment retrieval by using a sparse Experiment fixture.
	curExp := &models.Experiment{}
	curExp.ID = experimentID
	if err := tx.LoadExperimentCapabilities(curExp); err != nil {
		return nil, err
	}
	for _, capability := range *curExp.Capabilities {
		if capability != nil {
			currentByType[capability.Type][capability.ID] = struct{}{}
		}
	}

	// Reconcile only changed rows. Each kind uses one bulk delete and one bulk
	// insert, and unchanged associations are left untouched.
	for _, capabilityTable := range experimentCapabilityTables {
		current := currentByType[capabilityTable.kind]
		desiredIDs := desiredByType[capabilityTable.kind]

		removed := make([]ulid.ULID, 0)
		for id := range current {
			if _, ok := desiredIDs[id]; !ok {
				removed = append(removed, id)
			}
		}
		if err := deleteExperimentCapabilityRows(tx, capabilityTable.table, capabilityTable.column, experimentID, removed); err != nil {
			return nil, err
		}

		added := make([]ulid.ULID, 0)
		for id := range desiredIDs {
			if _, ok := current[id]; !ok {
				added = append(added, id)
			}
		}
		if err := insertExperimentCapabilityRows(tx, capabilityTable.table, capabilityTable.column, experimentID, added); err != nil {
			return nil, err
		}
	}

	return canonical, nil
}

type experimentCapabilityTable struct {
	kind          resource.Resource
	table         string
	column        string
	resourceTable string
}

// Defines the mapping between resource kinds and their corresponding
// experiment capability tables.
var experimentCapabilityTables = [...]experimentCapabilityTable{
	{
		kind:          resource.IntegrationPrompt,
		table:         "experiment_prompts",
		column:        "prompt_id",
		resourceTable: "mcp_prompts",
	},
	{
		kind:          resource.IntegrationResource,
		table:         "experiment_resources",
		column:        "resource_id",
		resourceTable: "mcp_resources",
	},
	{
		kind:          resource.IntegrationTool,
		table:         "experiment_tools",
		column:        "tool_id",
		resourceTable: "mcp_tools",
	},
}

// validateExperimentCapabilityReferences verifies that every requested
// capability ID exists in its corresponding MCP table.
func (tx *Txn) validateExperimentCapabilityReferences(desiredByType map[resource.Resource]map[ulid.ULID]struct{}) (verr error) {
	hasDesired := false
	for _, capabilityTable := range experimentCapabilityTables {
		if len(desiredByType[capabilityTable.kind]) > 0 {
			hasDesired = true
			break
		}
	}
	if !hasDesired {
		return nil
	}

	// NULL is used for an empty type so the query remains valid without
	// special cases.
	validationCounts := make([]string, 0, len(experimentCapabilityTables))
	validationParams := make([]sql.NamedArg, 0)

	// Build a parameterized ID list for each capability type. These lists are
	// substituted into the COUNT subqueries so all reference validation happens
	// in one database round trip.
	for _, capabilityTable := range experimentCapabilityTables {
		ids := desiredByType[capabilityTable.kind]
		placeholders := make([]string, 0, len(ids))
		j := 0
		for id := range ids {
			name := fmt.Sprintf("capability_%s_%d", capabilityTable.kind, j)
			placeholders = append(placeholders, ":"+name)
			validationParams = append(validationParams, sql.Named(name, id))
			j++
		}
		if len(placeholders) == 0 {
			placeholders = append(placeholders, "NULL")
		}
		validationCounts = append(validationCounts, fmt.Sprintf(
			"(SELECT COUNT(*) FROM %s WHERE id IN (%s)) AS %s",
			capabilityTable.resourceTable,
			strings.Join(placeholders, ", "),
			capabilityTable.kind,
		))
	}

	// Prepare the query and scanner args, then query the database.
	query := fmt.Sprintf("SELECT %s", strings.Join(validationCounts, ", "))
	found := make([]int64, len(experimentCapabilityTables))
	scanArgs := make([]any, len(found))
	for i := range found {
		scanArgs[i] = &found[i]
	}

	if err := tx.QueryRow(query, validationParams...).Scan(scanArgs...); err != nil {
		return err
	}

	// Each count represents how many requested IDs exist in its MCP table.
	// A mismatch means at least one requested capability is not valid.
	// Collect a single error for each capability type that is invalid rather
	// than looking up which ID was missing.
	for i, capabilityTable := range experimentCapabilityTables {
		if found[i] != int64(len(desiredByType[capabilityTable.kind])) {
			verr = errors.Join(verr, fmt.Errorf("%s: invalid experiment capability input", capabilityTable.kind))
		}
	}

	return verr
}

// Deletes the given capability IDs from the experiment's capability table.
func deleteExperimentCapabilityRows(tx *Txn, table, idCol string, experimentID ulid.ULID, ids []ulid.ULID) error {
	if len(ids) == 0 {
		return nil
	}

	placeholders := make([]string, len(ids))
	params := []sql.NamedArg{{Name: "experiment_id", Value: experimentID}}
	for i, id := range ids {
		name := fmt.Sprintf("capability_id_%d", i)
		placeholders[i] = ":" + name
		params = append(params, sql.Named(name, id))
	}

	query := fmt.Sprintf(
		"DELETE FROM %s WHERE experiment_id=:experiment_id AND %s IN (%s)",
		table, idCol, strings.Join(placeholders, ", "),
	)
	_, err := tx.Exec(query, params...)
	return err
}

// Inserts the given capability IDs into the experiment's capability table.
func insertExperimentCapabilityRows(tx *Txn, table, idCol string, experimentID ulid.ULID, ids []ulid.ULID) error {
	if len(ids) == 0 {
		return nil
	}

	values := make([]string, len(ids))
	params := make([]sql.NamedArg, 0, len(ids)*2)
	for i, id := range ids {
		experimentName := fmt.Sprintf("experiment_id_%d", i)
		capabilityName := fmt.Sprintf("capability_id_%d", i)
		values[i] = fmt.Sprintf("(:%s, :%s)", experimentName, capabilityName)
		params = append(params,
			sql.Named(experimentName, experimentID),
			sql.Named(capabilityName, id),
		)
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (experiment_id, %s) VALUES %s ON CONFLICT DO NOTHING",
		table, idCol, strings.Join(values, ", "),
	)
	_, err := tx.Exec(query, params...)
	return err
}

// --- Store Methods ---

func (s *Store) ListExperiments(ctx context.Context, filter filter.ListFilter) (out []*models.Experiment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Experiment]
		if cursor, terr = tx.ListExperiments(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateExperiment(experiment)
		return err
	})
}

func (s *Store) CreateExperiments(ctx context.Context, experiments []*models.Experiment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.CreateExperiments(experiments)
	})
}

// ExperimentExists checks whether an experiment exists and returns its ULID.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) ExperimentExists(ctx context.Context, ulidOrSlug any) (uid ulid.ULID, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		uid, terr = tx.ExperimentExists(ulidOrSlug)
		return terr
	})
	return uid, err
}

// RetrieveExperiment returns an experiment by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) RetrieveExperiment(ctx context.Context, ulidOrSlug any) (experiment *models.Experiment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		experiment, terr = tx.RetrieveExperiment(ulidOrSlug)
		return terr
	})
	return experiment, err
}

// Retrieve the evaluation summary by experiment ULID.
func (s *Store) EvaluationSummary(ctx context.Context, experimentID ulid.ULID) (summary *models.EvaluationSummary, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		summary, terr = tx.EvaluationSummary(experimentID)
		return terr
	})
	return summary, err
}

func (s *Store) UpdateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateExperiment(experiment)
	})
}

// DeleteExperiment deletes an experiment by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) DeleteExperiment(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteExperiment(ulidOrSlug)
		return err
	})
}

func (s *Store) UpdateExperimentStatus(ctx context.Context, experimentID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateExperimentStatus(experimentID)
	})
}

//===========================================================================
// ExperimentTestCase
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListExperimentTestCases(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error) {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.ListExperimentTestCases(filter)
	}
	return crud.ExperimentTestCases.List(tx.Tx, filter)
}

func (tx *Txn) MaterializeExperimentTestCases(filter filter.ListFilter) (out []*models.ExperimentTestCase, err error) {
	var cursor tidal.Cursor[*models.ExperimentTestCase]
	if cursor, err = tx.ListExperimentTestCases(filter); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()
	return cursor.List()
}

func (tx *Txn) CreateExperimentTestCase(row *models.ExperimentTestCase) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.CreateExperimentTestCase(row)
	}
	return crud.ExperimentTestCases.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveExperimentTestCase(experimentID, testCaseVersionID ulid.ULID) (etc *models.ExperimentTestCase, err error) {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.RetrieveExperimentTestCase(experimentID, testCaseVersionID)
	}

	// Fetch the experiment test case
	if etc, err = crud.ExperimentTestCases.Retrieve(tx.Tx, sql.Named("experiment_id", experimentID), sql.Named("test_case_version_id", testCaseVersionID)); err != nil {
		return nil, err
	}

	// Fetch the associated models
	if etc.Experiment, err = tx.RetrieveExperiment(experimentID); err != nil {
		return nil, err
	}
	if etc.Experiment.ModelID.Valid && !etc.Experiment.ModelID.ULID.IsZero() {
		if etc.Experiment.Model, err = tx.RetrieveModel(etc.Experiment.ModelID.ULID); err != nil {
			return nil, err
		}
	}
	if etc.TestCaseVersion, err = tx.RetrieveTestCaseVersion(testCaseVersionID); err != nil {
		return nil, err
	}
	if etc.TestCase, err = tx.RetrieveTestCase(etc.TestCaseVersion.TestCaseID); err != nil {
		return nil, err
	}

	return etc, nil
}

func (tx *Txn) UpdateExperimentTestCase(row *models.ExperimentTestCase) error {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.UpdateExperimentTestCase(row)
	}
	return crud.ExperimentTestCases.Update(tx.Tx, row)
}

// claimExperimentTestCaseGenerationSQL is the SQL statement used to claim a test
// case generation task atomically.
const claimExperimentTestCaseGenerationSQL = `
		UPDATE experiment_test_cases
		SET status=:status, radish_id=:radish_id, modified=:modified
		WHERE experiment_id=:experiment_id
		  AND test_case_version_id=:test_case_version_id
		  AND (radish_id IS NULL OR radish_id=:claim_task_id)
		  AND status NOT IN ('succeeded', 'failed')
	`

// ClaimExperimentTestCaseGeneration records taskID as the sole generation task
// allowed to execute row. It returns false when another task has already claimed
// the association.
func (tx *Txn) ClaimExperimentTestCaseGeneration(row *models.ExperimentTestCase, taskID int64) (claimed bool, err error) {
	row.Status = status.Running
	row.RadishID = sql.NullInt64{Int64: taskID, Valid: true}
	row.Prepare(tidal.Update)

	var result sql.Result
	if result, err = tx.Exec(claimExperimentTestCaseGenerationSQL,
		sql.Named("status", row.Status),
		sql.Named("radish_id", row.RadishID),
		sql.Named("modified", row.Modified),
		sql.Named("experiment_id", row.ExperimentID),
		sql.Named("test_case_version_id", row.TestCaseVersionID),
		sql.Named("claim_task_id", taskID),
	); err != nil {
		return false, err
	}

	var affected int64
	if affected, err = result.RowsAffected(); err != nil {
		return false, err
	}
	return affected == 1, nil
}

func (tx *Txn) DeleteExperimentTestCase(experimentID, testCaseVersionID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.DeleteExperimentTestCase(experimentID, testCaseVersionID)
	}
	return crud.ExperimentTestCases.Delete(tx.Tx, sql.Named("experiment_id", experimentID), sql.Named("test_case_version_id", testCaseVersionID))
}

// --- Store Methods ---

func (s *Store) ListExperimentTestCases(ctx context.Context, filter filter.ListFilter) (out []*models.ExperimentTestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.ExperimentTestCase]
		if cursor, terr = tx.ListExperimentTestCases(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateExperimentTestCase(ctx context.Context, row *models.ExperimentTestCase) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateExperimentTestCase(row)
		return err
	})
}

func (s *Store) RetrieveExperimentTestCase(ctx context.Context, experimentID, testCaseVersionID ulid.ULID) (row *models.ExperimentTestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveExperimentTestCase(experimentID, testCaseVersionID)
		return terr
	})
	return row, err
}

func (s *Store) UpdateExperimentTestCase(ctx context.Context, row *models.ExperimentTestCase) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateExperimentTestCase(row)
	})
}

func (s *Store) DeleteExperimentTestCase(ctx context.Context, experimentID, testCaseVersionID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteExperimentTestCase(experimentID, testCaseVersionID)
		return err
	})
}
