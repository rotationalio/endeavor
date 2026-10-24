package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Builds the registry for platform-level tools.
func PlatformTools(st *store.Store) Registry {
	return Registry{CreateAgentTool(st)}
}

// Holds the arguments accepted when creating an agent.
type CreateAgentInput struct {
	Name        string               `json:"name" jsonschema:"Name of the agent."`
	Slug        string               `json:"slug,omitempty" jsonschema:"Optional URL slug; generated from the name when omitted."`
	Description string               `json:"description" jsonschema:"Short description of the agent."`
	BAO         *CreateAgentBAOInput `json:"bao,omitempty" jsonschema:"Optional business-aligned objective."`
}

// Strictly decodes one JSON object and rejects unknown fields or trailing data.
func (input *CreateAgentInput) Decode(raw json.RawMessage) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		return NewToolError("invalid create_agent arguments", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return NewToolError("create_agent arguments must contain one JSON object", errors.New("trailing JSON data"))
	}
	return nil
}

// Normalizes and validates through the API model before converting to the store
// model.
func (input CreateAgentInput) Model() (*models.Agent, error) {
	var bao *api.BAO
	if input.BAO != nil {
		var err error
		bao, err = input.BAO.Model()
		if err != nil {
			return nil, errors.Fmt("convert create_agent BAO: %w", err)
		}
	}

	apiAgent := &api.Agent{
		Name:        input.Name,
		Slug:        input.Slug,
		Description: input.Description,
		BAO:         bao,
	}
	apiAgent.Normalize()

	if err := apiAgent.Validate(http.MethodPost); err != nil {
		return nil, NewToolError("invalid create_agent arguments", err)
	}

	agent, err := apiAgent.Model()
	if err != nil {
		return nil, errors.Fmt("convert create_agent API model to store model: %w", err)
	}
	return agent, nil
}

// Holds the editable business-aligned objective submitted during agent creation.
type CreateAgentBAOInput struct {
	Objectives string       `json:"objectives" jsonschema:"Business-aligned objective."`
	KPIs       []api.KPI    `json:"kpis,omitempty" jsonschema:"Key performance indicators."`
	EndUsers   []string     `json:"end_users,omitempty" jsonschema:"Description of the end users or customers."`
	Sponsor    *api.Sponsor `json:"sponsor,omitempty" jsonschema:"Sponsor or stakeholder for this objective."`
}

// Converts the input objective and nested values to the API representation.
func (input *CreateAgentBAOInput) Model() (*api.BAO, error) {
	if input == nil {
		return nil, nil
	}

	bao := &api.BAO{Objectives: input.Objectives, EndUsers: input.EndUsers}
	if input.KPIs != nil {
		encoded, err := json.Marshal(input.KPIs)
		if err != nil {
			return nil, errors.Fmt("encode BAO KPIs: %w", err)
		}
		bao.KPIs = api.NestedJSON(encoded)
	}
	if input.Sponsor != nil {
		encoded, err := json.Marshal(input.Sponsor)
		if err != nil {
			return nil, errors.Fmt("encode BAO sponsor: %w", err)
		}
		bao.Sponsor = api.NestedJSON(encoded)
	}
	return bao, nil
}

// JSON schema for the CreateAgentInput type.
var createAgentSchema = inferInputSchemaOrPanic[CreateAgentInput]()

// Holds the agent-specific fields returned after creation.
type CreateAgentOutput struct {
	ToolOutput
	ID   ulid.ULID `json:"id"`
	Slug string    `json:"slug"`
}

// Builds the writable platform tool that creates an agent.
func CreateAgentTool(st *store.Store) Tool {
	return Tool{
		Name:        CreateAgentToolName,
		Description: "Create an agent in the caller's authorized workspace.",
		InputSchema: append(json.RawMessage(nil), createAgentSchema...),
		Writes:      true,
		Handler: func(ctx context.Context, raw json.RawMessage) (json.RawMessage, error) {
			var input CreateAgentInput
			if err := input.Decode(raw); err != nil {
				return nil, err
			}
			agent, err := input.Model()
			if err != nil {
				return nil, err
			}
			if err := st.CreateAgent(ctx, agent); err != nil {
				return nil, errors.Fmt("create agent: %w", err)
			}
			output := CreateAgentOutput{
				ToolOutput: ToolOutput{RecommendedContext: "/mcp/agent"},
				ID:         agent.ID,
				Slug:       agent.Slug,
			}
			encoded, err := json.Marshal(output)
			if err != nil {
				return nil, errors.Fmt("encode create_agent result: %w", err)
			}
			return encoded, nil
		},
	}
}
