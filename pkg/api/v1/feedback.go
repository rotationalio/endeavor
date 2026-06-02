package api

import (
	"cmp"
	"encoding/json"
	"fmt"
	"html/template"
	"slices"
	"strconv"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

type Feedback struct {
	ID           ulid.ULID                  `json:"id,omitempty"`
	GenerationID ulid.ULID                  `json:"generation_id,omitempty"`
	UserID       ulid.ULID                  `json:"user_id,omitempty"`
	User         *User                      `json:"user,omitempty"`
	Scores       map[ulid.ULID]*json.Number `json:"scores"`
	Created      time.Time                  `json:"created,omitempty"`
	Modified     time.Time                  `json:"modified,omitempty"`
}

type Review struct {
	ID           ulid.ULID         `json:"id,omitempty"`
	ExperimentID ulid.ULID         `json:"experiment_id,omitempty"`
	UserID       ulid.ULID         `json:"user_id"`
	User         *User             `json:"user,omitempty"`
	Status       enum.ReviewStatus `json:"status"`
	NextCase     ulid.ULID         `json:"next_case"`
	Progress     string            `json:"progress,omitempty"`
	Percent      *json.Number      `json:"percent,omitempty"`
	Completed    int64             `json:"completed,omitempty"`
	Total        int64             `json:"total,omitempty"`
	Created      time.Time         `json:"created,omitempty"`
	Modified     time.Time         `json:"modified,omitempty"`
}

type FeedbackListQuery struct {
	paging.PageQuery
	ExperimentID ulid.ULID `form:"experiment_id,parser=encoding.TextUnmarshaler"`
	GenerationID ulid.ULID `form:"generation_id,parser=encoding.TextUnmarshaler"`
	UserID       ulid.ULID `form:"user_id,parser=encoding.TextUnmarshaler"`
}

type FeedbackList struct {
	Page     *paging.Page `json:"page,omitempty"`
	Feedback []*Feedback  `json:"feedback"`
}

type EvaluationList struct {
	Page        *paging.Page       `json:"page,omitempty"`
	Metrics     []*Metric          `json:"metrics"`
	Generations []*EvaluationGroup `json:"generations"`
}

type EvaluationGroup struct {
	Generation *EvaluationGeneration `json:"generation"`
	Feedback   []*EvaluationItem     `json:"feedback"`
}

type EvaluationGeneration struct {
	ID   ulid.ULID `json:"id"`
	Name string    `json:"name"`
}

type EvaluationItem struct {
	ID       ulid.ULID          `json:"id"`
	UserID   ulid.ULID          `json:"user_id"`
	User     *User              `json:"user,omitempty"`
	Scores   []*EvaluationScore `json:"scores"`
	Comments []*Comment         `json:"comments,omitempty"`
	Created  time.Time          `json:"created,omitempty"`
	Modified time.Time          `json:"modified,omitempty"`
}

type EvaluationSummaryList struct {
	HasFeedback bool                      `json:"has_feedback"`
	Metrics     []*Metric                 `json:"metrics"`
	Generations []*EvaluationSummaryGroup `json:"generations,omitempty"`
}

type EvaluationSummaryGroup struct {
	Generation *EvaluationGeneration     `json:"generation"`
	Scores     []*EvaluationSummaryScore `json:"scores"`
}

type EvaluationSummaryScore struct {
	MetricID ulid.ULID `json:"metric_id"`
	Score    string    `json:"score,omitempty"`
	Badge    string    `json:"badge,omitempty"`
}

type EvaluationSummaryQuery struct {
	ExperimentID ulid.ULID `form:"experiment_id,parser=encoding.TextUnmarshaler"`
}

type EvaluationScore struct {
	MetricID ulid.ULID    `json:"metric_id"`
	Value    *json.Number `json:"value,omitempty"`
	Badge    string       `json:"badge,omitempty"`
}

type EvaluationCompareQuery struct {
	ExperimentID        ulid.ULID `form:"experiment_id,parser=encoding.TextUnmarshaler"`
	CompareExperimentID ulid.ULID `form:"compare_experiment_id,parser=encoding.TextUnmarshaler"`
}

type EvaluationComparison struct {
	TaskID          ulid.ULID
	Experiment      *Experiment
	ComparedTo      *Experiment
	TaskExperiments []*Experiment
	HasFeedback     bool
	Metrics         []*Metric
	Generations     []*EvaluationGenerationComparison
}

type EvaluationGenerationComparison struct {
	Generation *EvaluationGeneration
	Metrics    []*EvaluationMetricComparison
}

type EvaluationMetricComparison struct {
	Metric     *Metric
	Experiment *EvaluationSummaryScore
	ComparedTo *EvaluationSummaryScore
}

type ReviewListQuery struct {
	paging.PageQuery
	ExperimentID ulid.ULID
	UserID       ulid.ULID
}

type ReviewList struct {
	Page    *paging.Page `json:"page,omitempty"`
	Reviews []*Review    `json:"reviews"`
}

type InviteReviewers struct {
	ExperimentID ulid.ULID   `json:"experiment_id"`
	Reviewers    []ulid.ULID `json:"reviewers"`
}

//===========================================================================
// Feedback Methods
//===========================================================================

func NewFeedback(f *models.Feedback) (*Feedback, error) {
	feedback := &Feedback{
		ID:           f.ID,
		GenerationID: f.GenerationID,
		UserID:       f.UserID,
		Scores:       make(map[ulid.ULID]*json.Number, len(f.Scores)),
		Created:      f.Created,
		Modified:     f.Modified,
	}

	if user, err := f.User(); user != nil && err == nil {
		feedback.User = NewUser(user)
	}

	for k, v := range f.Scores {
		num := json.Number(strconv.FormatFloat(v, 'f', -1, 64))
		feedback.Scores[k] = &num
	}

	return feedback, nil
}

func NewFeedbackList(page *models.FeedbackPage) (out *FeedbackList, err error) {
	out = &FeedbackList{
		Feedback: make([]*Feedback, 0, len(page.Feedback)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Feedback)); err != nil {
		return nil, err
	}

	for _, f := range page.Feedback {
		var feedback *Feedback
		if feedback, err = NewFeedback(f); err != nil {
			return nil, err
		}
		out.Feedback = append(out.Feedback, feedback)
	}

	return out, nil
}

func NewEvaluationList(page *models.FeedbackPage, metrics []*models.Metric) (out *EvaluationList, err error) {
	out = &EvaluationList{
		Metrics:     make([]*Metric, 0, len(metrics)),
		Generations: make([]*EvaluationGroup, 0),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Feedback)); err != nil {
		return nil, err
	}

	for _, metric := range metrics {
		if metric == nil || metric.Type.IsComputed() {
			continue
		}
		out.Metrics = append(out.Metrics, NewMetric(metric))
	}

	// Group feedback by generation so each generation is rendered once in the evaluations table.
	groups := make(map[ulid.ULID]*EvaluationGroup)
	for _, f := range page.Feedback {
		group, ok := groups[f.GenerationID]
		if !ok {
			group = &EvaluationGroup{
				Generation: &EvaluationGeneration{
					ID:   f.GenerationID,
					Name: f.GenerationName(),
				},
				Feedback: make([]*EvaluationItem, 0),
			}
			groups[f.GenerationID] = group
			out.Generations = append(out.Generations, group)
		}

		item := &EvaluationItem{
			ID:       f.ID,
			UserID:   f.UserID,
			Scores:   make([]*EvaluationScore, 0, len(out.Metrics)),
			Created:  f.Created,
			Modified: f.Modified,
		}

		if user, uerr := f.User(); user != nil && uerr == nil {
			item.User = NewUser(user)
		}

		if comments, cerr := f.Comments(); cerr == nil {
			item.Comments = make([]*Comment, 0, len(comments))
			for _, comment := range comments {
				var outComment *Comment
				if outComment, err = NewComment(comment); err != nil {
					return nil, err
				}
				item.Comments = append(item.Comments, outComment)
			}
		}

		// Keep scores in the same order as the metric columns for template rendering.
		for _, metric := range out.Metrics {
			score := &EvaluationScore{MetricID: metric.ID}
			if value, ok := f.Scores[metric.ID]; ok {
				num := json.Number(metric.Type.FormatScore(value))
				score.Value = &num
				score.Badge = metric.Type.ScoreBadge(value)
			}
			item.Scores = append(item.Scores, score)
		}

		group.Feedback = append(group.Feedback, item)
	}

	return out, nil
}

