package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/render"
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
		ModelID:        ulid.NullULID{ULID: ModelID, Valid: true},
		ContextType:    sql.NullString{String: "application/json", Valid: true},
		InputTypes:     fields.NullStringArray{StringArray: []string{"application/json"}, Valid: true},
		InputModality:  1,
		InputSchemaID:  ulid.NullULID{},
		OutputTypes:    fields.NullStringArray{StringArray: []string{"text/plain"}, Valid: true},
		OutputModality: modality.Text,
		OutputSchemaID: ulid.NullULID{},
		Renderer:       render.Go,
		Prompts:        fields.NullJSONB{JSONB: fields.JSONB(`[{"index":0,"role":"user","content":"{{ .context }}","renderer":"go"}]`), Valid: true},
		Parameters:     fields.NullJSONB{JSONB: fields.JSONB(`{"temperature":0.1}`), Valid: true},
	}
}

// UpdateExperiment mutates an experiment row for update roundtrip tests.
func UpdateExperiment(e *models.Experiment) {
	e.Name = "Updated Conformance Experiment"
	e.Slug = "updated-conformance-experiment"
	e.Status = enum.ExperimentStatusReady
	e.UsageID = ulid.NullULID{}
	e.ModelID = ulid.NullULID{ULID: ModelID, Valid: true}
	e.ContextType = sql.NullString{String: "application/xml", Valid: true}
	e.InputTypes = fields.NullStringArray{StringArray: []string{"application/xml"}, Valid: true}
	e.InputModality = 3
	e.InputSchemaID = ulid.NullULID{}
	e.OutputTypes = fields.NullStringArray{StringArray: []string{"text/html"}, Valid: true}
	e.OutputModality = 4
	e.OutputSchemaID = ulid.NullULID{}
	e.Renderer = render.Go
	e.Prompts = fields.NullJSONB{JSONB: fields.JSONB(`[{"index":0,"role":"user","content":"{{ .context }}","renderer":"go"}]`), Valid: true}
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
