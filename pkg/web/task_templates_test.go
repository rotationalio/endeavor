package web_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

func (s *serverTestSuite) TestListTaskTemplates() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Task template fixtures for the database
	templates := []*models.TaskTemplate{
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Name:        "Summarization",
			Description: "A task template for summarizing text.",
			Type:        enum.TaskSummarization,
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatFString,
				},
				{
					Role:    enum.RoleTypeUser,
					Content: "Please summarize the following text: {{.text}}",
					Type:    enum.TemplateFormatGo,
				},
			},
			Metrics: models.Criteria{
				{
					Name:        "coherence",
					Description: "Measures how coherent the summary is.",
					Type:        enum.MetricTypeNumeric,
				},
			},
			ModelParameters: map[string]any{
				"temperature": 0.5,
				"max_tokens":  150,
			},
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBXV5WGMPM1HSP1RRVB0H"),
			},
			Name:        "Translation",
			Description: "A task template for translating text.",
			Type:        enum.TaskTranslation,
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a multilingual assistant.",
					Type:    enum.TemplateFormatFString,
				},
				{
					Role:    enum.RoleTypeUser,
					Content: "Translate the following text to {{.language}}: {{.text}}",
					Type:    enum.TemplateFormatGo,
				},
			},
			Metrics: models.Criteria{
				{
					Name:        "accuracy",
					Description: "Is the translation accurate?",
					Type:        enum.MetricTypeBoolean,
				},
			},
		},
	}

	mock := s.getMockStore()
	for _, template := range templates {
		mock.SetTaskTemplateFixture(template)
	}

	s.T().Run("BadToken", func(t *testing.T) {
		query := &api.TaskTemplateListQuery{
			PageQuery: api.PageQuery{
				NextPageToken: "this is not a page token",
			},
		}
		_, err := s.client.ListTaskTemplates(ctx, query)
		require.Error(t, err, "should return error for bad page token")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("DefaultCursor", func(t *testing.T) {
		rep, err := s.client.ListTaskTemplates(ctx, nil)
		require.NoError(t, err, "could not list task templates")
		require.Len(t, rep.TaskTemplates, 2, "should return two task templates")
		for i, template := range rep.TaskTemplates {
			require.Equal(t, templates[i].ID, template.ID, "task template ID should match fixture")
			require.Equal(t, templates[i].Name, template.Name, "task template name should match fixture")
			require.Equal(t, templates[i].Description, template.Description, "task template description should match fixture")
			require.Equal(t, templates[i].Type, template.Type, "task template type should match fixture")

			for j, msg := range template.Messages {
				require.Equal(t, templates[i].Messages[j].Role.String(), msg.Role, "task template message role should match fixture")
				require.Equal(t, templates[i].Messages[j].Content, msg.Content, "task template message content should match fixture")
				require.Equal(t, templates[i].Messages[j].Type.String(), msg.Type, "task template message type should match fixture")
			}

			for j, metric := range template.Metrics {
				require.Equal(t, templates[i].Metrics[j].Name, metric.Name, "task template metric name should match fixture")
				require.Equal(t, templates[i].Metrics[j].Description, metric.Description, "task template metric description should match fixture")
				require.Equal(t, templates[i].Metrics[j].Type.String(), metric.Type, "task template metric type should match fixture")
			}

			for key, value := range template.ModelParameters {
				require.EqualValues(t, templates[i].ModelParameters[key], value, "task template model parameter should match fixture")
			}
		}
		require.Empty(t, rep.Page.NextPageToken, "expected no next page token")
		require.Empty(t, rep.Page.PrevPageToken, "expected no previous page token")
	})

	s.T().Run("SinglePageResponse", func(t *testing.T) {
		query := &api.TaskTemplateListQuery{
			PageQuery: api.PageQuery{
				PageSize: 2,
			},
		}
		rep, err := s.client.ListTaskTemplates(ctx, query)
		require.NoError(t, err, "could not list task templates")
		require.Len(t, rep.TaskTemplates, 2, "should return two task templates")
		require.Empty(t, rep.Page.NextPageToken, "expected no next page token")
		require.Empty(t, rep.Page.PrevPageToken, "expected no previous page token")
	})

	s.T().Run("MultiplePageResponse", func(t *testing.T) {
		query := &api.TaskTemplateListQuery{
			PageQuery: api.PageQuery{
				PageSize: 1,
			},
		}
		rep, err := s.client.ListTaskTemplates(ctx, query)
		require.NoError(t, err, "could not list task templates")
		require.Len(t, rep.TaskTemplates, 1, "should return one task template")
		require.NotEmpty(t, rep.Page.NextPageToken, "expected next page token")

		// Fetch the next page
		query.NextPageToken = rep.Page.NextPageToken
		rep2, err := s.client.ListTaskTemplates(ctx, query)
		require.NoError(t, err, "could not list task templates on second page")
		require.Len(t, rep2.TaskTemplates, 1, "should return one task template on second page")
		require.Equal(t, templates[1].ID, rep2.TaskTemplates[0].ID, "task template ID on second page should match fixture")
		require.NotEmpty(t, rep2.Page.PrevPageToken, "expected previous page token on second page")
		require.Empty(t, rep2.Page.NextPageToken, "expected no next page token on second page")

		// Fetch the previous page
		query.NextPageToken = rep2.Page.PrevPageToken
		rep3, err := s.client.ListTaskTemplates(ctx, query)
		require.NoError(t, err, "could not list task templates on previous page")
		require.Len(t, rep3.TaskTemplates, 1, "should return one task template on previous page")
		require.Equal(t, templates[0].ID, rep3.TaskTemplates[0].ID, "task template ID on previous page should match fixture")
		require.NotEmpty(t, rep3.Page.NextPageToken, "expected next page token on previous page")
		require.Empty(t, rep3.Page.PrevPageToken, "expected no previous page token on previous page")
	})
}

func (s *serverTestSuite) TestGetTaskTemplate() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.T().Run("Success", func(t *testing.T) {
		defer s.resetStore()

		template := &models.TaskTemplate{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:        "Test Template",
			Description: "A template for testing",
			Type:        enum.TaskSummarization,
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatFString,
				},
				{
					Role:    enum.RoleTypeUser,
					Content: "Please summarize the following text: {{.text}}",
					Type:    enum.TemplateFormatGo,
				},
			},
			Metrics: models.Criteria{
				{
					Name:        "coherence",
					Description: "Measures how coherent the summary is.",
					Type:        enum.MetricTypeNumeric,
				},
			},
			ModelParameters: map[string]any{
				"temperature": 0.5,
				"max_tokens":  150,
			},
		}
		mock.SetTaskTemplateFixture(template)

		rep, err := s.client.GetTaskTemplate(ctx, template.ID)
		require.NoError(t, err, "should successfully get task template")
		require.Equal(t, template.ID, rep.ID, "task template ID should match")
		require.Equal(t, template.Name, rep.Name, "task template name should match")
		require.Equal(t, template.Description, rep.Description, "task template description should match")
		require.Equal(t, template.Type, rep.Type, "task template type should match")

		for i, msg := range rep.Messages {
			require.Equal(t, template.Messages[i].Role.String(), msg.Role, "task template message role should match")
			require.Equal(t, template.Messages[i].Content, msg.Content, "task template message content should match")
			require.Equal(t, template.Messages[i].Type.String(), msg.Type, "task template message type should match")
		}

		for i, metric := range rep.Metrics {
			require.Equal(t, template.Metrics[i].Name, metric.Name, "task template metric name should match")
			require.Equal(t, template.Metrics[i].Description, metric.Description, "task template metric description should match")
			require.Equal(t, template.Metrics[i].Type.String(), metric.Type, "task template metric type should match")
		}

		for key, value := range template.ModelParameters {
			require.EqualValues(t, value, rep.ModelParameters[key], "task template model parameter should match")
		}
	})

	s.T().Run("NotFound", func(t *testing.T) {
		_, err := s.client.GetTaskTemplate(ctx, ulid.Make())
		require.Error(t, err, "should return error for non-existent task template")
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}
