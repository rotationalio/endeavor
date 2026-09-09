package server_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"go.rtnl.ai/endeavor/pkg/store/models"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/ulid"
)

// Ensures the evaluations summary Compare button is gated by the number of
// experiments on a task, not by the number of generations with feedback.
func (s *ServerTestSuite) TestListEvaluationsSummaryCanCompare() {
	ctx := s.Context()

	tests := []struct {
		name            string
		experimentCount int
		wantCompare     bool
	}{
		{name: "NoExperiments", experimentCount: 0, wantCompare: false},
		{name: "OneExperiment", experimentCount: 1, wantCompare: false},
		{name: "TwoOrMoreExperiments", experimentCount: 2, wantCompare: true},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			task := storesuite.NewTask()
			task.Name = fmt.Sprintf("Eval Compare Task %s", tc.name)
			s.Require().NoError(s.DBStore.CreateTask(ctx, task))

			var experiment1 *models.Experiment
			for i := 0; i < tc.experimentCount; i++ {
				experiment := storesuite.NewExperiment()
				experiment.TaskID = task.ID
				experiment.Name = fmt.Sprintf("Eval Compare Experiment %s %d", tc.name, i)
				s.Require().NoError(s.DBStore.CreateExperiment(ctx, experiment))
				if i == 0 {
					experiment1 = experiment
				}
			}

			experimentID := ulid.Make()
			if experiment1 != nil {
				experimentID = experiment1.ID
				// Feedback is only needed so HasFeedback is true and the button
				// bar (including Compare) can render; cell-level "Awaiting
				// Feedback" does not hide Compare.
				s.seedEvaluationFeedback(task.ID, experiment1.ID)
			}

			req := httptest.NewRequest(
				http.MethodGet,
				"/v2/evaluations/summary?experiment_id="+experimentID.String(),
				nil,
			)
			req.Header.Set("Authorization", "Bearer "+s.Token)
			req.Header.Set("HX-Request", "true")
			req.Header.Set("Accept", "text/html")
			rec := httptest.NewRecorder()
			s.Srv.HTTPHandler().ServeHTTP(rec, req)

			body := rec.Body.String()

			// Check if compare is omitted if a summary is not produced because there are no experiments.
			if tc.experimentCount == 0 {
				s.Equal(http.StatusNotFound, rec.Code)
				s.NotContains(body, `hx-get="/v2/evaluations/compare"`)
				return
			}

			s.Equal(http.StatusOK, rec.Code)
			s.Contains(body, "View All Reviews")
			if tc.wantCompare {
				s.Contains(body, `hx-get="/v2/evaluations/compare"`)
				s.Contains(body, "Compare")
			} else {
				s.NotContains(body, `hx-get="/v2/evaluations/compare"`)
			}
		})
	}
}

// seedEvaluationFeedback creates two scored generations so a single-experiment
// task has multiple generations with feedback without enabling Compare.
func (s *ServerTestSuite) seedEvaluationFeedback(taskID, experimentID ulid.ULID) {
	ctx := s.Context()

	metric := storesuite.NewMetric(taskID)
	s.Require().NoError(s.DBStore.CreateMetric(ctx, metric))

	for i := 0; i < 2; i++ {
		generation := storesuite.NewGeneration()
		generation.ReleaseID = ulid.NullULID{}
		generation.ExperimentID = ulid.NullULID{Valid: true, ULID: experimentID}
		generation.Title.String = fmt.Sprintf("Eval Compare Generation %d", i)
		s.Require().NoError(s.DBStore.CreateGeneration(ctx, generation))

		score := storesuite.NewScore()
		score.GenerationID = generation.ID
		score.MetricID = metric.ID
		score.Score = 1.0
		s.Require().NoError(s.DBStore.CreateScore(ctx, score))
	}
}
