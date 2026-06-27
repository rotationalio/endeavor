package api

import (
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

type Agent struct {
	ID          ulid.ULID  `json:"id"`                      // Unique identifier for the agent
	Name        string     `json:"name"`                    // Name of the agent
	Slug        string     `json:"slug,omitempty"`          // Slug for reference in URLs
	Description string     `json:"description"`             // Brief description of the agent
	BAOID       ulid.ULID  `json:"bao_id,omitempty"`        // The ID of the business aligned objective (if any)
	UsageID     ulid.ULID  `json:"usage_id,omitempty"`      // The ID of the cached usage aggregate for this agent
	BAO         *BAO       `json:"bao,omitempty,omitzero"`  // Business Aligned Objective (if any)
	Info        *AgentInfo `json:"info,omitempty,omitzero"` // Counts of tasks, deployed tasks, tokens, and costs
	Created     time.Time  `json:"created"`                 // Creation timestamp
	Modified    time.Time  `json:"modified"`                // Last modification timestamp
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
// Agent Constructors
//=============================================================================

func NewAgent(a *models.Agent) *Agent {
	if a == nil {
		return nil
	}

	out := &Agent{
		ID:          a.ID,
		Name:        a.Name,
		Slug:        a.Slug,
		Description: stringValue(a.Description),
		BAO:         NewBAO(a.BAO),
		Info:        NewAgentInfo(a.Info),
		BAOID:       ulidValue(a.BAOID),
		UsageID:     ulidValue(a.UsageID),
		Created:     a.Created.Time(),
		Modified:    a.Modified.Time(),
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
		BAOID:       nullULID(a.BAOID),
		UsageID:     nullULID(a.UsageID),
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

func (a *Agent) Validate(create bool) (err error) {
	a.Normalize()

	if create && !a.ID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("id"))
	}

	if !create && a.ID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("id"))
	}

	if !a.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}

	if !a.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}

	if !a.UsageID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("usage_id"))
	}

	if a.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}

	if a.Slug != "" {
		if verr := slugify.Validate(a.Slug); verr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("slug", verr.Error()))
		}
	}

	if a.Description == "" {
		err = errors.ValidationError(err, errors.MissingField("description"))
	}

	if a.BAO != nil {
		baoCreate := create || a.BAO.ID.IsZero()
		if berr := a.BAO.Validate(baoCreate); berr != nil {
			var verrs errors.ValidationErrors
			if errors.As(berr, &verrs) {
				err = errors.ValidationError(err, verrs.Prefix("bao")...)
			} else {
				err = errors.ValidationError(err, errors.IncorrectField("bao", berr.Error()))
			}
		}
	}

	return err
}