func newEvaluationSummaryScore(summary *models.EvaluationsSummary, metric *models.Metric) *EvaluationSummaryScore {
	score := &EvaluationSummaryScore{MetricID: metric.ID}
	if summary == nil {
		return score
	}

	in := enum.ScoreFormatInput{
		Total:      summary.Total,
		RawAverage: summary.RawAverage,
		Counts:     summary.ScoreCounts,
	}
	score.Score = metric.Type.FormatScores(enum.ScoreFormatSummary, in)
	score.Badge = metric.Type.Badge(enum.ScoreFormatSummary, in)
	return score
}

func NewEvaluationSummaryList(summaries []*models.EvaluationsSummary, metrics []*models.Metric, generations []*models.Generation) (out *EvaluationSummaryList, err error) {
	out = &EvaluationSummaryList{
		Metrics:     make([]*Metric, 0, len(metrics)),
		Generations: make([]*EvaluationSummaryGroup, 0, len(generations)),
	}

	modelMetrics := make([]*models.Metric, 0, len(metrics))
	for _, metric := range metrics {
		if metric == nil || metric.Type.IsComputed() {
			continue
		}
		modelMetrics = append(modelMetrics, metric)
		out.Metrics = append(out.Metrics, NewMetric(metric))
	}

	type summaryKey struct {
		generationID ulid.ULID
		metricID     ulid.ULID
	}

	byKey := make(map[summaryKey]*models.EvaluationsSummary, len(summaries))
	for _, summary := range summaries {
		if summary == nil {
			continue
		}
		byKey[summaryKey{generationID: summary.GenerationID, metricID: summary.MetricID}] = summary
	}

	out.HasFeedback = len(byKey) > 0
	if !out.HasFeedback {
		return out, nil
	}

	sortedGenerations := slices.Clone(generations)
	slices.SortFunc(sortedGenerations, func(a, b *models.Generation) int {
		if a == nil || b == nil {
			return 0
		}
		if c := a.Created.Compare(b.Created); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})

	for _, generation := range sortedGenerations {
		if generation == nil {
			continue
		}

		group := &EvaluationSummaryGroup{
			Generation: &EvaluationGeneration{
				ID:   generation.ID,
				Name: generation.Name,
			},
			Scores: make([]*EvaluationSummaryScore, 0, len(out.Metrics)),
		}

		for _, metric := range modelMetrics {
			summary := byKey[summaryKey{generationID: generation.ID, metricID: metric.ID}]
			group.Scores = append(group.Scores, newEvaluationSummaryScore(summary, metric))
		}
		out.Generations = append(out.Generations, group)
	}

	return out, nil
}

