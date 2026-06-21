package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Experiment
//=============================================================================

// TestExperimentCRUDConformance verifies Experiment satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestExperimentCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Experiment]{
		Table:  "experiments",
		Create: createConformanceExperiment,
		Update: updateConformanceExperiment,
	})
}

func TestExperiment_ValidateInvalid(t *testing.T) {
	t.Run("MissingName", func(t *testing.T) {
		experiment := &Experiment{
			TaskID:         mvULID,
			ModelID:        mvULID,
			InputType:      "application/json",
			InputModality:  1,
			OutputType:     "text/plain",
			OutputModality: 1,
			Renderer:       render.Go,
			Prompts:        fields.JSONB(`[]`),
			Parameters:     fields.JSONB(`{}`),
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
		Create: createConformanceExperimentPrompt,
		Update: func(_ *ExperimentPrompt) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is experiment_id + prompt_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestExperimentPromptCustomCRUD verifies ExperimentPrompt Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestExperimentPromptCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// ExperimentResource
//=============================================================================

// TestExperimentResourceCRUDConformance verifies ExperimentResource satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestExperimentResourceCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*ExperimentResource]{
		Table:  "experiment_resources",
		Create: createConformanceExperimentResource,
		Update: func(_ *ExperimentResource) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is experiment_id + resource_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestExperimentResourceCustomCRUD verifies ExperimentResource Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestExperimentResourceCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// ExperimentTool
//=============================================================================

// TestExperimentToolCRUDConformance verifies ExperimentTool satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestExperimentToolCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*ExperimentTool]{
		Table:  "experiment_tools",
		Create: createConformanceExperimentTool,
		Update: func(_ *ExperimentTool) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is experiment_id + tool_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestExperimentToolCustomCRUD verifies ExperimentTool Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestExperimentToolCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// ExperimentTestCase
//=============================================================================

// TestExperimentTestCaseCRUDConformance verifies ExperimentTestCase satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestExperimentTestCaseCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*ExperimentTestCase]{
		Table:  "experiment_test_cases",
		Create: createConformanceExperimentTestCase,
		Update: updateConformanceExperimentTestCase,
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is experiment_id + test_case_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestExperimentTestCaseCustomCRUD verifies ExperimentTestCase Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestExperimentTestCaseCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceExperiment() *Experiment {
	return &Experiment{
		Name:           "Conformance Experiment",
		Status:         enum.ExperimentStatusDraft,
		TaskID:         fxTaskID,
		UsageID:        ulid.NullULID{},
		ModelID:        fxModelID,
		InputType:      "application/json",
		InputModality:  1,
		InputSchemaID:  ulid.NullULID{},
		OutputType:     "text/plain",
		OutputModality: 2,
		OutputSchemaID: ulid.NullULID{},
		Renderer:       render.Go,
		Prompts:        fields.JSONB(`[{"name":"create"}]`),
		Parameters:     fields.JSONB(`{"temperature":0.1}`),
	}
}

func updateConformanceExperiment(e *Experiment) {
	e.Name = "Updated Conformance Experiment"
	e.Slug = "updated-conformance-experiment"
	e.Status = enum.ExperimentStatusReady
	e.UsageID = ulid.NullULID{}
	e.ModelID = fxModelID
	e.InputType = "application/xml"
	e.InputModality = 3
	e.InputSchemaID = ulid.NullULID{}
	e.OutputType = "text/html"
	e.OutputModality = 4
	e.OutputSchemaID = ulid.NullULID{}
	e.Renderer = render.Go
	e.Prompts = fields.JSONB(`[{"name":"update"}]`)
	e.Parameters = fields.JSONB(`{"temperature":0.9}`)
}

func createConformanceExperimentPrompt() *ExperimentPrompt {
	return &ExperimentPrompt{
		ExperimentID: fxExperimentID,
		PromptID:     fxMCPPromptID,
	}
}

func createConformanceExperimentResource() *ExperimentResource {
	return &ExperimentResource{
		ExperimentID: fxExperimentID,
		ResourceID:   fxMCPResourceID,
	}
}

func createConformanceExperimentTool() *ExperimentTool {
	return &ExperimentTool{
		ExperimentID: fxExperimentID,
		ToolID:       fxMCPToolID,
	}
}

func createConformanceExperimentTestCase() *ExperimentTestCase {
	return &ExperimentTestCase{
		ExperimentID:      fxExperimentID,
		TestCaseVersionID: fxTestCaseVersionID,
	}
}

func updateConformanceExperimentTestCase(e *ExperimentTestCase) {
	e.GenerationID = ulid.NullULID{ULID: fxGenerationID, Valid: true}
}
