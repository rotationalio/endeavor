package store

// Junction-table store operations (composite-key models).

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// TaskTestCase
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListTaskTestCases(filter filter.ListFilter) (tidal.Cursor[*models.TaskTestCase], error) {
	if b, ok := tx.Tx.(TaskTestCaseStore); ok {
		return b.ListTaskTestCases(filter)
	}
	return crud.TaskTestCases.List(tx.Tx, filter)
}

func (tx *Txn) CreateTaskTestCase(row *models.TaskTestCase) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskTestCaseStore); ok {
		return b.CreateTaskTestCase(row)
	}
	return crud.TaskTestCases.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveTaskTestCase(taskID, testCaseID ulid.ULID) (*models.TaskTestCase, error) {
	if b, ok := tx.Tx.(TaskTestCaseStore); ok {
		return b.RetrieveTaskTestCase(taskID, testCaseID)
	}
	return crud.TaskTestCases.Retrieve(tx.Tx, sql.Named("task_id", taskID), sql.Named("test_case_id", testCaseID))
}

func (tx *Txn) DeleteTaskTestCase(taskID, testCaseID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskTestCaseStore); ok {
		return b.DeleteTaskTestCase(taskID, testCaseID)
	}
	return crud.TaskTestCases.Delete(tx.Tx, sql.Named("task_id", taskID), sql.Named("test_case_id", testCaseID))
}

// --- Store Methods ---

func (s *Store) ListTaskTestCases(ctx context.Context, filter filter.ListFilter) (out []*models.TaskTestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TaskTestCase]
		if cursor, terr = tx.ListTaskTestCases(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateTaskTestCase(ctx context.Context, row *models.TaskTestCase) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateTaskTestCase(row)
		return err
	})
}

func (s *Store) RetrieveTaskTestCase(ctx context.Context, taskID, testCaseID ulid.ULID) (row *models.TaskTestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveTaskTestCase(taskID, testCaseID)
		return terr
	})
	return row, err
}

func (s *Store) DeleteTaskTestCase(ctx context.Context, taskID, testCaseID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteTaskTestCase(taskID, testCaseID)
		return err
	})
}

//===========================================================================
// TaskVersionIntegration
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListTaskVersionIntegrations(filter filter.ListFilter) (tidal.Cursor[*models.TaskVersionIntegration], error) {
	if b, ok := tx.Tx.(TaskVersionIntegrationStore); ok {
		return b.ListTaskVersionIntegrations(filter)
	}
	return crud.TaskVersionIntegrations.List(tx.Tx, filter)
}

func (tx *Txn) CreateTaskVersionIntegration(row *models.TaskVersionIntegration) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskVersionIntegrationStore); ok {
		return b.CreateTaskVersionIntegration(row)
	}
	return crud.TaskVersionIntegrations.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveTaskVersionIntegration(taskVersionID, integrationID ulid.ULID) (*models.TaskVersionIntegration, error) {
	if b, ok := tx.Tx.(TaskVersionIntegrationStore); ok {
		return b.RetrieveTaskVersionIntegration(taskVersionID, integrationID)
	}
	return crud.TaskVersionIntegrations.Retrieve(tx.Tx, sql.Named("task_version_id", taskVersionID), sql.Named("integration_id", integrationID))
}

func (tx *Txn) DeleteTaskVersionIntegration(taskVersionID, integrationID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskVersionIntegrationStore); ok {
		return b.DeleteTaskVersionIntegration(taskVersionID, integrationID)
	}
	return crud.TaskVersionIntegrations.Delete(tx.Tx,
		sql.Named("task_version_id", taskVersionID),
		sql.Named("integration_id", integrationID),
	)
}

// --- Store Methods ---

func (s *Store) ListTaskVersionIntegrations(ctx context.Context, filter filter.ListFilter) (out []*models.TaskVersionIntegration, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TaskVersionIntegration]
		if cursor, terr = tx.ListTaskVersionIntegrations(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateTaskVersionIntegration(ctx context.Context, row *models.TaskVersionIntegration) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateTaskVersionIntegration(row)
		return err
	})
}

func (s *Store) RetrieveTaskVersionIntegration(ctx context.Context, taskVersionID, integrationID ulid.ULID) (row *models.TaskVersionIntegration, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveTaskVersionIntegration(taskVersionID, integrationID)
		return terr
	})
	return row, err
}

func (s *Store) DeleteTaskVersionIntegration(ctx context.Context, taskVersionID, integrationID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteTaskVersionIntegration(taskVersionID, integrationID)
		return err
	})
}

