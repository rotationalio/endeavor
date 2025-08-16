package server_test

import (
	"context"
	"net/http"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *serverTestSuite) TestListPromptTemplates() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Prompt template fixtures for the database
	templates := []*models.PromptTemplate{
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Name: "French Translation",
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatFString,
				},
				{
					Role:    enum.RoleTypeUser,
					Content: "Translate the following text to French: {text}",
					Type:    enum.TemplateFormatFString,
				},
			},
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B1"),
			},
			Name: "French Translation with Go Template",
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeUser,
					Content: "Translate the following text to French: {{ .text }}",
					Type:    enum.TemplateFormatGo,
				},
			},
		},
	}
	task := &models.Task{
		BaseModel: models.BaseModel{
			ID: ulid.Make(),
		},
		Name:        "Translation Task",
		Description: "A task to translate text from English to French.",
	}

	mock := s.getMockStore()
	for _, tmpl := range templates {
		mock.SetPromptTemplateFixture(tmpl)
	}

	s.Run("NoTemplates", func() {
		rep, err := s.client.ListPromptTemplates(ctx, ulid.Make(), nil)
		s.NoError(err, "could not list prompt templates")
		s.Empty(rep.PromptTemplates, "should return no prompt templates when none exist")
	})

	s.Run("BadToken", func() {
		query := &api.PromptTemplateListQuery{
			PageQuery: api.PageQuery{
				NextPageToken: "this is not a page token",
			},
		}
		_, err := s.client.ListPromptTemplates(ctx, task.ID, query)
		s.Error(err, "should return an error for an invalid page token")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("DefaultCursor", func() {
		// Make a request to list prompt templates
		rep, err := s.client.ListPromptTemplates(ctx, task.ID, nil)
		s.NoError(err, "could not list prompt templates")
		s.Len(rep.PromptTemplates, 2, "should return two prompt templates")
		for i, tmpl := range rep.PromptTemplates {
			s.NotEmpty(tmpl.ID, "prompt template ID should not be empty")
			s.NotEmpty(tmpl.Messages, "prompt template messages should not be empty")
			s.Equal(templates[i].Messages[0].Role.String(), tmpl.Messages[0].Role, "first message role should match")
			s.Equal(templates[i].Messages[0].Content, tmpl.Messages[0].Content, "first message content should match")
			s.Equal(templates[i].Messages[0].Type.String(), tmpl.Messages[0].Type, "first message type should match")
		}
		s.Empty(rep.Page.NextPageToken, "should not return a next page token")
		s.Empty(rep.Page.PrevPageToken, "should not return a previous page token")
	})

	s.Run("SinglePageReponse", func() {
		query := &api.PromptTemplateListQuery{
			PageQuery: api.PageQuery{
				PageSize: 2,
			},
		}
		rep, err := s.client.ListPromptTemplates(ctx, task.ID, query)
		s.NoError(err, "could not list prompt templates")
		s.Len(rep.PromptTemplates, 2, "should return two prompt templates")
		s.Empty(rep.Page.NextPageToken, "should not return a next page token")
		s.Empty(rep.Page.PrevPageToken, "should not return a prev page token")
	})

	s.Run("MultiplePageResponse", func() {
		query := &api.PromptTemplateListQuery{
			PageQuery: api.PageQuery{
				PageSize: 1,
			},
		}
		rep, err := s.client.ListPromptTemplates(ctx, task.ID, query)
		s.NoError(err, "could not list prompt templates")
		s.Len(rep.PromptTemplates, 1, "should return one prompt template")
		s.NotEmpty(rep.Page.NextPageToken, "should return a next page token")

		// Fetch the next page
		query.NextPageToken = rep.Page.NextPageToken
		rep2, err := s.client.ListPromptTemplates(ctx, task.ID, query)
		s.NoError(err, "could not list prompt templates on second page")
		s.Len(rep2.PromptTemplates, 1, "should return one prompt template on second page")
		s.Empty(rep2.Page.NextPageToken, "should not return a next page token on last page")
		s.NotEmpty(rep2.Page.PrevPageToken, "should return a previous page token on second page")

		// Request the previous page
		query.NextPageToken = rep2.Page.PrevPageToken
		rep3, err := s.client.ListPromptTemplates(ctx, task.ID, query)
		s.NoError(err, "could not list prompt templates on previous page")
		s.Len(rep3.PromptTemplates, 1, "should return one prompt template on previous page")
		s.Equal(rep.PromptTemplates[0].ID, rep3.PromptTemplates[0].ID, "should return the same prompt template on previous page")
		s.Equal(rep.PromptTemplates[0].Name, rep3.PromptTemplates[0].Name, "should return the same prompt template name on previous page")
		s.NotEmpty(rep3.Page.NextPageToken, "should return a next page token for the first page")
		s.Empty(rep3.Page.PrevPageToken, "should not return a previous page token for the first page")
	})
}

func (s *serverTestSuite) TestCreatePromptTemplate() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.Run("Success", func() {
		defer s.resetStore()

		request := &api.PromptTemplate{
			Name: "French Translation",
			Messages: []*api.MessageTemplate{
				{
					Role:    enum.RoleTypeSystem.String(),
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatFString.String(),
				},
				{
					Role:    enum.RoleTypeUser.String(),
					Content: "Translate the following text to French: {text}",
					Type:    enum.TemplateFormatFString.String(),
				},
			},
		}

		rep, err := s.client.CreatePromptTemplate(ctx, ulid.Make(), request)
		s.NoError(err, "could not create prompt template")
		s.NotEmpty(rep.ID, "created prompt template ID should not be empty")
		s.Len(rep.Messages, 2, "created prompt template should have two messages")

		// Prompt template should be created in the store
		template, err := s.getMockStore().GetPromptTemplate(ctx, rep.ID)
		s.NoError(err, "could not get created prompt template from store")
		s.Equal(rep.ID, template.ID, "prompt template ID should match")
		s.Len(template.Messages, 2, "prompt template messages should match")
	})

	s.Run("BadTemplate", func() {
		request := &api.PromptTemplate{
			Name: "Invalid Template",
			Messages: []*api.MessageTemplate{
				{
					Role:    enum.RoleTypeSystem.String(),
					Content: "This is a message template",
					Type:    "not-a-valid-type",
				},
			},
		}

		_, err := s.client.CreatePromptTemplate(ctx, ulid.Make(), request)
		s.Error(err, "should return an error for invalid template format")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})
}

