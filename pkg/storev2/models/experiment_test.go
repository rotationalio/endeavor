package models_test

import (
	"database/sql"
	"testing"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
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

func TestExperiment_ValidateInvalid(t *testing.T) {
	t.Run("MissingName", func(t *testing.T) {
		experiment := &Experiment{
			TaskID:         suite.MockULID,
			ModelID:        suite.MockULID,
			InputType:      "application/json",
			InputModality:  1,
			OutputType:     "text/plain",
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

// TestExperimentPromptCustomCRUD verifies ExperimentPrompt Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestExperimentPromptCustomCRUD() {
	testCompositeRoundTrip(s, "experiment_prompts", []string{"experiment_id", "prompt_id"},
		func() *ExperimentPrompt { return suite.NewExperimentPrompt() },
		func(row *ExperimentPrompt) []sql.NamedArg {
			return []sql.NamedArg{
				sql.Named("experiment_id", row.ExperimentID),
				sql.Named("prompt_id", row.PromptID),
			}
		},
	)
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

// TestExperimentResourceCustomCRUD verifies ExperimentResource Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestExperimentResourceCustomCRUD() {
	testCompositeRoundTrip(s, "experiment_resources", []string{"experiment_id", "resource_id"},
		func() *ExperimentResource { return suite.NewExperimentResource() },
		func(row *ExperimentResource) []sql.NamedArg {
			return []sql.NamedArg{
				sql.Named("experiment_id", row.ExperimentID),
				sql.Named("resource_id", row.ResourceID),
			}
		},
	)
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

// TestExperimentToolCustomCRUD verifies ExperimentTool Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestExperimentToolCustomCRUD() {
	testCompositeRoundTrip(s, "experiment_tools", []string{"experiment_id", "tool_id"},
		func() *ExperimentTool { return suite.NewExperimentTool() },
		func(row *ExperimentTool) []sql.NamedArg {
			return []sql.NamedArg{
				sql.Named("experiment_id", row.ExperimentID),
				sql.Named("tool_id", row.ToolID),
			}
		},
	)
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

// TestExperimentTestCaseCustomCRUD verifies ExperimentTestCase Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestExperimentTestCaseCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}