//===========================================================================
// ExperimentPrompt
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListExperimentPrompts(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentPrompt], error) {
	if b, ok := tx.Tx.(ExperimentPromptStore); ok {
		return b.ListExperimentPrompts(filter)
	}
	return crud.ExperimentPrompts.List(tx.Tx, filter)
}

func (tx *Txn) MaterializeExperimentPrompts(filter filter.ListFilter) (out []*models.ExperimentPrompt, err error) {
	var cursor tidal.Cursor[*models.ExperimentPrompt]
	if cursor, err = tx.ListExperimentPrompts(filter); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()
	return cursor.List()
}

func (tx *Txn) CreateExperimentPrompt(row *models.ExperimentPrompt) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentPromptStore); ok {
		return b.CreateExperimentPrompt(row)
	}
	return crud.ExperimentPrompts.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveExperimentPrompt(experimentID, promptID ulid.ULID) (*models.ExperimentPrompt, error) {
	if b, ok := tx.Tx.(ExperimentPromptStore); ok {
		return b.RetrieveExperimentPrompt(experimentID, promptID)
	}
	return crud.ExperimentPrompts.Retrieve(tx.Tx, sql.Named("experiment_id", experimentID), sql.Named("prompt_id", promptID))
}

func (tx *Txn) DeleteExperimentPrompt(experimentID, promptID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentPromptStore); ok {
		return b.DeleteExperimentPrompt(experimentID, promptID)
	}
	return crud.ExperimentPrompts.Delete(tx.Tx, sql.Named("experiment_id", experimentID), sql.Named("prompt_id", promptID))
}

// --- Store Methods ---

func (s *Store) ListExperimentPrompts(ctx context.Context, filter filter.ListFilter) (out []*models.ExperimentPrompt, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.ExperimentPrompt]
		if cursor, terr = tx.ListExperimentPrompts(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateExperimentPrompt(ctx context.Context, row *models.ExperimentPrompt) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateExperimentPrompt(row)
		return err
	})
}

func (s *Store) RetrieveExperimentPrompt(ctx context.Context, experimentID, promptID ulid.ULID) (row *models.ExperimentPrompt, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveExperimentPrompt(experimentID, promptID)
		return terr
	})
	return row, err
}

func (s *Store) DeleteExperimentPrompt(ctx context.Context, experimentID, promptID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteExperimentPrompt(experimentID, promptID)
		return err
	})
}

//===========================================================================
// ExperimentResource
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListExperimentResources(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentResource], error) {
	if b, ok := tx.Tx.(ExperimentResourceStore); ok {
		return b.ListExperimentResources(filter)
	}
	return crud.ExperimentResources.List(tx.Tx, filter)
}

func (tx *Txn) MaterializeExperimentResources(filter filter.ListFilter) (out []*models.ExperimentResource, err error) {
	var cursor tidal.Cursor[*models.ExperimentResource]
	if cursor, err = tx.ListExperimentResources(filter); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()
	return cursor.List()
}

func (tx *Txn) CreateExperimentResource(row *models.ExperimentResource) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentResourceStore); ok {
		return b.CreateExperimentResource(row)
	}
	return crud.ExperimentResources.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveExperimentResource(experimentID, resourceID ulid.ULID) (*models.ExperimentResource, error) {
	if b, ok := tx.Tx.(ExperimentResourceStore); ok {
		return b.RetrieveExperimentResource(experimentID, resourceID)
	}
	return crud.ExperimentResources.Retrieve(tx.Tx, sql.Named("experiment_id", experimentID), sql.Named("resource_id", resourceID))
}

func (tx *Txn) DeleteExperimentResource(experimentID, resourceID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentResourceStore); ok {
		return b.DeleteExperimentResource(experimentID, resourceID)
	}
	return crud.ExperimentResources.Delete(tx.Tx, sql.Named("experiment_id", experimentID), sql.Named("resource_id", resourceID))
}

// --- Store Methods ---

func (s *Store) ListExperimentResources(ctx context.Context, filter filter.ListFilter) (out []*models.ExperimentResource, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.ExperimentResource]
		if cursor, terr = tx.ListExperimentResources(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateExperimentResource(ctx context.Context, row *models.ExperimentResource) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateExperimentResource(row)
		return err
	})
}

func (s *Store) RetrieveExperimentResource(ctx context.Context, experimentID, resourceID ulid.ULID) (row *models.ExperimentResource, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveExperimentResource(experimentID, resourceID)
		return terr
	})
	return row, err
}

