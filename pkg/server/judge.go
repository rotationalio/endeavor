package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// scoreValuesByType describes the scores the server accepts for a metric without options
// (see api.ScoreValidator), so the judge only proposes values that can be saved.
var scoreValuesByType = map[string]string{
	"boolean":        "0, 1",
	"3-point-likert": "-1, 0, 1",
	"5-point-likert": "-2, -1, 0, 1, 2",
	"numeric":        "a number from 0 to 1",
}

// judgeEnabled reports whether the judge release is configured.
func (s *Server) judgeEnabled() bool {
	return s.refine != nil && (s.conf.Refine.JudgeAgent != "" || s.conf.Refine.JudgeURL != "")
}

// judgeWait and judgeTimeout bound how long an invited Compass user waits for an
// experiment's generations to finish before giving up.
const (
	judgeWait    = 10 * time.Second
	judgeTimeout = 2 * time.Hour
)

// startJudge begins Compass's review of the experiment in the background. It is called
// when the Compass user is invited. If the generations are still running, it waits for
// them to finish first.
func (s *Server) startJudge(experimentID ulid.ULID) {
	if !s.judgeEnabled() {
		rlog.Warn("judge: Compass was invited but the judge release is not configured", "experiment", experimentID.String())
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), judgeTimeout)
		defer cancel()

		for {
			experiment, err := s.store.RetrieveExperiment(ctx, experimentID)
			if err != nil {
				rlog.Error("judge: could not read experiment", "experiment", experimentID.String(), "error", err)
				return
			}

			switch experiment.Status {
			case enum.ExperimentStatusReview, enum.ExperimentStatusCompleted:
				if herr := s.runJudge(ctx, experimentID); herr != nil {
					rlog.Error("judge: review failed", "experiment", experimentID.String(), "error", herr.Error())
				}
				return
			case enum.ExperimentStatusError, enum.ExperimentStatusArchived:
				rlog.Warn("judge: experiment cannot be reviewed", "experiment", experimentID.String(), "status", experiment.Status.String())
				return
			}

			select {
			case <-ctx.Done():
				rlog.Warn("judge: gave up waiting for generations", "experiment", experimentID.String())
				return
			case <-time.After(judgeWait):
			}
		}
	}()
}

// runJudge is a port of judge.py from Compass2. It sends the experiment, its metrics,
// and every generation to the judge release, then saves the scores and comments it
// returns. They are recorded under the separate "Compass" user and review, never under
// a person.
func (s *Server) runJudge(ctx context.Context, id any) (herr *errors.HTTPError) {
	var (
		err         error
		experiment  *models.Experiment
		task        *models.Task
		agent       *models.Agent
		metrics     []*models.Metric
		generations []*models.Generation
	)

	if !s.judgeEnabled() {
		return api.Error(http.StatusServiceUnavailable, errors.New("judge is not configured"), "the judge release is not configured; set ENDEAVOR_REFINE_JUDGE_AGENT and ENDEAVOR_REFINE_JUDGE_TASK")
	}

	if experiment, err = s.store.RetrieveExperiment(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}
	if task, err = s.store.RetrieveTask(ctx, experiment.TaskID); err != nil {
		return s.ReplyStoreError(err, resource.Task)
	}
	if agent, err = s.store.RetrieveAgent(ctx, task.AgentID); err != nil {
		return s.ReplyStoreError(err, resource.Agent)
	}
	if metrics, err = s.store.ListMetricsForTask(ctx, task.ID, filter.New()); err != nil {
		return s.ReplyStoreError(err, resource.Metric)
	}
	if generations, err = s.store.ListGenerations(ctx, filter.Where("experiment_id", filter.Eq, experiment.ID)); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}
	if experiment.Status != enum.ExperimentStatusReview && experiment.Status != enum.ExperimentStatusCompleted {
		return api.Error(http.StatusConflict, errors.New("generations are not complete"), "the experiment can only be judged after all of its generations have completed")
	}
	if len(generations) == 0 {
		return api.Error(http.StatusUnprocessableEntity, errors.New("no generations"), "the experiment has no generations to judge")
	}

	// The judge scores the human metrics; computed system metrics are not scored.
	scorable := make([]*models.Metric, 0, len(metrics))
	for _, m := range metrics {
		if !m.System {
			scorable = append(scorable, m)
		}
	}

	payload, generationIDs, metricIDs := judgeInput(agent, task, experiment, scorable, generations)

	rlog.Info("judge: calling judge release", "experiment", experiment.ID.String(), "generations", len(generations))
	raw, err := s.refine.RunJudge(ctx, s.conf.Refine, payload)
	if err != nil {
		rlog.Error("judge: release failed", "error", err)
		return api.Error(http.StatusBadGateway, err, "judge failed")
	}
	if data, merr := json.MarshalIndent(raw, "", "  "); merr == nil {
		rlog.Info("judge response:\n" + string(data))
	}

	output, problems := compass.ParseJudgeOutput(raw, generationIDs, metricIDs)
	for _, problem := range problems {
		rlog.Warn("judge: output problem", "problem", problem)
	}
	if len(output.Generations) == 0 && len(output.Comments) == 0 {
		return api.Error(http.StatusUnprocessableEntity, errors.New("empty judge output"), "the judge returned nothing that could be saved")
	}

	saved, herr := s.saveJudgement(ctx, experiment, scorable, output)
	if herr != nil {
		return herr
	}

	rlog.Info("judge: saved Compass review", "experiment", experiment.ID.String(), "saved", saved, "problems", len(problems))
	return nil
}

