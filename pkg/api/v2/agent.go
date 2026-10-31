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

// AgentPatch contains optional replacements for writable agent fields. Null
// fields are treated like omitted fields by JSON decoding.
type AgentPatch struct {
	Name        *string   `json:"name,omitempty" jsonschema:"Replacement agent name."`
	Slug        *string   `json:"slug,omitempty" jsonschema:"Replacement URL slug."`
	Description *string   `json:"description,omitempty" jsonschema:"Replacement description."`
	BAO         *BAOInput `json:"bao,omitempty" jsonschema:"Replacement business-aligned objective."`
}

// Empty reports whether the patch supplies any field replacements.
func (in AgentPatch) Empty() bool {
	return in.Name == nil && in.Slug == nil && in.Description == nil && in.BAO == nil
}

// Patch returns a fresh writable API representation with supplied fields
// replacing the corresponding values from current.
func (in AgentPatch) Patch(current *Agent) (*Agent, error) {
	if current == nil {
		return nil, errors.New("current agent is required")
	}
	out, err := writableAgent(current)
	if err != nil {
		return nil, err
	}
	if in.Name != nil {
		out.Name = *in.Name
	}
	if in.Slug != nil {
		out.Slug = *in.Slug
	}
	if in.Description != nil {
		out.Description = *in.Description
	}
	if in.BAO != nil {
		out.BAO, err = in.BAO.API()
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Put returns a fresh writable API representation, replacing omitted fields
// with their zero values.
func (in AgentPatch) Put(_ *Agent) (*Agent, error) {
	out := &Agent{}
	if in.Name != nil {
		out.Name = *in.Name
	}
	if in.Slug != nil {
		out.Slug = *in.Slug
	}
	if in.Description != nil {
		out.Description = *in.Description
	}
	if in.BAO != nil {
		bao, err := in.BAO.API()
		if err != nil {
			return nil, err
		}
		out.BAO = bao
	}
	return out, nil
}

// writableAgent copies only editable agent fields, omitting identity and
// computed metadata from the source DTO.
func writableAgent(current *Agent) (*Agent, error) {
	out := &Agent{Name: current.Name, Slug: current.Slug, Description: current.Description}
	if current.BAO != nil {
		var input BAOInput
		if len(current.BAO.KPIs) > 0 {
			if err := json.Unmarshal(current.BAO.KPIs, &input.KPIs); err != nil {
				return nil, err
			}
		}
		if current.BAO.EndUsers != nil {
			input.EndUsers = append([]string{}, current.BAO.EndUsers...)
		}
		if len(current.BAO.Sponsor) > 0 {
			var sponsor Sponsor
			if err := json.Unmarshal(current.BAO.Sponsor, &sponsor); err != nil {
				return nil, err
			}
			input.Sponsor = &sponsor
		}
		input.Objectives = current.BAO.Objectives
		bao, err := input.API()
		if err != nil {
			return nil, err
		}
		out.BAO = bao
	}
	return out, nil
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

func (a *Agent) Validate(method string) (err error) {
	a.Normalize()
	err = a.DTO.Validate(method)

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

		if berr := a.BAO.Validate(baoMethod); berr != nil {
			var verrs validation.Errors
			if errors.As(berr, &verrs) {
				err = errors.ValidationError(err, verrs.Prefix("bao")...)
			} else {
				err = validation.Error(err, validation.Incorrect("bao", berr.Error()))
			}
		}
	}

	if a.Usage != nil {
		err = validation.Error(err, validation.ReadOnly("usage"))
	}

	if a.Info != nil {
		err = validation.Error(err, validation.ReadOnly("info"))
	}

	return err
}