func (s *Store) DeleteExperimentResource(ctx context.Context, experimentID, resourceID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteExperimentResource(experimentID, resourceID)
		return err
	})
}

//===========================================================================
// ExperimentTool
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListExperimentTools(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentTool], error) {
	if b, ok := tx.Tx.(ExperimentToolStore); ok {
		return b.ListExperimentTools(filter)
	}
	return crud.ExperimentTools.List(tx.Tx, filter)
}

func (tx *Txn) MaterializeExperimentTools(filter filter.ListFilter) (out []*models.ExperimentTool, err error) {
	var cursor tidal.Cursor[*models.ExperimentTool]
	if cursor, err = tx.ListExperimentTools(filter); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()
	return cursor.List()
}

func (tx *Txn) CreateExperimentTool(row *models.ExperimentTool) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentToolStore); ok {
		return b.CreateExperimentTool(row)
	}
	return crud.ExperimentTools.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveExperimentTool(experimentID, toolID ulid.ULID) (*models.ExperimentTool, error) {
	if b, ok := tx.Tx.(ExperimentToolStore); ok {
		return b.RetrieveExperimentTool(experimentID, toolID)
	}
	return crud.ExperimentTools.Retrieve(tx.Tx, sql.Named("experiment_id", experimentID), sql.Named("tool_id", toolID))
}

func (tx *Txn) DeleteExperimentTool(experimentID, toolID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ExperimentToolStore); ok {
		return b.DeleteExperimentTool(experimentID, toolID)
	}
	return crud.ExperimentTools.Delete(tx.Tx, sql.Named("experiment_id", experimentID), sql.Named("tool_id", toolID))
}

// --- Store Methods ---

func (s *Store) ListExperimentTools(ctx context.Context, filter filter.ListFilter) (out []*models.ExperimentTool, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.ExperimentTool]
		if cursor, terr = tx.ListExperimentTools(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateExperimentTool(ctx context.Context, row *models.ExperimentTool) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateExperimentTool(row)
		return err
	})
}

func (s *Store) RetrieveExperimentTool(ctx context.Context, experimentID, toolID ulid.ULID) (row *models.ExperimentTool, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveExperimentTool(experimentID, toolID)
		return terr
	})
	return row, err
}

func (s *Store) DeleteExperimentTool(ctx context.Context, experimentID, toolID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteExperimentTool(experimentID, toolID)
		return err
	})
}

//===========================================================================
// GenerationMedia
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListGenerationMedia(filter filter.ListFilter) (tidal.Cursor[*models.GenerationMedia], error) {
	if b, ok := tx.Tx.(GenerationMediaStore); ok {
		return b.ListGenerationMedia(filter)
	}
	return crud.GenerationMedia.List(tx.Tx, filter)
}

func (tx *Txn) CreateGenerationMedia(row *models.GenerationMedia) (sql.Result, error) {
	if b, ok := tx.Tx.(GenerationMediaStore); ok {
		return b.CreateGenerationMedia(row)
	}
	return crud.GenerationMedia.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveGenerationMedia(generationID, mediaID ulid.ULID) (*models.GenerationMedia, error) {
	if b, ok := tx.Tx.(GenerationMediaStore); ok {
		return b.RetrieveGenerationMedia(generationID, mediaID)
	}
	return crud.GenerationMedia.Retrieve(tx.Tx, sql.Named("generation_id", generationID), sql.Named("media_id", mediaID))
}

func (tx *Txn) DeleteGenerationMedia(generationID, mediaID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(GenerationMediaStore); ok {
		return b.DeleteGenerationMedia(generationID, mediaID)
	}
	return crud.GenerationMedia.Delete(tx.Tx, sql.Named("generation_id", generationID), sql.Named("media_id", mediaID))
}

// --- Store Methods ---

func (s *Store) ListGenerationMedia(ctx context.Context, filter filter.ListFilter) (out []*models.GenerationMedia, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.GenerationMedia]
		if cursor, terr = tx.ListGenerationMedia(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateGenerationMedia(ctx context.Context, row *models.GenerationMedia) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateGenerationMedia(row)
		return err
	})
}

func (s *Store) RetrieveGenerationMedia(ctx context.Context, generationID, mediaID ulid.ULID) (row *models.GenerationMedia, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveGenerationMedia(generationID, mediaID)
		return terr
	})
	return row, err
}

func (s *Store) DeleteGenerationMedia(ctx context.Context, generationID, mediaID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteGenerationMedia(generationID, mediaID)
		return err
	})
}

