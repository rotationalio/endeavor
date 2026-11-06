package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/evaluation"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// RefineExperimentHistory is a port of refine_history.py from Compass2. Unlike
// RefineExperiment, which changes parts of one experiment, it reads every experiment
// of the task (oldest first) and asks the history release to write a whole new
// experiment: name, slug, description, modalities, prompts, model, and rationale.
// The new experiment is created as a draft with the newest experiment's technical
// settings and test cases.
//
// NOTE: refine_history.py also marks the new experiment ready, which schedules its
// generations. This handler leaves it as a draft so it can be reviewed before running.
func (s *Server) RefineExperimentHistory(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		id          any
		userID      ulid.ULID
		task        *models.Task
		agent       *models.Agent
		metrics     []*models.Metric
		allModels   []*models.Model
		experiments []*models.Experiment
		newest      *models.Experiment
	)

	if s.refine == nil {
		return api.Error(http.StatusServiceUnavailable, errors.New("refine is not configured"), "refinement releases are not configured; set ENDEAVOR_REFINE_URL")
	}
	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}
	if userID, herr = userFromClaims(c); herr != nil {
		return herr
	}

	if task, err = s.store.RetrieveTask(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Task)
	}
	if agent, err = s.store.RetrieveAgent(ctx, task.AgentID); err != nil {
		return s.ReplyStoreError(err, resource.Agent)
	}
	if metrics, err = s.store.ListMetricsForTask(ctx, task.ID, filter.New()); err != nil {
		return s.ReplyStoreError(err, resource.Metric)
	}
	if allModels, err = s.store.ListModels(ctx, filter.New()); err != nil {
		return s.ReplyStoreError(err, resource.Model)
	}
	if experiments, err = s.store.ListExperiments(ctx, filter.Where("task_id", filter.Eq, task.ID)); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}
	if len(experiments) == 0 {
		return api.Error(http.StatusUnprocessableEntity, errors.New("no experiments"), "the task has no experiments, so there is no history to refine")
	}

	// Oldest first.
	sort.SliceStable(experiments, func(i, j int) bool {
		return experiments[i].Created.Time().Before(experiments[j].Created.Time())
	})

	// The list query does not load every association, so read the newest in full.
	if newest, err = s.store.RetrieveExperiment(ctx, experiments[len(experiments)-1].ID); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	// Step 1: build the release input from the whole history.
	var (
		rows    = make([]map[string]any, 0, len(experiments))
		usedIn  modality.Modality
		usedOut modality.Modality
	)
	for _, e := range experiments {
		var row map[string]any
		if row, herr = s.historyExperimentInput(ctx, e, metrics); herr != nil {
			return herr
		}
		rows = append(rows, row)
		usedIn |= e.InputModality
		usedOut |= e.OutputModality
	}

	// One model must support every modality any experiment uses, so the new
	// experiment can use any of them.
	offered := modelsCovering(allModels, usedIn, usedOut)
	if len(offered) == 0 {
		rlog.Warn("refine history: no model covers every modality in the history", "input", usedIn.String(), "output", usedOut.String())
	}

	payload := map[string]any{
		"agent":            refineAgentInput(agent),
		"task":             map[string]any{"name": task.Name, "description": task.Description.String},
		"metrics":          refineMetricsInput(metrics),
		"experiments":      rows,
		"available_models": offered,
	}

	rlog.Info("refine history: calling history release", "task", task.ID.String(), "experiments", len(experiments))
	output, err := s.refine.RefineHistory(ctx, s.conf.Refine, payload)
	if err != nil {
		rlog.Error("refine history: release failed", "error", err)
		return api.Error(http.StatusBadGateway, err, "history refinement failed")
	}
	if data, merr := json.MarshalIndent(output, "", "  "); merr == nil {
		rlog.Info("refine history response:\n" + string(data))
	}

	// Step 2: check the output before anything is created.
	if err = compass.ValidateHistoryOutput(output, offeredModels(offered, allModels)); err != nil {
		rlog.Error("refine history: invalid release output", "error", err)
		return api.Error(http.StatusUnprocessableEntity, err, err.Error())
	}

	// Step 3: create the new experiment.
	created, herr := s.createHistoryExperiment(ctx, userID, task, newest, output)
	if herr != nil {
		return herr
	}
	telemetry.IncrExperimentsCounter(ctx, telemetry.UserAttributes(c)...)

	if htmx.IsHTMXRequest(c) {
		htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+created.ID.String()+"/edit?created=1")
		return nil
	}
	c.JSON(http.StatusCreated, gin.H{"experiment": api.NewExperiment(created), "history": output})
	return nil
}