func (s *serverTestSuite) TestGetPromptTemplate() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.Run("Success", func() {
		defer s.resetStore()

		// Create a prompt template to retrieve
		template := &models.PromptTemplate{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B2"),
			},
			Name: "French Translation",
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatFString,
				},
				{
					Role:    enum.RoleTypeUser,
					Content: "Translate the following text to French: {text}",
					Type:    enum.TemplateFormatFString,
				},
			},
		}
		mock.SetPromptTemplateFixture(template)

		rep, err := s.client.GetPromptTemplate(ctx, template.ID)
		s.NoError(err, "could not get prompt template")
		s.Equal(template.ID, rep.ID, "prompt template ID should match")
		s.Len(rep.Messages, 2, "should return two messages in the prompt template")
	})

	s.Run("NotFound", func() {
		_, err := s.client.GetPromptTemplate(ctx, ulid.Make())
		s.Error(err, "should return an error for non-existent prompt template")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestUpdatePromptTemplate() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := &api.PromptTemplate{
		Name: "Updated French Translation",
		Messages: []*api.MessageTemplate{
			{
				Role:    enum.RoleTypeSystem.String(),
				Content: "You are a helpful assistant.",
				Type:    enum.TemplateFormatFString.String(),
			},
			{
				Role:    enum.RoleTypeUser.String(),
				Content: "Translate the following text to French: {text}",
				Type:    enum.TemplateFormatFString.String(),
			},
		},
	}

	s.Run("Success", func() {
		defer s.resetStore()

		// Create a prompt template to update
		template := &models.PromptTemplate{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B3"),
			},
			Name: "French Translation",
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatFString,
				},
				{
					Role:    enum.RoleTypeUser,
					Content: "Translate the following text to French: {{ text }}",
					Type:    enum.TemplateFormatGo,
				},
			},
		}
		mock := s.getMockStore()
		mock.SetPromptTemplateFixture(template)

		updateRequest := &api.PromptTemplate{
			ID:   template.ID,
			Name: "Updated French Translation",
			Messages: []*api.MessageTemplate{
				{
					Role:    enum.RoleTypeUser.String(),
					Content: "Translate the following text to French: {text}",
					Type:    enum.TemplateFormatFString.String(),
				},
			},
		}
		rep, err := s.client.UpdatePromptTemplate(ctx, updateRequest)
		s.NoError(err, "could not update prompt template")
		s.Equal(template.ID, rep.ID, "updated prompt template ID should match")
		s.Len(rep.Messages, 1, "should only be one message in the updated prompt template")

		// Verify the update in the store
		storedTemplate, err := s.getMockStore().GetPromptTemplate(ctx, template.ID)
		s.NoError(err, "could not get updated prompt template from store")
		s.Equal(template.ID, storedTemplate.ID, "prompt template ID should match")
		s.Len(storedTemplate.Messages, 1, "should only be one message in the updated prompt template")
		s.Equal(updateRequest.Messages[0].Content, storedTemplate.Messages[0].Content, "message content should match updated content")
	})

	s.Run("NotFound", func() {
		update.ID = ulid.Make()
		_, err := s.client.UpdatePromptTemplate(ctx, update)
		s.Error(err, "should return an error for non-existent prompt template")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDeletePromptTemplate() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.Run("Success", func() {
		defer s.resetStore()

		// Create a prompt template to delete
		template := &models.PromptTemplate{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B4"),
			},
			Name: "French Translation",
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatFString,
				},
			},
		}
		mock := s.getMockStore()
		mock.SetPromptTemplateFixture(template)

		err := s.client.DeletePromptTemplate(ctx, template.ID)
		s.NoError(err, "could not delete prompt template")

		// Verify the deletion in the store
		_, err = s.getMockStore().GetPromptTemplate(ctx, template.ID)
		s.Error(err, "should return an error for deleted prompt template")
	})

	s.Run("NotFound", func() {
		err := s.client.DeletePromptTemplate(ctx, ulid.Make())
		s.Error(err, "should return an error for non-existent prompt template")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}