func NewEvaluationComparison(taskID ulid.ULID, experiment, comparedTo *Experiment, taskExperiments []*Experiment, summary, comparedSummary *EvaluationSummaryList) *EvaluationComparison {
	out := &EvaluationComparison{
		TaskID:          taskID,
		Experiment:      experiment,
		ComparedTo:      comparedTo,
		TaskExperiments: taskExperiments,
	}
	if summary == nil {
		return out
	}

	out.HasFeedback = summary.HasFeedback || (comparedSummary != nil && comparedSummary.HasFeedback)
	out.Metrics = summary.Metrics

	type scoreKey struct {
		generationName string
		metricID       ulid.ULID
	}

	scores := func(list *EvaluationSummaryList) map[scoreKey]*EvaluationSummaryScore {
		out := make(map[scoreKey]*EvaluationSummaryScore)
		if list == nil {
			return out
		}

		for _, generation := range list.Generations {
			if generation == nil || generation.Generation == nil {
				continue
			}

			for _, score := range generation.Scores {
				if score == nil {
					continue
				}
				out[scoreKey{generationName: generation.Generation.Name, metricID: score.MetricID}] = score
			}
		}

		return out
	}

	experimentScores := scores(summary)
	comparedScores := scores(comparedSummary)

	seen := make(map[string]struct{})
	addGeneration := func(generation *EvaluationSummaryGroup) {
		if generation == nil || generation.Generation == nil {
			return
		}
		if _, ok := seen[generation.Generation.Name]; ok {
			return
		}
		seen[generation.Generation.Name] = struct{}{}

		comparison := &EvaluationGenerationComparison{
			Generation: generation.Generation,
			Metrics:    make([]*EvaluationMetricComparison, 0, len(out.Metrics)),
		}

		for _, metric := range out.Metrics {
			if metric == nil {
				continue
			}

			key := scoreKey{generationName: generation.Generation.Name, metricID: metric.ID}
			comparison.Metrics = append(comparison.Metrics, &EvaluationMetricComparison{
				Metric:     metric,
				Experiment: experimentScores[key],
				ComparedTo: comparedScores[key],
			})
		}

		out.Generations = append(out.Generations, comparison)
	}

	for _, generation := range summary.Generations {
		addGeneration(generation)
	}
	if comparedSummary != nil {
		for _, generation := range comparedSummary.Generations {
			addGeneration(generation)
		}
	}

	return out
}

