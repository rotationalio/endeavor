package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/x/validation"
)

type Agent struct {
	DTO
	Name        string     `json:"name"`                     // Name of the agent
	Slug        string     `json:"slug,omitempty"`           // Slug for reference in URLs
	Description string     `json:"description"`              // Brief description of the agent
	BAO         *BAO       `json:"bao,omitempty,omitzero"`   // Business Aligned Objective (if any)
	Usage       *Usage     `json:"usage,omitempty,omitzero"` // Usage metrics for the agent (readonly)
	Info        *AgentInfo `json:"info,omitempty,omitzero"`  // Counts of tasks, deployed tasks, tokens, and costs (readonly)
}

type AgentInfo struct {
	TaskCount         *int64   `json:"task_count"`          // The total number of tasks managed by the agent
	DeployedTaskCount *int64   `json:"deployed_task_count"` // The number of deployed tasks managed by the agent
	TokenCount        *int64   `json:"token_count"`         // The total number of input and output tokens used by the agent
	TotalCost         *float64 `json:"total_cost"`          // The total cost incurred by the agent
}

type AgentList struct {
	Page   *paging.Page `json:"page"`
	Agents []*Agent     `json:"agents"`
}

type AgentListQuery struct {
	paging.PageQuery
}

//=============================================================================
// Input Types
//=============================================================================

// AgentCreate contains the writable fields accepted when creating an agent.
type AgentCreate struct {
	Name        string    `json:"name" jsonschema:"Name of the agent."`
	Slug        string    `json:"slug,omitempty" jsonschema:"Optional URL slug."`
	Description string    `json:"description" jsonschema:"Short description of the agent."`
	BAO         *BAOInput `json:"bao,omitempty" jsonschema:"Optional business-aligned objective."`
}

// API converts the create request into the API representation.
func (in AgentCreate) API() (*Agent, error) {
	out := &Agent{Name: in.Name, Slug: in.Slug, Description: in.Description}
	if in.BAO != nil {
		bao, err := in.BAO.API()
		if err != nil {
			return nil, err
		}
		out.BAO = bao
	}
	return out, nil
}

// BAOInput contains the writable fields of an agent's business objective.
type BAOInput struct {
	Objectives string   `json:"objectives" jsonschema:"Business-aligned objective."`
	KPIs       []KPI    `json:"kpis,omitempty" jsonschema:"Key performance indicators."`
	EndUsers   []string `json:"end_users,omitempty" jsonschema:"Description of end users or customers."`
	Sponsor    *Sponsor `json:"sponsor,omitempty" jsonschema:"Sponsor or stakeholder."`
}

// API converts the writable objective into the API representation.
func (in *BAOInput) API() (*BAO, error) {
	if in == nil {
		return nil, nil
	}
	kpis, err := json.Marshal(in.KPIs)
	if err != nil {
		return nil, err
	}
	out := &BAO{Objectives: in.Objectives}
	if in.EndUsers != nil {
		out.EndUsers = append([]string{}, in.EndUsers...)
	}
	if in.KPIs != nil {
		out.KPIs = NestedJSON(kpis)
	}
	if in.Sponsor != nil {
		sponsor, err := json.Marshal(in.Sponsor)
		if err != nil {
			return nil, err
		}
		out.Sponsor = NestedJSON(sponsor)
	}
	return out, nil
}

// AgentUpdate contains writable fields for PATCH and PUT requests. JSON null and
// omitted fields both decode to nil: PATCH preserves them, while PUT clears them.
type AgentUpdate struct {
	Name        *string   `json:"name,omitempty" jsonschema:"Replacement agent name."`
	Slug        *string   `json:"slug,omitempty" jsonschema:"Replacement URL slug."`
	Description *string   `json:"description,omitempty" jsonschema:"Replacement description."`
	BAO         *BAOInput `json:"bao,omitempty" jsonschema:"Replacement business-aligned objective."`
}

// Empty reports whether the update supplies any non-nil field replacements.
func (in AgentUpdate) Empty() bool {
	return in.Name == nil && in.Slug == nil && in.Description == nil && in.BAO == nil
}

// Patch replaces only non-nil writable fields on current and returns it.
// Nil [AgentUpdate] fields, identity, and read-only metadata remain unchanged
// on current.
func (in AgentUpdate) Patch(current *Agent) (*Agent, error) {
	if current == nil {
		return nil, errors.New("current agent is required")
	}
	var bao *BAO
	if in.BAO != nil {
		var err error
		if bao, err = in.BAO.API(); err != nil {
			return nil, err
		}
	}
	if in.Name != nil {
		current.Name = *in.Name
	}
	if in.Slug != nil {
		current.Slug = *in.Slug
	}
	if in.Description != nil {
		current.Description = *in.Description
	}
	if in.BAO != nil {
		current.BAO = bao
	}
	return current, nil
}

