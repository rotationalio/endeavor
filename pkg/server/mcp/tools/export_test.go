package tools

import (
	"context"
	"encoding/json"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
)

// CreateExperimentCaptureTool records the decoded create_experiment input instead
// of calling the store. Input is captured directly because some fields are
// omitted when marshaled back to JSON.
func CreateExperimentCaptureTool() (Tool, func() api.ExperimentCreate) {
	var captured api.ExperimentCreate
	tool := typedTool(CreateExperimentToolName, "Capture create_experiment input.", Behavior{},
		func(_ context.Context, in api.ExperimentCreate) (struct{}, error) {
			captured = in
			return struct{}{}, nil
		}, nil)
	return tool, func() api.ExperimentCreate { return captured }
}

// DecodeCreateExperiment exposes the decoder used by the create_experiment tool.
func DecodeCreateExperiment(raw json.RawMessage) (api.ExperimentCreate, error) {
	return decodeInput[api.ExperimentCreate](raw)
}
