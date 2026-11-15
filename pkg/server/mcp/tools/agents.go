package tools

import (
	"context"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// UpdateAgentInput identifies an agent and supplies its field replacements.
type UpdateAgentInput struct {
	Identifier string          `json:"identifier" jsonschema:"Agent ULID or slug."`
	Agent      api.AgentUpdate `json:"agent" jsonschema:"Writable fields to replace."`
}

// GetAgentInput identifies the agent to retrieve.
type GetAgentInput struct {
	Identifier string `json:"identifier" jsonschema:"Agent ULID or slug."`
}

// ListAgentsInput lists agents with optional filters.
type ListAgentsInput struct {
	Name     string `json:"name,omitempty" jsonschema:"Filter by exact agent name."`
	PageSize int    `json:"page_size,omitempty" jsonschema:"Maximum number of agents to return."`
	Offset   int    `json:"offset,omitempty" jsonschema:"Number of agents to skip."`
	Compact  bool   `json:"compact,omitempty" jsonschema:"Return only the basic agent fields."`
}

// AgentSummary is the compact agent projection returned by list_agents.
type AgentSummary struct {
	ID          ulid.ULID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
}

// AgentResults keeps full and compact list results in the same envelope.
type AgentResults[T any] struct {
	Page   *paging.Page `json:"page"`
	Agents []T          `json:"agents"`
}

// CreateAgentTool registers the API-backed agent create operation.
func CreateAgentTool(st *store.Store) Tool {
	return typedTool(CreateAgentToolName, "Create an agent.",
		Behavior{ReadOnly: false, Destructive: false, Idempotent: false},
		func(ctx context.Context, in api.AgentCreate) (*api.Agent, error) {
			out, err := operations.CreateAgent(ctx, st, in)
			return out, safeOperationError("invalid create_agent arguments", err)
		},
		nil,
	)
}

// GetAgentTool registers single-agent retrieval by ULID or slug.
func GetAgentTool(st *store.Store) Tool {
	return typedTool(GetAgentToolName, "Get one agent by ULID or slug.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in GetAgentInput) (*api.Agent, error) {
			if in.Identifier == "" {
				return nil, NewToolError("identifier is required", nil).WithOutcome(OutcomeInvalidArgs)
			}
			out, err := operations.RetrieveAgent(ctx, st, in.Identifier)
			return out, safeOperationError("unable to retrieve agent", err)
		},
		nil,
	)
}

// ListAgentsTool registers agent listing with filtering and pagination.
func ListAgentsTool(st *store.Store) Tool {
	return typedTool(ListAgentsToolName, "List agents, optionally filtered by name.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in ListAgentsInput) (any, error) {
			// List agents with pagination and filtering
			query := paging.PageQuery{PageSize: in.PageSize, Offset: in.Offset}
			filters := query.Filter("-created")
			if in.Name != "" {
				filters.And("name", filter.Eq, in.Name)
			}
			agents, err := operations.ListAgents(ctx, st, filters)
			if err != nil {
				return nil, safeOperationError("unable to list agents", err)
			}
			page := paging.NewPage(&query)
			if in.Compact {
				out := make([]AgentSummary, 0, len(agents))
				for _, agent := range agents {
					out = append(out, summary(agent))
				}
				return AgentResults[AgentSummary]{Page: page, Agents: out}, nil
			}
			return &api.AgentList{Page: page, Agents: agents}, nil
		},
		nil,
	)
}

// UpdateAgentTool registers the PATCH-style agent update operation.
func UpdateAgentTool(st *store.Store) Tool {
	return typedTool(UpdateAgentToolName, "Replace supplied agent fields; omitted fields are unchanged.",
		Behavior{ReadOnly: false, Destructive: true, Idempotent: false},
		func(ctx context.Context, in UpdateAgentInput) (*api.Agent, error) {
			out, err := operations.PatchAgent(ctx, st, in.Identifier, in.Agent)
			return out, safeOperationError("invalid update_agent arguments", err)
		},
		nil,
	)
}

// summary constructs a summary from an agent.
func summary(agent *api.Agent) AgentSummary {
	return AgentSummary{ID: agent.ID, Name: agent.Name, Slug: agent.Slug, Description: agent.Description}
}