//===========================================================================
// IntegrationCategory
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListIntegrationCategories(filter filter.ListFilter) (tidal.Cursor[*models.IntegrationCategory], error) {
	if b, ok := tx.Tx.(IntegrationCategoryStore); ok {
		return b.ListIntegrationCategories(filter)
	}
	return crud.IntegrationCategories.List(tx.Tx, filter)
}

func (tx *Txn) CreateIntegrationCategory(row *models.IntegrationCategory) (sql.Result, error) {
	if b, ok := tx.Tx.(IntegrationCategoryStore); ok {
		return b.CreateIntegrationCategory(row)
	}
	return crud.IntegrationCategories.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveIntegrationCategory(integrationID, categoryID ulid.ULID) (*models.IntegrationCategory, error) {
	if b, ok := tx.Tx.(IntegrationCategoryStore); ok {
		return b.RetrieveIntegrationCategory(integrationID, categoryID)
	}
	return crud.IntegrationCategories.Retrieve(tx.Tx, sql.Named("integration_id", integrationID), sql.Named("category_id", categoryID))
}

func (tx *Txn) DeleteIntegrationCategory(integrationID, categoryID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(IntegrationCategoryStore); ok {
		return b.DeleteIntegrationCategory(integrationID, categoryID)
	}
	return crud.IntegrationCategories.Delete(tx.Tx, sql.Named("integration_id", integrationID), sql.Named("category_id", categoryID))
}

// --- Store Methods ---

func (s *Store) ListIntegrationCategories(ctx context.Context, filter filter.ListFilter) (out []*models.IntegrationCategory, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.IntegrationCategory]
		if cursor, terr = tx.ListIntegrationCategories(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateIntegrationCategory(ctx context.Context, row *models.IntegrationCategory) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateIntegrationCategory(row)
		return err
	})
}

func (s *Store) RetrieveIntegrationCategory(ctx context.Context, integrationID, categoryID ulid.ULID) (row *models.IntegrationCategory, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveIntegrationCategory(integrationID, categoryID)
		return terr
	})
	return row, err
}

func (s *Store) DeleteIntegrationCategory(ctx context.Context, integrationID, categoryID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteIntegrationCategory(integrationID, categoryID)
		return err
	})
}

//===========================================================================
// TestCaseAttachment
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListTestCaseAttachments(filter filter.ListFilter) (tidal.Cursor[*models.TestCaseAttachment], error) {
	if b, ok := tx.Tx.(TestCaseAttachmentStore); ok {
		return b.ListTestCaseAttachments(filter)
	}
	return crud.TestCaseAttachments.List(tx.Tx, filter)
}

func (tx *Txn) CreateTestCaseAttachment(row *models.TestCaseAttachment) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseAttachmentStore); ok {
		return b.CreateTestCaseAttachment(row)
	}
	return crud.TestCaseAttachments.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveTestCaseAttachment(testCaseVersionID, mediaID ulid.ULID) (*models.TestCaseAttachment, error) {
	if b, ok := tx.Tx.(TestCaseAttachmentStore); ok {
		return b.RetrieveTestCaseAttachment(testCaseVersionID, mediaID)
	}
	return crud.TestCaseAttachments.Retrieve(tx.Tx, sql.Named("test_case_version_id", testCaseVersionID), sql.Named("media_id", mediaID))
}

func (tx *Txn) DeleteTestCaseAttachment(testCaseVersionID, mediaID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseAttachmentStore); ok {
		return b.DeleteTestCaseAttachment(testCaseVersionID, mediaID)
	}
	return crud.TestCaseAttachments.Delete(tx.Tx, sql.Named("test_case_version_id", testCaseVersionID), sql.Named("media_id", mediaID))
}

// --- Store Methods ---

func (s *Store) ListTestCaseAttachments(ctx context.Context, filter filter.ListFilter) (out []*models.TestCaseAttachment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TestCaseAttachment]
		if cursor, terr = tx.ListTestCaseAttachments(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateTestCaseAttachment(ctx context.Context, row *models.TestCaseAttachment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateTestCaseAttachment(row)
		return err
	})
}

func (s *Store) RetrieveTestCaseAttachment(ctx context.Context, testCaseVersionID, mediaID ulid.ULID) (row *models.TestCaseAttachment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveTestCaseAttachment(testCaseVersionID, mediaID)
		return terr
	})
	return row, err
}

func (s *Store) DeleteTestCaseAttachment(ctx context.Context, testCaseVersionID, mediaID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteTestCaseAttachment(testCaseVersionID, mediaID)
		return err
	})
}