// historyExperimentInput is one experiment of the history: its prompts, results,
// and feedback (the Go version of utils.experiment_input plus its status).
func (s *Server) historyExperimentInput(ctx context.Context, e *models.Experiment, metrics []*models.Metric) (map[string]any, *errors.HTTPError) {
	row := refineExperimentInput(api.NewExperiment(e))
	row["status"] = e.Status.String()

	generations, err := s.store.ListGenerations(ctx, filter.Where("experiment_id", filter.Eq, e.ID))
	if err != nil {
		return nil, s.ReplyStoreError(err, resource.Generation)
	}

	feedback := make([]map[string]any, 0, len(generations))
	for _, g := range generations {
		item, herr := s.historyGenerationInput(ctx, g, metrics)
		if herr != nil {
			return nil, herr
		}
		feedback = append(feedback, item)
	}
	row["generation_feedback"] = feedback

	comments, herr := s.commentContents(ctx, e.ID, enum.ContentTypeExperiment)
	if herr != nil {
		return nil, herr
	}
	row["comments"] = comments
	return row, nil
}

// historyGenerationInput is one generation with its rendered prompts, output, run
// details, metric values, and comments.
func (s *Server) historyGenerationInput(ctx context.Context, g *models.Generation, metrics []*models.Metric) (map[string]any, *errors.HTTPError) {
	var scores []*models.Score
	if err := s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		var cursor interface {
			List() ([]*models.Score, error)
			CloseRows() error
		}
		if cursor, err = tx.ListScores(filter.Where("generation_id", filter.Eq, g.ID)); err != nil {
			return err
		}
		defer cursor.CloseRows()
		scores, err = cursor.List()
		return err
	}); err != nil {
		return nil, s.ReplyStoreError(err, resource.Generation)
	}

	// Human scores by metric. Computed system metrics are evaluated from the generation.
	byMetric := make(map[ulid.ULID]float64, len(scores))
	for _, score := range scores {
		byMetric[score.MetricID] = score.Score
	}

	values := make(map[string]any, len(metrics))
	for _, m := range metrics {
		key := m.Slug
		if key == "" {
			key = m.Name
		}

		if m.System && m.SystemID.Valid {
			if value, err := evaluation.Score(m.SystemID.Int16, g); err == nil {
				values[key] = value
			}
			continue
		}
		if value, ok := byMetric[m.ID]; ok {
			values[key] = value
		}
	}

	comments, herr := s.commentContents(ctx, g.ID, enum.ContentTypeGeneration)
	if herr != nil {
		return nil, herr
	}

	gen := api.NewGeneration(g)
	title := gen.Title
	if title == "" {
		title = gen.ID.String()
	}

	return map[string]any{
		"title":                  title,
		"context":                nestedJSONText(gen.Context),
		"rendered_system_prompt": renderedMessage(gen.Prompt, prompts.RoleSystem),
		"rendered_user_prompt":   renderedMessage(gen.Prompt, prompts.RoleUser),
		"output":                 gen.OutputText,
		"error":                  gen.Error,
		"latency":                gen.Latency,
		"total_tokens":           gen.TotalTokens,
		"api_cost":               gen.APICost,
		"energy_cost":            gen.EnergyCost,
		"metrics":                values,
		"comments":               comments,
	}, nil
}

// commentContents returns the text of every comment on an object.
func (s *Server) commentContents(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType) ([]string, *errors.HTTPError) {
	comments, err := s.store.ListComments(ctx, filter.Where("object_id", filter.Eq, objectID).And("object_type", filter.Eq, objectType))
	if err != nil {
		return nil, s.ReplyStoreError(err, resource.Comment)
	}

	out := make([]string, 0, len(comments))
	for _, comment := range comments {
		out = append(out, comment.Content)
	}
	return out, nil
}

// nestedJSONText returns a generation's input as text: a JSON string is unquoted so
// it matches what is substituted into the Go template (most commonly {{ .context }}).
func nestedJSONText(v api.NestedJSON) string {
	if len(v) == 0 {
		return ""
	}

	var text string
	if err := json.Unmarshal(v, &text); err == nil {
		return text
	}
	return string(v)
}

// renderedMessage returns the content of the first chat message with the role.
func renderedMessage(messages []*api.Message, role prompts.Role) string {
	for _, m := range messages {
		if m != nil && m.Role == role {
			return m.Content
		}
	}
	return ""
}

// offeredModels converts the models sent to the release into the form used to check
// its output. The modalities are read from the models themselves.
func offeredModels(offered []map[string]any, all []*models.Model) []compass.OfferedModel {
	out := make([]compass.OfferedModel, 0, len(offered))
	for _, o := range offered {
		id, _ := o["id"].(string)
		for _, m := range all {
			if m.ID.String() == id {
				out = append(out, compass.OfferedModel{
					ID:             id,
					Name:           m.Name,
					InputModality:  modalityNames(m.InputModality.Modality),
					OutputModality: modalityNames(m.OutputModality.Modality),
				})
				break
			}
		}
	}
	return out
}

// modalityNames returns the names of the modalities that are set.
func modalityNames(m modality.Modality) []string {
	data, err := json.Marshal(m)
	if err != nil {
		return nil
	}

	var names []string
	_ = json.Unmarshal(data, &names)
	return names
}

