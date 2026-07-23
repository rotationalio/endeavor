package mock

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//============================================================================
// AgentTestCaseStore
//============================================================================

const (
	ListTestCasesForAgent = "ListTestCasesForAgent"
)

func (s *Store) ListTestCasesForAgent(idOrSlug sql.NamedArg, filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
	if s.OnListTestCasesForAgent != nil {
		s.calls[ListTestCasesForAgent]++
		return s.OnListTestCasesForAgent(idOrSlug, filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTestCasesForAgent))
}

//===========================================================================
// TaskTestCaseStore
//===========================================================================

const (
	ListTestCasesForTask = "ListTestCasesForTask"
	ListTaskTestCases    = "ListTaskTestCases"
	CreateTaskTestCase   = "CreateTaskTestCase"
	RetrieveTaskTestCase = "RetrieveTaskTestCase"
	DeleteTaskTestCase   = "DeleteTaskTestCase"
)

func (s *Store) ListTestCasesForTask(idOrSlug sql.NamedArg, filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
	if s.OnListTestCasesForTask != nil {
		s.calls[ListTestCasesForTask]++
		return s.OnListTestCasesForTask(idOrSlug, filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTestCasesForTask))
}

func (s *Store) ListTaskTestCases(filter filter.ListFilter) (tidal.Cursor[*models.TaskTestCase], error) {
	if s.OnListTaskTestCases != nil {
		s.calls[ListTaskTestCases]++
		return s.OnListTaskTestCases(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTaskTestCases))
}

func (s *Store) CreateTaskTestCase(taskTestCase *models.TaskTestCase) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTaskTestCase != nil {
		s.calls[CreateTaskTestCase]++
		return s.OnCreateTaskTestCase(taskTestCase)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTaskTestCase))
}

func (s *Store) RetrieveTaskTestCase(taskID, testCaseID ulid.ULID) (*models.TaskTestCase, error) {
	if s.OnRetrieveTaskTestCase != nil {
		s.calls[RetrieveTaskTestCase]++
		return s.OnRetrieveTaskTestCase(taskID, testCaseID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTaskTestCase))
}

func (s *Store) DeleteTaskTestCase(taskID, testCaseID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTaskTestCase != nil {
		s.calls[DeleteTaskTestCase]++
		return s.OnDeleteTaskTestCase(taskID, testCaseID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTaskTestCase))
}

//===========================================================================
// TaskVersionIntegrationStore
//===========================================================================

const (
	ListTaskVersionIntegrations    = "ListTaskVersionIntegrations"
	CreateTaskVersionIntegration   = "CreateTaskVersionIntegration"
	RetrieveTaskVersionIntegration = "RetrieveTaskVersionIntegration"
	DeleteTaskVersionIntegration   = "DeleteTaskVersionIntegration"
)

func (s *Store) ListTaskVersionIntegrations(filter filter.ListFilter) (tidal.Cursor[*models.TaskVersionIntegration], error) {
	if s.OnListTaskVersionIntegrations != nil {
		s.calls[ListTaskVersionIntegrations]++
		return s.OnListTaskVersionIntegrations(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTaskVersionIntegrations))
}

func (s *Store) CreateTaskVersionIntegration(taskVersionIntegration *models.TaskVersionIntegration) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTaskVersionIntegration != nil {
		s.calls[CreateTaskVersionIntegration]++
		return s.OnCreateTaskVersionIntegration(taskVersionIntegration)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTaskVersionIntegration))
}

func (s *Store) RetrieveTaskVersionIntegration(taskVersionID, integrationID ulid.ULID) (*models.TaskVersionIntegration, error) {
	if s.OnRetrieveTaskVersionIntegration != nil {
		s.calls[RetrieveTaskVersionIntegration]++
		return s.OnRetrieveTaskVersionIntegration(taskVersionID, integrationID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTaskVersionIntegration))
}

func (s *Store) DeleteTaskVersionIntegration(taskVersionID, integrationID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTaskVersionIntegration != nil {
		s.calls[DeleteTaskVersionIntegration]++
		return s.OnDeleteTaskVersionIntegration(taskVersionID, integrationID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTaskVersionIntegration))
}

//===========================================================================
// ExperimentPromptStore
//===========================================================================

const (
	ListExperimentPrompts    = "ListExperimentPrompts"
	CreateExperimentPrompt   = "CreateExperimentPrompt"
	RetrieveExperimentPrompt = "RetrieveExperimentPrompt"
	DeleteExperimentPrompt   = "DeleteExperimentPrompt"
)

