package web_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
	"golang.org/x/net/context"
)

func (s *serverTestSuite) TestListExperiments() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.T().Run("NoExperiments", func(t *testing.T) {
		rep, err := s.client.ListExperiments(ctx)
		require.NoError(t, err, "could not list experiments")
		require.Empty(t, rep.Experiments, "expected no experiments in the response")
	})

	s.T().Run("MultipleExperiments", func(t *testing.T) {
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
		prompt := &models.PromptTemplate{
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeUser,
					Content: "Summarize the following text: {{.Text}}",
					Type:    enum.TemplateFormatJinja,
				},
			},
		}
		tasks[0].SetPromptTemplates([]*models.PromptTemplate{prompt})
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
		require.NoError(t, err, "could not list experiments")

		// Check the response body
		require.Len(t, rep.Experiments, 2, "expected 2 experiments in the response")
		for i := range experiments {
			require.NotEmpty(t, rep.Experiments[i].ID, "expected experiment ID to be set")
			require.NotEmpty(t, rep.Experiments[i].Name, "expected experiment name to be set")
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

	s.T().Run("Success", func(t *testing.T) {
		defer s.resetStore()

		// Test creating an experiment
		rep, err := s.client.CreateExperiment(ctx, exp)
		require.NoError(t, err, "could not create experiment")
		require.NotEmpty(t, rep.ID, "expected reply ID to be set")
		require.Equal(t, exp.Name, rep.Name, "expected reply name to match request")
	})

	s.T().Run("NoTestCases", func(t *testing.T) {
		defer s.resetStore()

		// Should be able to create an experiment without test cases
		rep, err := s.client.CreateExperiment(ctx, exp)
		require.NoError(t, err, "could not create experiment without test cases")
		require.NotEmpty(t, rep.ID, "expected reply ID to be set")
		require.Equal(t, exp.Name, rep.Name, "expected reply name to match request")
	})

	s.T().Run("MissingTask", func(t *testing.T) {
		defer s.resetStore()
		exp := &api.Experiment{
			Name: "Test Experiment",
		}

		_, err := s.client.CreateExperiment(ctx, exp)
		CheckStatusMessage(t, err, http.StatusUnprocessableEntity, "missing tasks: this field is required")
	})

	s.T().Run("InvalidTaskType", func(t *testing.T) {
		defer s.resetStore()
		exp := &api.Experiment{
			Name: "Test Experiment",
		}

		_, err := s.client.CreateExperiment(ctx, exp)
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})
}

func (s *serverTestSuite) TestGetExperiment() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.T().Run("Success", func(t *testing.T) {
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
		prompt := &models.PromptTemplate{
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeUser,
					Content: "Summarize the following text: {{.Text}}",
					Type:    enum.TemplateFormatJinja,
				},
			},
		}
		tasks[0].SetPromptTemplates([]*models.PromptTemplate{prompt})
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
		require.NoError(t, err, "could not get experiment")
		require.Equal(t, exp.ID.String(), rep.ID.String(), "expected reply ID to be equal to the fixture ID")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		_, err := s.client.GetExperiment(ctx, ulid.Make())
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestUpdateExperiment() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := &api.Experiment{
		Name: "Updated Experiment",
	}

	s.T().Run("Success", func(t *testing.T) {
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
		prompt := &models.PromptTemplate{
			Name: "Summarization Prompt",
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeUser,
					Content: "Summarize the following text: {{.Text}}",
					Type:    enum.TemplateFormatJinja,
				},
			},
		}
		tasks[0].SetPromptTemplates([]*models.PromptTemplate{prompt})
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
		require.NoError(t, err, "could not update experiment")
		require.Equal(t, exp.ID.String(), rep.ID.String(), "expected reply ID to be equal to the fixture ID")
	})

	s.T().Run("MissingName", func(t *testing.T) {
		defer s.resetStore()
		_, err := s.client.UpdateExperiment(ctx, &api.Experiment{
			ID: ulid.Make(),
		})
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("NotFound", func(t *testing.T) {
		update.ID = ulid.Make()
		_, err := s.client.UpdateExperiment(ctx, update)
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDeleteExperiment() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.T().Run("Success", func(t *testing.T) {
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
		require.NoError(t, err, "could not delete experiment")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		defer s.resetStore()
		err := s.client.DeleteExperiment(ctx, ulid.Make())
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}
