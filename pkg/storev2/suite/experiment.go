package suite

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// NewExperiment returns an experiment row for conformance tests.
func NewExperiment() *models.Experiment {
	return &models.Experiment{
		Name:           "Conformance Experiment",
		Status:         enum.ExperimentStatusDraft,
		TaskID:         TaskID,
		UsageID:        ulid.NullULID{},
		ModelID:        ModelID,
		InputType:      "application/json",
		InputModality:  1,
		InputSchemaID:  ulid.NullULID{},
		OutputType:     "text/plain",
		OutputModality: 2,
		OutputSchemaID: ulid.NullULID{},
		Renderer:       render.Go,
		Prompts:        fields.NullJSONB{JSONB: fields.JSONB(`[{"name":"create"}]`), Valid: true},
		Parameters:     fields.NullJSONB{JSONB: fields.JSONB(`{"temperature":0.1}`), Valid: true},
	}
}

// UpdateExperiment mutates an experiment row for update roundtrip tests.
func UpdateExperiment(e *models.Experiment) {
	e.Name = "Updated Conformance Experiment"
	e.Slug = "updated-conformance-experiment"
	e.Status = enum.ExperimentStatusReady
	e.UsageID = ulid.NullULID{}
	e.ModelID = ModelID
	e.InputType = "application/xml"
	e.InputModality = 3
	e.InputSchemaID = ulid.NullULID{}
	e.OutputType = "text/html"
	e.OutputModality = 4
	e.OutputSchemaID = ulid.NullULID{}
	e.Renderer = render.Go
	e.Prompts = fields.NullJSONB{JSONB: fields.JSONB(`[{"name":"update"}]`), Valid: true}
	e.Parameters = fields.NullJSONB{JSONB: fields.JSONB(`{"temperature":0.9}`), Valid: true}
}

// NewExperimentPrompt returns an experiment prompt association for conformance tests.
func NewExperimentPrompt() *models.ExperimentPrompt {
	return &models.ExperimentPrompt{
		ExperimentID: ExperimentID,
		PromptID:     MCPPromptID,
	}
}

// NewExperimentResource returns an experiment resource association for conformance tests.
func NewExperimentResource() *models.ExperimentResource {
	return &models.ExperimentResource{
		ExperimentID: ExperimentID,
		ResourceID:   MCPResourceID,
	}
}

// NewExperimentTool returns an experiment tool association for conformance tests.
func NewExperimentTool() *models.ExperimentTool {
	return &models.ExperimentTool{
		ExperimentID: ExperimentID,
		ToolID:       MCPToolID,
	}
}

// NewExperimentTestCase returns an experiment test case association for conformance tests.
func NewExperimentTestCase() *models.ExperimentTestCase {
	return &models.ExperimentTestCase{
		ExperimentID:      ExperimentID,
		TestCaseVersionID: TestCaseVersionID,
	}
}

// UpdateExperimentTestCase mutates an experiment test case association for update tests.
func UpdateExperimentTestCase(e *models.ExperimentTestCase) {
	e.GenerationID = ulid.NullULID{ULID: GenerationID, Valid: true}
}