func (s *Store) ListExperimentPrompts(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentPrompt], error) {
	if s.OnListExperimentPrompts != nil {
		s.calls[ListExperimentPrompts]++
		return s.OnListExperimentPrompts(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListExperimentPrompts))
}

func (s *Store) CreateExperimentPrompt(experimentPrompt *models.ExperimentPrompt) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateExperimentPrompt != nil {
		s.calls[CreateExperimentPrompt]++
		return s.OnCreateExperimentPrompt(experimentPrompt)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateExperimentPrompt))
}

func (s *Store) RetrieveExperimentPrompt(experimentID, promptID ulid.ULID) (*models.ExperimentPrompt, error) {
	if s.OnRetrieveExperimentPrompt != nil {
		s.calls[RetrieveExperimentPrompt]++
		return s.OnRetrieveExperimentPrompt(experimentID, promptID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveExperimentPrompt))
}

func (s *Store) DeleteExperimentPrompt(experimentID, promptID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteExperimentPrompt != nil {
		s.calls[DeleteExperimentPrompt]++
		return s.OnDeleteExperimentPrompt(experimentID, promptID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteExperimentPrompt))
}

//===========================================================================
// ExperimentResourceStore
//===========================================================================

const (
	ListExperimentResources    = "ListExperimentResources"
	CreateExperimentResource   = "CreateExperimentResource"
	RetrieveExperimentResource = "RetrieveExperimentResource"
	DeleteExperimentResource   = "DeleteExperimentResource"
)

func (s *Store) ListExperimentResources(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentResource], error) {
	if s.OnListExperimentResources != nil {
		s.calls[ListExperimentResources]++
		return s.OnListExperimentResources(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListExperimentResources))
}

func (s *Store) CreateExperimentResource(experimentResource *models.ExperimentResource) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateExperimentResource != nil {
		s.calls[CreateExperimentResource]++
		return s.OnCreateExperimentResource(experimentResource)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateExperimentResource))
}

func (s *Store) RetrieveExperimentResource(experimentID, resourceID ulid.ULID) (*models.ExperimentResource, error) {
	if s.OnRetrieveExperimentResource != nil {
		s.calls[RetrieveExperimentResource]++
		return s.OnRetrieveExperimentResource(experimentID, resourceID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveExperimentResource))
}

func (s *Store) DeleteExperimentResource(experimentID, resourceID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteExperimentResource != nil {
		s.calls[DeleteExperimentResource]++
		return s.OnDeleteExperimentResource(experimentID, resourceID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteExperimentResource))
}

//===========================================================================
// ExperimentToolStore
//===========================================================================

const (
	ListExperimentTools    = "ListExperimentTools"
	CreateExperimentTool   = "CreateExperimentTool"
	RetrieveExperimentTool = "RetrieveExperimentTool"
	DeleteExperimentTool   = "DeleteExperimentTool"
)

func (s *Store) ListExperimentTools(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentTool], error) {
	if s.OnListExperimentTools != nil {
		s.calls[ListExperimentTools]++
		return s.OnListExperimentTools(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListExperimentTools))
}

func (s *Store) CreateExperimentTool(experimentTool *models.ExperimentTool) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateExperimentTool != nil {
		s.calls[CreateExperimentTool]++
		return s.OnCreateExperimentTool(experimentTool)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateExperimentTool))
}

func (s *Store) RetrieveExperimentTool(experimentID, toolID ulid.ULID) (*models.ExperimentTool, error) {
	if s.OnRetrieveExperimentTool != nil {
		s.calls[RetrieveExperimentTool]++
		return s.OnRetrieveExperimentTool(experimentID, toolID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveExperimentTool))
}

func (s *Store) DeleteExperimentTool(experimentID, toolID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteExperimentTool != nil {
		s.calls[DeleteExperimentTool]++
		return s.OnDeleteExperimentTool(experimentID, toolID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteExperimentTool))
}

//===========================================================================
// GenerationMediaStore
//===========================================================================

const (
	ListGenerationMedia     = "ListGenerationMedia"
	CreateGenerationMedia   = "CreateGenerationMedia"
	RetrieveGenerationMedia = "RetrieveGenerationMedia"
	DeleteGenerationMedia   = "DeleteGenerationMedia"
)

