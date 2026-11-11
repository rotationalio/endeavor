package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// maxRefineModels caps the models offered to the combined refinement release.
const maxRefineModels = 25

// refineInput is the loaded context shared by the refine handlers.
type refineInput struct {
	experiment *api.Experiment
	model      *models.Experiment
	allModels  []*models.Model
	base       map[string]any // agent, task, experiment, and metrics for the release
}

// loadRefineInput reads the experiment named in the route and builds the release input.
func (s *Server) loadRefineInput(ctx context.Context, c *gin.Context) (*refineInput, *errors.HTTPError) {
	var (
		err        error
		id         any
		herr       *errors.HTTPError
		experiment *models.Experiment
		task       *models.Task
		agent      *models.Agent
		metrics    []*models.Metric
		allModels  []*models.Model
	)

	if s.refine == nil {
		return nil, api.Error(http.StatusServiceUnavailable, errors.New("refine is not configured"), "refinement releases are not configured; set ENDEAVOR_REFINE_URL")
	}
	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return nil, herr
	}
	if experiment, err = s.store.RetrieveExperiment(ctx, id); err != nil {
		return nil, s.ReplyStoreError(err, resource.Experiment)
	}
	if task, err = s.store.RetrieveTask(ctx, experiment.TaskID); err != nil {
		return nil, s.ReplyStoreError(err, resource.Task)
	}
	if agent, err = s.store.RetrieveAgent(ctx, task.AgentID); err != nil {
		return nil, s.ReplyStoreError(err, resource.Agent)
	}
	if metrics, err = s.store.ListMetricsForTask(ctx, task.ID, filter.New()); err != nil {
		return nil, s.ReplyStoreError(err, resource.Metric)
	}
	if allModels, err = s.store.ListModels(ctx, filter.New()); err != nil {
		return nil, s.ReplyStoreError(err, resource.Model)
	}

	if experiment.Status != enum.ExperimentStatusDraft {
		return nil, api.Error(http.StatusConflict, errors.New("experiment is not a draft"), "only draft experiments can be refined")
	}

	apiExperiment := api.NewExperiment(experiment)
	experimentInput := refineExperimentInput(apiExperiment)

	// A cloned draft is refined with the generations and comments of the experiment
	// it was cloned from. An experiment from scratch has none (left blank).
	if cloneID := c.PostForm("cloned_from"); cloneID != "" {
		sourceID, perr := ulid.Parse(cloneID)
		if perr != nil {
			return nil, api.Error(http.StatusBadRequest, perr, "invalid cloned_from experiment id")
		}
		if sourceID != experiment.ID {
			source, serr := s.store.RetrieveExperiment(ctx, sourceID)
			if serr != nil {
				return nil, s.ReplyStoreError(serr, resource.Experiment)
			}
			if source.TaskID == experiment.TaskID {
				var sourceInput map[string]any
				if sourceInput, herr = s.historyExperimentInput(ctx, source, metrics); herr != nil {
					return nil, herr
				}
				experimentInput["generation_feedback"] = sourceInput["generation_feedback"]
				experimentInput["comments"] = sourceInput["comments"]
			}
		}
	}

	return &refineInput{
		experiment: apiExperiment,
		model:      experiment,
		allModels:  allModels,
		base: map[string]any{
			"agent":      refineAgentInput(agent),
			"task":       map[string]any{"name": task.Name, "description": task.Description.String},
			"experiment": experimentInput,
			"metrics":    refineMetricsInput(metrics),
		},
	}, nil
}