// judgeInput builds the release input, keyed by generation ID and metric ID so the
// output can be saved without a lookup table.
func judgeInput(agent *models.Agent, task *models.Task, e *models.Experiment, metrics []*models.Metric, generations []*models.Generation) (payload map[string]any, generationIDs, metricIDs []string) {
	var (
		objective string
		endUsers  string
		sponsor   api.Sponsor
		criteria  = []string{}
	)
	if agent.BAO != nil {
		bao := api.NewBAO(agent.BAO)
		objective = bao.Objectives
		endUsers = strings.Join(bao.EndUsers, "\n")

		var kpis []api.KPI
		if len(bao.KPIs) > 0 && json.Unmarshal(bao.KPIs, &kpis) == nil {
			for _, kpi := range kpis {
				if kpi.Criteria != "" {
					criteria = append(criteria, kpi.Criteria)
				}
			}
		}
		if len(bao.Sponsor) > 0 {
			_ = json.Unmarshal(bao.Sponsor, &sponsor)
		}
	}

	metricInput := make(map[string]any, len(metrics))
	for _, m := range metrics {
		metricIDs = append(metricIDs, m.ID.String())
		metricInput[m.ID.String()] = map[string]any{
			"slug":            m.Slug,
			"name":            m.Name,
			"type":            m.Scoring.String(),
			"description":     m.Description.String,
			"accepted_values": acceptedValues(m),
		}
	}

	sort.SliceStable(generations, func(i, j int) bool {
		return generations[i].Created.Time().Before(generations[j].Created.Time())
	})
	generationInput := make(map[string]any, len(generations))
	for _, g := range generations {
		gen := api.NewGeneration(g)
		generationIDs = append(generationIDs, g.ID.String())
		generationInput[g.ID.String()] = map[string]any{
			"title":                  gen.Title,
			"context":                nestedJSONText(gen.Context),
			"rendered_system_prompt": renderedMessage(gen.Prompt, prompts.RoleSystem),
			"rendered_user_prompt":   renderedMessage(gen.Prompt, prompts.RoleUser),
			"output":                 gen.OutputText,
		}
	}

	experiment := api.NewExperiment(e)
	payload = map[string]any{
		"agent_name":        agent.Name,
		"agent_description": agent.Description.String,
		"bao": map[string]any{
			"objective":        objective,
			"sponsor_name":     sponsor.Name,
			"sponsor_email":    sponsor.Email,
			"success_criteria": criteria,
			"end_users":        endUsers,
		},
		"task_name":              task.Name,
		"task_description":       task.Description.String,
		"experiment_name":        e.Name,
		"experiment_description": e.Description.String,
		"system_prompt":          promptTemplate(experiment, prompts.RoleSystem),
		"user_prompt":            promptTemplate(experiment, prompts.RoleUser),
		"metrics":                metricInput,
		"generations":            generationInput,
	}
	return payload, generationIDs, metricIDs
}

// acceptedValues describes the scores the server will accept for a metric.
func acceptedValues(m *models.Metric) string {
	if len(m.Options) > 0 {
		parts := make([]string, 0, len(m.Options))
		for _, o := range m.Options {
			parts = append(parts, fmt.Sprintf("%s = %v", o.Label, o.Value))
		}
		return strings.Join(parts, ", ")
	}
	if v, ok := scoreValuesByType[m.Scoring.String()]; ok {
		return v
	}
	return "unknown type: use 0 and explain in the comment"
}

// judgeSaved counts what was saved for the judge's review.
type judgeSaved struct {
	Scores              int `json:"scores"`
	GenerationComments  int `json:"generation_comments"`
	ExperimentComments  int `json:"experiment_comments"`
	SkippedScores       int `json:"skipped_scores"`
	ReviewerID          any `json:"reviewer_id"`
	ReviewerDisplayName any `json:"reviewer_name"`
}