func (s *Store) ListGenerationMedia(filter filter.ListFilter) (tidal.Cursor[*models.GenerationMedia], error) {
	if s.OnListGenerationMedia != nil {
		s.calls[ListGenerationMedia]++
		return s.OnListGenerationMedia(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListGenerationMedia))
}

func (s *Store) CreateGenerationMedia(generationMedia *models.GenerationMedia) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateGenerationMedia != nil {
		s.calls[CreateGenerationMedia]++
		return s.OnCreateGenerationMedia(generationMedia)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateGenerationMedia))
}

func (s *Store) RetrieveGenerationMedia(generationID, mediaID ulid.ULID) (*models.GenerationMedia, error) {
	if s.OnRetrieveGenerationMedia != nil {
		s.calls[RetrieveGenerationMedia]++
		return s.OnRetrieveGenerationMedia(generationID, mediaID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveGenerationMedia))
}

func (s *Store) DeleteGenerationMedia(generationID, mediaID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteGenerationMedia != nil {
		s.calls[DeleteGenerationMedia]++
		return s.OnDeleteGenerationMedia(generationID, mediaID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteGenerationMedia))
}

//===========================================================================
// IntegrationCategoryStore
//===========================================================================

const (
	ListIntegrationCategories   = "ListIntegrationCategories"
	CreateIntegrationCategory   = "CreateIntegrationCategory"
	RetrieveIntegrationCategory = "RetrieveIntegrationCategory"
	DeleteIntegrationCategory   = "DeleteIntegrationCategory"
)

func (s *Store) ListIntegrationCategories(filter filter.ListFilter) (tidal.Cursor[*models.IntegrationCategory], error) {
	if s.OnListIntegrationCategories != nil {
		s.calls[ListIntegrationCategories]++
		return s.OnListIntegrationCategories(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListIntegrationCategories))
}

func (s *Store) CreateIntegrationCategory(integrationCategory *models.IntegrationCategory) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateIntegrationCategory != nil {
		s.calls[CreateIntegrationCategory]++
		return s.OnCreateIntegrationCategory(integrationCategory)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateIntegrationCategory))
}

func (s *Store) RetrieveIntegrationCategory(integrationID, categoryID ulid.ULID) (*models.IntegrationCategory, error) {
	if s.OnRetrieveIntegrationCategory != nil {
		s.calls[RetrieveIntegrationCategory]++
		return s.OnRetrieveIntegrationCategory(integrationID, categoryID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveIntegrationCategory))
}

func (s *Store) DeleteIntegrationCategory(integrationID, categoryID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteIntegrationCategory != nil {
		s.calls[DeleteIntegrationCategory]++
		return s.OnDeleteIntegrationCategory(integrationID, categoryID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteIntegrationCategory))
}

//===========================================================================
// TestCaseAttachmentStore
//===========================================================================

const (
	ListTestCaseAttachments    = "ListTestCaseAttachments"
	CreateTestCaseAttachment   = "CreateTestCaseAttachment"
	RetrieveTestCaseAttachment = "RetrieveTestCaseAttachment"
	DeleteTestCaseAttachment   = "DeleteTestCaseAttachment"
)

func (s *Store) ListTestCaseAttachments(filter filter.ListFilter) (tidal.Cursor[*models.TestCaseAttachment], error) {
	if s.OnListTestCaseAttachments != nil {
		s.calls[ListTestCaseAttachments]++
		return s.OnListTestCaseAttachments(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTestCaseAttachments))
}

func (s *Store) CreateTestCaseAttachment(testCaseAttachment *models.TestCaseAttachment) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTestCaseAttachment != nil {
		s.calls[CreateTestCaseAttachment]++
		return s.OnCreateTestCaseAttachment(testCaseAttachment)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTestCaseAttachment))
}

func (s *Store) RetrieveTestCaseAttachment(testCaseVersionID, mediaID ulid.ULID) (*models.TestCaseAttachment, error) {
	if s.OnRetrieveTestCaseAttachment != nil {
		s.calls[RetrieveTestCaseAttachment]++
		return s.OnRetrieveTestCaseAttachment(testCaseVersionID, mediaID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTestCaseAttachment))
}

func (s *Store) DeleteTestCaseAttachment(testCaseVersionID, mediaID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTestCaseAttachment != nil {
		s.calls[DeleteTestCaseAttachment]++
		return s.OnDeleteTestCaseAttachment(testCaseVersionID, mediaID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTestCaseAttachment))
}