// RefineExperiment is a port of refine_combined.py from Compass2. It sends the
// experiment as the context of the combined refinement release for the features
// selected in the form (prompts, description, model, model_params), then applies
// the result to the draft experiment. Features that are not selected are untouched.
func (s *Server) RefineExperiment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	features, herr := refineFeaturesFromForm(c)
	if herr != nil {
		return herr
	}
	want := make(map[string]bool, len(features))
	for _, f := range features {
		want[f] = true
	}

	in, herr := s.loadRefineInput(ctx, c)
	if herr != nil {
		return herr
	}

	// Step 1: combined refinement of the selected features.
	rlog.Info("refine: calling combined release", "experiment", in.experiment.ID.String(), "features", features)
	offered := refineAvailableModels(in.allModels, in.model)
	combined, err := s.refine.RefineExperiment(ctx, s.conf.Refine, in.base, features, offered)
	if err != nil {
		rlog.Error("refine: combined release failed", "error", err)
		return api.Error(http.StatusBadGateway, err, "combined refinement failed")
	}

	out := gin.H{"features": features, "combined": combined}

	// Patch always replaces parameters, so carry the current ones over unless changed below.
	patch := &api.Experiment{Parameters: in.experiment.Parameters}
	if want[compass.FeaturePrompts] {
		patch.Prompts = refinedPrompts(in.experiment, combined)
	}
	if want[compass.FeatureDescription] {
		patch.Description = stringOr(combined["experiment_description"], "")
	}

	// The model parameters use the chosen model when the model feature is on, otherwise
	// the experiment's current model.
	target := currentModel(in)
	if want[compass.FeatureModel] {
		modelID, _ := combined["model_id"].(string)
		chosen := offeredModel(in, offered, modelID)
		if chosen == nil {
			rlog.Error("refine: model_id was not offered; keeping the current model", "model_id", modelID)
			out["model_error"] = "model_id " + modelID + " is not in available_models"
		} else {
			patch.ModelID = chosen.ID
			target = chosen
			// A changed model cannot keep the previous model's parameters.
			if chosen.ID != in.experiment.ModelID {
				patch.Parameters = api.NestedJSON("{}")
			}
		}
	}

	// Step 2: model parameters.
	if want[compass.FeatureModelParams] {
		if target == nil {
			out["model_params_error"] = "the experiment has no model to choose parameters for"
		} else if params, perr := s.refineModelParams(ctx, in, combined, target); perr != nil {
			rlog.Error("refine: model params release failed", "error", perr)
			out["model_params_error"] = perr.Error()
		} else {
			out["model_params"] = params
			if len(params) > 0 {
				data, _ := json.Marshal(params)
				patch.Parameters = api.NestedJSON(data)
			}
		}
	}

	return s.applyRefinement(ctx, c, in, patch, out)
}

// refineFeaturesFromForm reads the selected features from the request and validates them.
func refineFeaturesFromForm(c *gin.Context) ([]string, *errors.HTTPError) {
	valid := make(map[string]struct{}, len(compass.RefineFeatureNames))
	for _, name := range compass.RefineFeatureNames {
		valid[name] = struct{}{}
	}

	seen := make(map[string]struct{})
	features := make([]string, 0, len(compass.RefineFeatureNames))
	for _, name := range c.PostFormArray("features") {
		if _, ok := valid[name]; !ok {
			return nil, api.Error(http.StatusBadRequest, errors.New("unknown feature"), "unknown refine feature "+name)
		}
		if _, dup := seen[name]; !dup {
			seen[name] = struct{}{}
			features = append(features, name)
		}
	}
	if len(features) == 0 {
		return nil, api.Error(http.StatusBadRequest, errors.New("no features"), "select at least one feature to refine")
	}
	return features, nil
}

// currentModel returns the experiment's configured model, or nil.
func currentModel(in *refineInput) *models.Model {
	if in.experiment.ModelID.IsZero() {
		return nil
	}
	for _, m := range in.allModels {
		if m.ID == in.experiment.ModelID {
			return m
		}
	}
	return nil
}

// offeredModel returns the model with the given ID only if it was offered to the release.
func offeredModel(in *refineInput, offered []map[string]any, modelID string) *models.Model {
	if modelID == "" {
		return nil
	}
	for _, o := range offered {
		if o["id"] != modelID {
			continue
		}
		for _, m := range in.allModels {
			if m.ID.String() == modelID {
				return m
			}
		}
	}
	return nil
}