// saveJudgement writes the scores and comments as the Compass user, in one
// transaction, with a Compass review on the experiment.
func (s *Server) saveJudgement(ctx context.Context, e *models.Experiment, metrics []*models.Metric, output compass.JudgeOutput) (saved *judgeSaved, herr *errors.HTTPError) {
	metricByID := make(map[string]*models.Metric, len(metrics))
	for _, m := range metrics {
		metricByID[m.ID.String()] = m
	}

	saved = &judgeSaved{}
	if err := s.store.WithTx(ctx, nil, func(tx *store.Txn) (terr error) {
		var judge *models.User
		avatar := strings.TrimRight(s.conf.Static.URL, "/") + judgeAvatarPath
		if judge, terr = ensureJudgeUser(tx, avatar); terr != nil {
			return terr
		}
		saved.ReviewerID, saved.ReviewerDisplayName = judge.ID.String(), judge.Name

		var review *models.Review
		if review, terr = judgeReview(tx, e.ID, judge.ID); terr != nil {
			return terr
		}
		reviewID := ulid.NullULID{ULID: review.ID, Valid: true}

		for genID, result := range output.Generations {
			var generationID ulid.ULID
			if generationID, terr = ulid.Parse(genID); terr != nil {
				return terr
			}

			for metricID, value := range result.Metrics {
				metric, ok := metricByID[metricID]
				score, usable := toScore(value)
				if !ok || !usable || api.ScoreValidator(score).Validate(metric) != nil {
					rlog.Warn("judge: skipped score", "generation", genID, "metric", metricID, "value", value)
					saved.SkippedScores++
					continue
				}

				if terr = tx.UpsertScore(&models.Score{
					ReviewerID:   judge.ID,
					GenerationID: generationID,
					MetricID:     metric.ID,
					ReviewID:     reviewID,
					Score:        score,
				}); terr != nil {
					return terr
				}
				saved.Scores++
			}

			for _, content := range result.Comments {
				if terr = createJudgeComment(tx, generationID, enum.ContentTypeGeneration, judge.ID, content); terr != nil {
					return terr
				}
				saved.GenerationComments++
			}
		}

		for _, content := range output.Comments {
			if terr = createJudgeComment(tx, e.ID, enum.ContentTypeExperiment, judge.ID, content); terr != nil {
				return terr
			}
			saved.ExperimentComments++
		}

		_, terr = tx.UpdateReviewProgress(review)
		return terr
	}); err != nil {
		rlog.Error("judge: could not save judgement", "error", err)
		return nil, s.ReplyStoreError(err, resource.Generation)
	}
	return saved, nil
}

// ensureCompassUser makes sure the Compass user exists so it can be invited to review
// experiments like any other user.
func (s *Server) ensureCompassUser(ctx context.Context) error {
	avatar := strings.TrimRight(s.conf.Static.URL, "/") + judgeAvatarPath
	return s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		_, err := ensureJudgeUser(tx, avatar)
		return err
	})
}

// judgeAvatarPath is the Compass logo, relative to the static URL (pkg/web/static/img).
const judgeAvatarPath = "/img/compass.jpg"

// ensureJudgeUser returns the Compass user, creating it the first time the judge runs.
// The avatar is the URL of the Compass logo.
func ensureJudgeUser(tx *store.Txn, avatar string) (*models.User, error) {
	cursor, err := tx.ListUsers(filter.Where("email", filter.Eq, compass.JudgeUserEmail))
	if err != nil {
		return nil, err
	}
	users, err := cursor.List()
	cursor.CloseRows()
	if err != nil {
		return nil, err
	}
	if len(users) > 0 {
		// Keep the logo current if the static URL or image changed.
		if users[0].Avatar.String != avatar {
			users[0].Avatar = sql.NullString{String: avatar, Valid: true}
			if err = tx.UpdateUser(users[0]); err != nil {
				return nil, err
			}
		}
		return users[0], nil
	}

	now := fields.TimeNow()
	user := &models.User{
		BaseModel: tidal.BaseModel{ID: ulid.Make(), Created: now, Modified: now},
		Name:      compass.JudgeUserName,
		Email:     compass.JudgeUserEmail,
		Avatar:    sql.NullString{String: avatar, Valid: true},
		Cached:    now,
	}
	if _, err = tx.CreateUserAsIs(user); err != nil {
		return nil, err
	}
	return user, nil
}

// judgeReview returns the Compass user's review of the experiment, creating it if needed.
func judgeReview(tx *store.Txn, experimentID, userID ulid.ULID) (*models.Review, error) {
	cursor, err := tx.ListReviews(filter.Where("experiment_id", filter.Eq, experimentID).And("user_id", filter.Eq, userID))
	if err != nil {
		return nil, err
	}
	reviews, err := cursor.List()
	cursor.CloseRows()
	if err != nil {
		return nil, err
	}
	if len(reviews) > 0 {
		if reviews[0].Status == enum.ReviewStatusArchived {
			return nil, errors.New("the Compass review is archived")
		}
		return reviews[0], nil
	}

	review := &models.Review{ExperimentID: experimentID, UserID: userID, Status: enum.ReviewStatusInvited}
	if _, err = tx.CreateReview(review); err != nil {
		return nil, err
	}
	return review, nil
}

func createJudgeComment(tx *store.Txn, objectID ulid.ULID, objectType enum.ContentType, userID ulid.ULID, content string) error {
	_, err := tx.CreateComment(&models.Comment{ObjectID: objectID, ObjectType: objectType, UserID: userID, Content: content})
	return err
}

// toScore converts a judge score to the float the feedback rules expect.
func toScore(v any) (float64, bool) {
	switch n := v.(type) {
	case bool:
		if n {
			return 1, true
		}
		return 0, true
	case float64:
		return n, true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	}
	return 0, false
}
