package server_test

import (
	"net/http"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"golang.org/x/net/context"
)

func (s *serverTestSuite) TestListExperiments() {
	s.T().Skip("Skipping test due to models refactor")

	mock := s.getMockStore()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.Run("NoExperiments", func() {
		rep, err := s.client.ListExperiments(ctx)
		s.NoError(err, "could not list experiments")
		s.Empty(rep.Experiments, "expected no experiments in the response")
	})

	s.Run("MultipleExperiments", func() {
		defer s.resetStore()
		experiments := []*models.Experiment{
			{
				BaseModel: models.BaseModel{
					ID: ulid.Make(),
				},
				Name: "Test Experiment",
			},
			{
				BaseModel: models.BaseModel{
					ID: ulid.Make(),
				},
				Name: "Another Experiment",
			},
		}
		tasks := []*models.Task{
			{
				Name:        "Summarizer",
				Description: "Summarizes the text",
			},
		}
		tasks[0].SetMetrics([]*models.Metric{
			{
				Criterion: models.Criterion{
					Name:        "Is Accurate",
					Description: "Whether the summary is accurate",
					Type:        enum.MetricTypeBoolean,
				},
			},
		})
		for _, exp := range experiments {
			mock.SetExperimentFixture(exp)
		}

		// Make a request to list experiments
		rep, err := s.client.ListExperiments(ctx)
		s.NoError(err, "could not list experiments")

		// Check the response body
		s.Len(rep.Experiments, 2, "expected 2 experiments in the response")
		for i := range experiments {
			s.NotEmpty(rep.Experiments[i].ID, "expected experiment ID to be set")
			s.NotEmpty(rep.Experiments[i].Name, "expected experiment name to be set")
		}
	})
}

func (s *serverTestSuite) TestCreateExperiment() {
	s.T().Skip("Skipping test due to model refactor")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exp := &api.Experiment{
		Name: "Test Experiment",
	}

	s.Run("Success", func() {
		defer s.resetStore()

		// Test creating an experiment
		rep, err := s.client.CreateExperiment(ctx, exp)
		s.NoError(err, "could not create experiment")
		s.NotEmpty(rep.ID, "expected reply ID to be set")
		s.Equal(exp.Name, rep.Name, "expected reply name to match request")
	})

	s.Run("NoTestCases", func() {
		defer s.resetStore()

		// Should be able to create an experiment without test cases
		rep, err := s.client.CreateExperiment(ctx, exp)
		s.NoError(err, "could not create experiment without test cases")
		s.NotEmpty(rep.ID, "expected reply ID to be set")
		s.Equal(exp.Name, rep.Name, "expected reply name to match request")
	})

	s.Run("MissingTask", func() {
		defer s.resetStore()
		exp := &api.Experiment{
			Name: "Test Experiment",
		}

		_, err := s.client.CreateExperiment(ctx, exp)
		s.CheckStatusMessage(err, http.StatusUnprocessableEntity, "missing tasks: this field is required")
	})

	s.Run("InvalidTaskType", func() {
		defer s.resetStore()
		exp := &api.Experiment{
			Name: "Test Experiment",
		}

		_, err := s.client.CreateExperiment(ctx, exp)
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("NoExperimentRun", func() {
		// Should NOT create a run when in draft mode
	})
}

func (s *serverTestSuite) TestGetExperiment() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.Run("Success", func() {
		defer s.resetStore()
		exp := &models.Experiment{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name: "Test Experiment",
		}
		tasks := []*models.Task{
			{
				Name:        "Summarizer",
				Description: "Summarizes the text",
			},
		}
		tasks[0].SetMetrics([]*models.Metric{
			{
				Criterion: models.Criterion{
					Name:        "Is Accurate",
					Description: "Whether the summary is accurate",
					Type:        enum.MetricTypeBoolean,
				},
			},
		})

		mock.SetExperimentFixture(exp)

		rep, err := s.client.GetExperiment(ctx, exp.ID)
		s.NoError(err, "could not get experiment")
		s.Equal(exp.ID.String(), rep.ID.String(), "expected reply ID to be equal to the fixture ID")
	})

	s.Run("NotFound", func() {
		_, err := s.client.GetExperiment(ctx, ulid.Make())
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestUpdateExperiment() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := &api.Experiment{
		Name:             "Updated Experiment",
		LLMID:            ulid.Make(),
		PromptTemplateID: ulid.Make(),
		Status:           enum.ExperimentStatusDraft,
	}

	s.Run("Success", func() {
		defer s.resetStore()
		exp := &models.Experiment{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:   "Test Experiment",
			Status: enum.ExperimentStatusDraft,
		}
		tasks := []*models.Task{
			{
				Name:        "Summarizer",
				Description: "Summarizes the text",
			},
		}
		tasks[0].SetMetrics([]*models.Metric{
			{
				Criterion: models.Criterion{
					Name:        "Is Accurate",
					Description: "Whether the summary is accurate",
					Type:        enum.MetricTypeBoolean,
				},
			},
		})
		mock := s.getMockStore()
		mock.SetExperimentFixture(exp)
		update.ID = exp.ID

		rep, err := s.client.UpdateExperiment(ctx, update)
		s.NoError(err, "could not update experiment")
		s.Equal(exp.ID.String(), rep.ID.String(), "expected reply ID to be equal to the fixture ID")
	})

	s.Run("MissingName", func() {
		defer s.resetStore()
		_, err := s.client.UpdateExperiment(ctx, &api.Experiment{
			ID: ulid.Make(),
		})
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("NotFound", func() {
		update.ID = ulid.Make()
		_, err := s.client.UpdateExperiment(ctx, update)
		s.CheckStatusCode(err, http.StatusNotFound)
	})

	s.Run("CannotChangeModelID", func() {
		// Test cannot change model ID in non-draft status
	})

	s.Run("CannotChangePromptTemplateID", func() {
		// Test cannot change prompt template ID in non-draft status
	})

	s.Run("CannotChangeModelParams", func() {
		// Test cannot change model params in non-draft status
	})

	s.Run("ChangeStatusToReady", func() {
		// Test changing status to ready from draft mode
	})

	s.Run("ChangeStatusToDraft", func() {
		// Should NOT be able to change status to draft
	})

	s.Run("ChangeStatusToArchived", func() {
		// Should be able to change status to archived
	})
}

func (s *serverTestSuite) TestDeleteExperiment() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.Run("Success", func() {
		defer s.resetStore()
		exp := &models.Experiment{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name: "Test Experiment",
		}
		mock := s.getMockStore()
		mock.SetExperimentFixture(exp)

		err := s.client.DeleteExperiment(ctx, exp.ID)
		s.NoError(err, "could not delete experiment")
	})

	s.Run("NotFound", func() {
		defer s.resetStore()
		err := s.client.DeleteExperiment(ctx, ulid.Make())
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}