// refineModelParams runs the parameter release and returns tag to value for the
// parameters the model supports.
func (s *Server) refineModelParams(ctx context.Context, in *refineInput, combined map[string]any, chosen *models.Model) (map[string]any, error) {
	modelID := chosen.ID.String()
	supported := supportedParameters(chosen)
	cfg := s.conf.Refine

	payload := map[string]any{
		"experiment": map[string]any{
			"experiment_name":        in.experiment.Name,
			"experiment_description": stringOr(combined["experiment_description"], in.experiment.Description),
			"model_id":               modelID,
			"rationale":              stringOr(combined["rationale"], ""),
			"system_prompt":          stringOr(combined["system_prompt"], promptTemplate(in.experiment, prompts.RoleSystem)),
			"user_prompt":            stringOr(combined["user_prompt"], promptTemplate(in.experiment, prompts.RoleUser)),
		},
		"model": map[string]any{
			"id":                   modelID,
			"name":                 chosen.Name,
			"description":          chosen.Description.String,
			"supported_parameters": supported,
		},
		"current_parameters": nil,
	}

	result, err := s.refine.Run(ctx, cfg.ModelParamsAgent, cfg.ModelParamsTask, cfg.ModelParamsURL, payload)
	if err != nil {
		return nil, err
	}
	if echoed, _ := result["model_id"].(string); echoed != modelID {
		return nil, fmt.Errorf("parameter output model_id %q does not match %q", echoed, modelID)
	}

	allowed := make(map[string]struct{}, len(supported))
	for _, p := range supported {
		allowed[stringOr(p["tag"], "")] = struct{}{}
	}

	params := make(map[string]any)
	list, _ := result["parameters"].([]any)
	for _, item := range list {
		p, _ := item.(map[string]any)
		tag, _ := p["tag"].(string)
		if _, ok := allowed[tag]; !ok || tag == "" {
			rlog.Warn("refine: skipping unsupported parameter", "tag", tag)
			continue
		}
		params[tag] = p["value"]
	}
	return params, nil
}

// refinedPrompts returns the experiment's prompts with the system and user
// templates replaced by the refined text, keeping every other field.
func refinedPrompts(e *api.Experiment, combined map[string]any) []*api.Prompt {
	out := make([]*api.Prompt, 0, len(e.Prompts)+2)
	for _, p := range e.Prompts {
		if p != nil {
			cp := *p
			out = append(out, &cp)
		}
	}

	for role, key := range map[prompts.Role]string{prompts.RoleSystem: "system_prompt", prompts.RoleUser: "user_prompt"} {
		text, _ := combined[key].(string)
		if text == "" {
			continue
		}

		found := false
		for _, p := range out {
			if p.Role == role {
				p.Template, found = text, true
				break
			}
		}
		if !found {
			idx := uint(0)
			if role == prompts.RoleUser {
				idx = 1
			}
			out = append(out, &api.Prompt{Index: idx, Role: role, Template: text})
		}
	}
	return out
}

// applyRefinement patches the draft experiment with the refined values, then
// replies with the release outputs. The page reloads to show the new values.
func (s *Server) applyRefinement(ctx context.Context, c *gin.Context, in *refineInput, patch *api.Experiment, out gin.H) *errors.HTTPError {
	patch.Renderer = in.model.Renderer
	if patch.Renderer == render.Unknown {
		patch.Renderer = render.Go
	}

	if err := s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		var experiment *models.Experiment
		if experiment, err = tx.RetrieveExperiment(in.model.ID); err != nil {
			return err
		}
		if err = patch.Patch(experiment); err != nil {
			return err
		}
		return tx.UpdateExperiment(experiment)
	}); err != nil {
		rlog.Error("refine: could not update the experiment", "error", err)
		return s.ReplyStoreError(err, resource.Experiment)
	}

	out["applied"] = true
	return s.replyRefine(c, out)
}

func (s *Server) replyRefine(c *gin.Context, out gin.H) *errors.HTTPError {
	if data, err := json.MarshalIndent(out, "", "  "); err == nil {
		rlog.Info("refine response:\n" + string(data))
	}
	c.JSON(http.StatusOK, out)
	return nil
}