// createHistoryExperiment creates the experiment the release wrote. The release sets
// what the experiment is; the technical settings come from the newest experiment
// because the release does not write them. Parameters are kept only when the model is
// the newest experiment's, since another model would not accept them.
func (s *Server) createHistoryExperiment(ctx context.Context, userID ulid.ULID, task *models.Task, newest *models.Experiment, output map[string]any) (*models.Experiment, *errors.HTTPError) {
	base := api.NewExperiment(newest)

	var (
		in  modality.Modality
		out modality.Modality
		err error
	)
	if in, err = modality.Parse(modalityList(output["input_modality"])); err != nil {
		return nil, api.Error(http.StatusUnprocessableEntity, err, "invalid input_modality")
	}
	if out, err = modality.Parse(modalityList(output["output_modality"])); err != nil {
		return nil, api.Error(http.StatusUnprocessableEntity, err, "invalid output_modality")
	}

	var modelID ulid.ULID
	if modelID, err = ulid.Parse(stringOr(output["model_id"], "")); err != nil {
		return nil, api.Error(http.StatusUnprocessableEntity, err, "invalid model_id")
	}

	req := &api.Experiment{
		Name:        strings.TrimSpace(stringOr(output["name"], "")),
		Slug:        strings.TrimSpace(stringOr(output["slug"], "")),
		Description: stringOr(output["description"], ""),
		Prompts: []*api.Prompt{
			{Index: 0, Role: prompts.RoleSystem, Template: stringOr(output["system_prompt"], "")},
			{Index: 1, Role: prompts.RoleUser, Template: stringOr(output["user_prompt"], "")},
		},
		ContextType:    defaultString(base.ContextType, "text/plain"),
		InputTypes:     defaultStrings(base.InputTypes, "text/plain"),
		InputModality:  in,
		OutputTypes:    defaultStrings(base.OutputTypes, "text/plain"),
		OutputModality: out,
		ModelID:        modelID,
		Renderer:       base.Renderer,
		Capabilities:   base.Capabilities,
	}
	if req.Renderer == render.Unknown {
		req.Renderer = render.Go
	}
	if modelID == base.ModelID {
		req.Parameters = base.Parameters
	}

	if err = req.Validate(http.MethodPost); err != nil {
		return nil, api.Error(http.StatusUnprocessableEntity, err, "could not validate experiment data")
	}

	var experiment *models.Experiment
	if experiment, err = req.Model(); err != nil {
		return nil, api.Error(http.StatusInternalServerError, err, "could not process experiment data")
	}
	experiment.Status = enum.ExperimentStatusDraft
	experiment.TaskID = task.ID

	// Link the newest experiment's test cases, falling back to the latest version of
	// every test case of the task.
	versionIDs, herr := s.historyTestCaseVersions(ctx, task.ID, newest.ID)
	if herr != nil {
		return nil, herr
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if _, err = tx.CreateExperiment(experiment); err != nil {
			return err
		}

		if _, err = tx.CreateReview(&models.Review{
			ExperimentID: experiment.ID,
			UserID:       userID,
			Status:       enum.ReviewStatusInvited,
		}); err != nil {
			return err
		}

		if req.Capabilities != nil && experiment.Capabilities != nil {
			var capabilities models.ExperimentCapabilities
			if capabilities, err = tx.ReconcileExperimentCapabilities(experiment.ID, *experiment.Capabilities); err != nil {
				return err
			}
			experiment.Capabilities = &capabilities
		}

		for _, versionID := range versionIDs {
			if _, err = tx.CreateExperimentTestCase(&models.ExperimentTestCase{
				ExperimentID:      experiment.ID,
				TestCaseVersionID: versionID,
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		rlog.Error("refine history: could not create the experiment", "error", err)
		return nil, s.ReplyStoreError(err, resource.Experiment)
	}

	rlog.Info("refine history: created experiment", "id", experiment.ID.String(), "slug", experiment.Slug, "test_cases", len(versionIDs))
	return experiment, nil
}

// historyTestCaseVersions returns the test case versions linked to the newest
// experiment, or the task's current versions if it has none.
func (s *Server) historyTestCaseVersions(ctx context.Context, taskID, newestID ulid.ULID) (ids []ulid.ULID, herr *errors.HTTPError) {
	var linked []*models.ExperimentTestCase
	if err := s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		linked, err = tx.MaterializeExperimentTestCases(filter.Where("experiment_id", filter.Eq, newestID))
		return err
	}); err != nil {
		return nil, s.ReplyStoreError(err, resource.TestCase)
	}

	for _, link := range linked {
		ids = append(ids, link.TestCaseVersionID)
	}
	if len(ids) > 0 {
		return ids, nil
	}

	versions, err := s.compassTaskTestCaseVersions(ctx, taskID)
	if err != nil {
		return nil, s.ReplyStoreError(err, resource.TestCase)
	}
	for _, version := range versions {
		ids = append(ids, version.ID)
	}
	return ids, nil
}

// modalityList reads a JSON array of strings from a decoded release output.
func modalityList(v any) []string {
	items, _ := v.([]any)
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func defaultString(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

func defaultStrings(v []string, fallback string) []string {
	if len(v) == 0 {
		return []string{fallback}
	}
	return v
}
