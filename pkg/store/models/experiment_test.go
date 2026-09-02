package models_test

import (
	"database/sql"
	"testing"

	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/ulid"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	. "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Experiment
//=============================================================================

// TestExperimentCRUDConformance verifies Experiment satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestExperimentCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Experiment]{
		Table:  "experiments",
		Create: suite.NewExperiment,
		Update: suite.UpdateExperiment,
	})
}

func TestExperiment_HorizonCopiesModelSlug(t *testing.T) {
	experiment := suite.NewExperiment()
	experiment.Model = &Model{Slug: "openrouter/model"}
	task, err := experiment.Horizon()
	require.NoError(t, err)
	require.Equal(t, "openrouter/model", task.Model.Slug)
}

func TestExperiment_HorizonRequiresModel(t *testing.T) {
	experiment := suite.NewExperiment()
	_, err := experiment.Horizon()
	require.ErrorIs(t, err, errors.ErrMissingModel)
}

// Copies and normalizes the Experiment's selected Horizon capabilities.
func TestExperiment_HorizonCopiesCapabilities(t *testing.T) {
	experiment := suite.NewExperiment()
	experiment.Model = &Model{Slug: "openrouter/model"}
	toolID := ulid.Make()
	resourceID := ulid.Make()
	promptID := ulid.Make()
	experiment.Capabilities = &ExperimentCapabilities{
		{Type: resource.IntegrationTool, ID: toolID},
		{Type: resource.IntegrationPrompt, ID: promptID},
		{Type: resource.IntegrationResource, ID: resourceID},
		{Type: resource.IntegrationTool, ID: toolID},
	}

	task, err := experiment.Horizon()
	require.NoError(t, err)
	require.Equal(t, []string{promptID.String()}, task.Capabilities.Prompts)
	require.Equal(t, []string{resourceID.String()}, task.Capabilities.Resources)
	require.Equal(t, []string{toolID.String()}, task.Capabilities.Tools)
}

type stubHorizonLoader struct {
	task   *Task
	model  *Model
	schema *Schema
}

func (s stubHorizonLoader) RetrieveTask(any) (*Task, error) { return s.task, nil }
func (s stubHorizonLoader) RetrieveModel(any) (*Model, error) {
	return s.model, nil
}
func (s stubHorizonLoader) RetrieveSchema(any) (*Schema, error) { return s.schema, nil }

func TestExperiment_AttachHorizonLoadsAssociations(t *testing.T) {
	experiment := suite.NewExperiment()
	experiment.ModelID = ulid.NullULID{ULID: suite.MockULID, Valid: true}
	loader := stubHorizonLoader{
		task:  &Task{Name: "Task", Slug: "task"},
		model: &Model{Slug: "openrouter/model"},
	}

	require.NoError(t, experiment.AttachHorizon(loader))
	require.Equal(t, loader.task, experiment.Task)
	require.Equal(t, loader.model, experiment.Model)
}

func TestExperiment_AttachHorizonRequiresModel(t *testing.T) {
	experiment := suite.NewExperiment()
	experiment.ModelID = ulid.NullULID{}
	require.ErrorIs(t, experiment.AttachHorizon(stubHorizonLoader{}), errors.ErrMissingModel)
}

func TestExperiment_ValidateInvalid(t *testing.T) {
	t.Run("MissingName", func(t *testing.T) {
		experiment := &Experiment{
			TaskID:         suite.MockULID,
			ModelID:        ulid.NullULID{ULID: suite.MockULID, Valid: true},
			ContextType:    sql.NullString{String: "application/json", Valid: true},
			InputTypes:     fields.NullStringArray{StringArray: []string{"application/json"}, Valid: true},
			InputModality:  1,
			OutputTypes:    fields.NullStringArray{StringArray: []string{"text/plain"}, Valid: true},
			OutputModality: 1,
			Renderer:       render.Go,
			Prompts:        fields.NullJSONB{JSONB: fields.JSONB(`[]`), Valid: true},
			Parameters:     fields.NullJSONB{JSONB: fields.JSONB(`{}`), Valid: true},
		}
		experiment.Prepare(tidal.Create)
		require.ErrorIs(t, experiment.Validate(tidal.Create), errors.ErrNotNull)
	})
}

//=============================================================================
// ExperimentPrompt
//=============================================================================

// TestExperimentPromptCRUDConformance verifies ExperimentPrompt satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestExperimentPromptCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*ExperimentPrompt]{
		Table:  "experiment_prompts",
		Create: suite.NewExperimentPrompt,
		Update: func(_ *ExperimentPrompt) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is experiment_id + prompt_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

//=============================================================================
// ExperimentResource
//=============================================================================

// TestExperimentResourceCRUDConformance verifies ExperimentResource satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestExperimentResourceCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*ExperimentResource]{
		Table:  "experiment_resources",
		Create: suite.NewExperimentResource,
		Update: func(_ *ExperimentResource) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is experiment_id + resource_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

//=============================================================================
// ExperimentTool
//=============================================================================

// TestExperimentToolCRUDConformance verifies ExperimentTool satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestExperimentToolCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*ExperimentTool]{
		Table:  "experiment_tools",
		Create: suite.NewExperimentTool,
		Update: func(_ *ExperimentTool) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is experiment_id + tool_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

//=============================================================================
// ExperimentTestCase
//=============================================================================

// TestExperimentTestCaseCRUDConformance verifies ExperimentTestCase satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestExperimentTestCaseCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*ExperimentTestCase]{
		Table:  "experiment_test_cases",
		Create: suite.NewExperimentTestCase,
		Update: suite.UpdateExperimentTestCase,
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is experiment_id + test_case_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}