func refineAgentInput(agent *models.Agent) map[string]any {
	var (
		objective string
		endUsers  string
		sponsor   any
		criteria  = []string{}
	)

	if agent.BAO != nil {
		bao := api.NewBAO(agent.BAO)
		objective = bao.Objectives
		for i, u := range bao.EndUsers {
			if i > 0 {
				endUsers += "\n"
			}
			endUsers += u
		}

		var kpis []api.KPI
		if len(bao.KPIs) > 0 && json.Unmarshal(bao.KPIs, &kpis) == nil {
			for _, kpi := range kpis {
				if kpi.Criteria != "" {
					criteria = append(criteria, kpi.Criteria)
				}
			}
		}

		var sp struct {
			Name string `json:"name"`
		}
		if len(bao.Sponsor) > 0 && json.Unmarshal(bao.Sponsor, &sp) == nil && sp.Name != "" {
			sponsor = sp.Name
		}
	}

	return map[string]any{
		"name":        agent.Name,
		"description": agent.Description.String,
		"bao": map[string]any{
			"objective":        objective,
			"success_criteria": criteria,
			"end_users":        endUsers,
			"sponsor":          sponsor,
		},
	}
}

// refineExperimentInput describes the experiment being refined. Generations and
// comments are empty because the experiment is still a draft.
func refineExperimentInput(e *api.Experiment) map[string]any {
	created := ""
	if !e.Created.IsZero() {
		created = e.Created.Format("2006-01-02T15:04:05")
	}

	return map[string]any{
		"id":                  e.ID.String(),
		"name":                e.Name,
		"created":             created,
		"description":         e.Description,
		"model_id":            e.ModelID.String(),
		"model_name":          e.ModelName,
		"system_prompt":       promptTemplate(e, prompts.RoleSystem),
		"user_prompt":         promptTemplate(e, prompts.RoleUser),
		"generation_feedback": []any{},
		"comments":            []any{},
	}
}

func promptTemplate(e *api.Experiment, role prompts.Role) string {
	for _, p := range e.Prompts {
		if p != nil && p.Role == role {
			return p.Template
		}
	}
	return ""
}

func refineMetricsInput(metrics []*models.Metric) map[string]any {
	out := make(map[string]any, len(metrics))
	for _, m := range metrics {
		key := m.Slug
		if key == "" {
			key = m.Name
		}
		out[key] = map[string]any{
			"name":        m.Name,
			"type":        m.Scoring.String(),
			"description": m.Description.String,
		}
	}
	return out
}

// refineAvailableModels returns the models whose modalities cover the
// experiment's, capped at maxRefineModels.
func refineAvailableModels(all []*models.Model, e *models.Experiment) []map[string]any {
	return modelsCovering(all, e.InputModality, e.OutputModality)
}

// modelsCovering returns the models whose input and output modalities include all
// of the given ones, capped at maxRefineModels. The modalities are sent as values
// (which serialize to string arrays), as the releases expect lists.
func modelsCovering(all []*models.Model, input, output modality.Modality) []map[string]any {
	out := make([]map[string]any, 0, maxRefineModels)
	for _, m := range all {
		if len(out) >= maxRefineModels {
			break
		}
		if input&m.InputModality.Modality != input || output&m.OutputModality.Modality != output {
			continue
		}

		name := m.Name
		if name == "" {
			name = m.ID.String()
		}
		out = append(out, map[string]any{
			"id":              m.ID.String(),
			"name":            name,
			"description":     m.Description.String,
			"input_modality":  m.InputModality.Modality,
			"output_modality": m.OutputModality.Modality,
		})
	}
	return out
}

// supportedParameters extracts the tag, display, and category of every
// parameter the model supports.
func supportedParameters(m *models.Model) []map[string]any {
	out := []map[string]any{}
	if !m.Parameters.Valid {
		return out
	}

	var params []map[string]any
	if err := json.Unmarshal(m.Parameters.JSONB, &params); err != nil {
		return out
	}

	for _, p := range params {
		out = append(out, map[string]any{
			"tag":      stringOr(p["tag"], ""),
			"display":  stringOr(p["display"], ""),
			"category": stringOr(p["category"], ""),
		})
	}
	return out
}

func stringOr(v any, fallback string) string {
	if s, ok := v.(string); ok && s != "" {
		return s
	}
	return fallback
}