// Put replaces every writable field on current and returns it. Nil fields
// on [AgentUpdate] become zero values on current, including a nil BAO.
func (in AgentUpdate) Put(current *Agent) (*Agent, error) {
	if current == nil {
		return nil, errors.New("current agent is required")
	}
	bao, err := in.BAO.API()
	if err != nil {
		return nil, err
	}

	current.Name = ""
	if in.Name != nil {
		current.Name = *in.Name
	}
	current.Slug = ""
	if in.Slug != nil {
		current.Slug = *in.Slug
	}
	current.Description = ""
	if in.Description != nil {
		current.Description = *in.Description
	}
	current.BAO = bao
	return current, nil
}

//=============================================================================
// Agent Constructors
//=============================================================================

func NewAgent(a *models.Agent) *Agent {
	if a == nil {
		return nil
	}

	out := &Agent{
		DTO:         DTO{ID: a.ID, Created: a.Created.Time(), Modified: a.Modified.Time()},
		Name:        a.Name,
		Slug:        a.Slug,
		Description: stringValue(a.Description),
		BAO:         NewBAO(a.BAO),
		Usage:       NewUsage(a.Usage),
		Info:        NewAgentInfo(a.Info),
	}

	return out
}

func NewAgentList(agents []*models.Agent, query *paging.PageQuery) *AgentList {
	out := &AgentList{
		Page:   paging.NewPage(query),
		Agents: make([]*Agent, 0, len(agents)),
	}

	for _, a := range agents {
		if a == nil {
			continue
		}
		out.Agents = append(out.Agents, NewAgent(a))
	}

	return out
}

func NewAgentInfo(i *models.AgentInfo) *AgentInfo {
	if i == nil {
		return nil
	}

	out := &AgentInfo{
		TaskCount:         int64Ptr(i.TaskCount),
		DeployedTaskCount: int64Ptr(i.DeployedTaskCount),
		TokenCount:        int64Ptr(i.TokenCount),
		TotalCost:         float64Ptr(i.TotalCost),
	}

	return out
}

func (a *Agent) URL(deleted bool) string {
	switch {
	case deleted && !a.ID.IsZero():
		return "/v2/agents/" + a.ID.String()
	case a.Slug != "":
		return "/v2/agents/" + a.Slug
	case !a.ID.IsZero():
		return "/v2/agents/" + a.ID.String()
	default:
		return "#undef"
	}
}

//=============================================================================
// Agent Conversions
//=============================================================================

func (a *Agent) Normalize() {
	if a == nil {
		return
	}

	a.Name = strings.TrimSpace(a.Name)
	a.Description = strings.TrimSpace(a.Description)

	if a.Slug != "" {
		a.Slug = strings.TrimSpace(a.Slug)
	}
}

func (a *Agent) Model() (*models.Agent, error) {
	if a == nil {
		return nil, nil
	}

	a.Normalize()

	out := &models.Agent{
		BaseModel:   tidal.BaseModel{ID: a.ID, Created: fields.Time(a.Created), Modified: fields.Time(a.Modified)},
		Name:        a.Name,
		Slug:        a.Slug,
		Description: nullString(a.Description),
	}

	if a.BAO != nil {
		bao, err := a.BAO.Model()
		if err != nil {
			return nil, err
		}
		out.BAO = bao
	}

	return out, nil
}

//=============================================================================
// Agent Validation
//=============================================================================

func (a *Agent) Validate(method string) error {
	return a.validate(method, true)
}

// ValidateUpdate validates a loaded agent after applying an AgentUpdate. Read-only
// fields are server-owned here; AgentUpdate cannot supply or modify them.
func (a *Agent) ValidateUpdate(method string) error {
	return a.validate(method, false)
}

func (a *Agent) validate(method string, checkReadOnly bool) (err error) {
	a.Normalize()
	if checkReadOnly {
		err = a.DTO.Validate(method)
	}

	if a.Name == "" {
		err = validation.Error(err, validation.Missing("name"))
	}

	if a.Slug != "" {
		if verr := slugify.Validate(a.Slug); verr != nil {
			err = validation.Error(err, validation.Incorrect("slug", verr.Error()))
		}
	}

	if a.Description == "" {
		err = validation.Error(err, validation.Missing("description"))
	}

	if a.BAO != nil {
		// Treat the BAO as a create operation if it didn't previously exist on the agent.
		baoMethod := method
		if method != http.MethodPost && a.BAO.ID.IsZero() {
			baoMethod = http.MethodPost
		}

		bao := a.BAO
		if !checkReadOnly {
			// Exclude server-owned metadata only from the validation view.
			bao.Normalize()
			copy := *bao
			copy.DTO = DTO{}
			bao = &copy
		}
		if berr := bao.Validate(baoMethod); berr != nil {
			var verrs validation.Errors
			if errors.As(berr, &verrs) {
				err = errors.ValidationError(err, verrs.Prefix("bao")...)
			} else {
				err = validation.Error(err, validation.Incorrect("bao", berr.Error()))
			}
		}
	}

	if checkReadOnly && a.Usage != nil {
		err = validation.Error(err, validation.ReadOnly("usage"))
	}

	if checkReadOnly && a.Info != nil {
		err = validation.Error(err, validation.ReadOnly("info"))
	}

	return err
}