func (f *Feedback) Model() (model *models.Feedback, err error) {
	if f == nil {
		return nil, nil
	}

	model = &models.Feedback{
		BaseModel:    models.BaseModel{ID: f.ID},
		GenerationID: f.GenerationID,
		UserID:       f.UserID,
		Scores:       make(models.Scores, len(f.Scores)),
	}

	for k, v := range f.Scores {
		if v != nil {
			if model.Scores[k], err = v.Float64(); err != nil {
				return nil, err
			}
		}
	}

	return model, nil
}

func (r *Feedback) Validate() (err error) {
	if !r.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if r.GenerationID.IsZero() {
		err = ValidationError(err, MissingField("generation_id"))
	}

	if r.UserID.IsZero() {
		err = ValidationError(err, MissingField("user_id"))
	}

	if len(r.Scores) == 0 {
		err = ValidationError(err, MissingField("scores"))
	}

	if !r.Created.IsZero() {
		err = ValidationError(err, ReadOnlyField("created"))
	}

	if !r.Modified.IsZero() {
		err = ValidationError(err, ReadOnlyField("modified"))
	}

	return err
}

//===========================================================================
// Review Methods
//===========================================================================

func NewReview(r *models.Review) (*Review, error) {
	review := &Review{
		ID:           r.ID,
		ExperimentID: r.ExperimentID,
		UserID:       r.UserID,
		Status:       r.Status,
		NextCase:     r.NextCase,
		Progress:     r.ProgressString(),
		Completed:    r.Completed,
		Total:        r.Total,
		Created:      r.Created,
		Modified:     r.Modified,
	}

	// Convert the percent to a json.Number out of 100 instead of a floating point number
	percent := json.Number(strconv.FormatFloat(r.Progress()*100, 'f', -1, 64))
	review.Percent = &percent

	if user, err := r.User(); user != nil && err == nil {
		review.User = NewUser(user)
	}

	return review, nil
}

func NewReviewList(page *models.ReviewPage) (out *ReviewList, err error) {
	out = &ReviewList{
		Reviews: make([]*Review, 0, len(page.Reviews)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Reviews)); err != nil {
		return nil, err
	}

	for _, r := range page.Reviews {
		var review *Review
		if review, err = NewReview(r); err != nil {
			return nil, err
		}
		out.Reviews = append(out.Reviews, review)
	}

	return out, nil
}

func (r *ReviewListQuery) Cursor() (cursor *models.ReviewCursor, err error) {
	var page *models.ULIDCursor
	if page, err = r.PageQuery.Cursor(); err != nil {
		return nil, err
	}

	return &models.ReviewCursor{
		ULIDCursor:   *page,
		ExperimentID: r.ExperimentID,
		UserID:       r.UserID,
	}, nil
}

func (r *Review) Model() (model *models.Review, err error) {
	if r == nil {
		return nil, nil
	}

	return &models.Review{
		BaseModel:    models.BaseModel{ID: r.ID},
		ExperimentID: r.ExperimentID,
		UserID:       r.UserID,
		Status:       r.Status,
		NextCase:     r.NextCase,
	}, nil
}

func (r *Review) Validate() (err error) {
	if !r.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if r.ExperimentID.IsZero() {
		err = ValidationError(err, MissingField("experiment_id"))
	}

	if r.UserID.IsZero() {
		err = ValidationError(err, MissingField("user_id"))
	}

	// Status and NextCase can be set by the system or by the user so we don't validate
	// them beyond unmarshaling.

	if r.Progress != "" {
		err = ValidationError(err, ReadOnlyField("progress"))
	}

	if r.Percent != nil {
		err = ValidationError(err, ReadOnlyField("percent"))
	}

	if r.Completed != 0 {
		err = ValidationError(err, ReadOnlyField("completed"))
	}

	if r.Total != 0 {
		err = ValidationError(err, ReadOnlyField("total"))
	}

	if !r.Created.IsZero() {
		err = ValidationError(err, ReadOnlyField("created"))
	}

	if !r.Modified.IsZero() {
		err = ValidationError(err, ReadOnlyField("modified"))
	}

	return err
}

func (r *Review) ProgressStyleTag() template.HTMLAttr {
	if r.Percent != nil {
		if percent, err := r.Percent.Float64(); err == nil {
			return template.HTMLAttr(fmt.Sprintf(`style="width: %0.1f%%;"`, percent))
		}
	}
	return template.HTMLAttr("")
}
