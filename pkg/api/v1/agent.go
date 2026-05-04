package api

import (
	"errors"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

type Agent struct {
	ID          ulid.ULID    `json:"id"`               // Unique identifier for the agent
	Name        string       `json:"name"`             // Name of the agent
	Description string       `json:"description"`      // Brief description of the agent
	Slug        string       `json:"slug,omitempty"`   // Slug for reference in URLs
	BAO         *BAO         `json:"bao,omitempty"`    // Business Aligned Objective (if any)
	AgentCounts *AgentCounts `json:"counts,omitempty"` // Counts of tasks, deployed tasks, tokens, and costs
	Created     time.Time    `json:"created"`          // Creation timestamp
	Modified    time.Time    `json:"modified"`         // Last modification timestamp
}

type AgentCounts struct {
	TotalTasks    int64   `json:"total_tasks"`    // The total number of tasks managed by the agent
	DeployedTasks int64   `json:"deployed_tasks"` // The number of tasks that are currently deployed
	TokenCount    int64   `json:"token_count"`    // The number of input and output tokens used by the agent for a 1 month period
	Cost          float64 `json:"cost"`           // The total cost incurred by the agent for a 1 month period
}

type AgentList struct {
	Page   *paging.Page `json:"page"`   // Pagination information
	Agents []*Agent     `json:"agents"` // List of agents
}

type AgentListQuery struct {
	paging.PageQuery
}

// Convert the model to the API type
func NewAgent(a *models.Agent) (out *Agent, err error) {
	out = &Agent{
		ID:          a.ID,
		Name:        a.Name,
		Description: a.Description,
		Slug:        a.Slug,
		AgentCounts: &AgentCounts{
			TotalTasks:    a.CountTasks(),
			DeployedTasks: a.CountDeployedTasks(),
			TokenCount:    a.CountTokens(),
			Cost:          a.CountCosts(),
		},
		Created:  a.Created,
		Modified: a.Modified,
	}

	if a.BAOID.Valid {
		var bao *models.BAO
		if bao, _ = a.BAO(); bao != nil {
			if out.BAO, err = NewBAO(bao); err != nil {
				return nil, err
			}
		}
	}

	return out, nil
}

func NewAgentList(page *models.AgentPage) (out *AgentList, err error) {
	out = &AgentList{
		Agents: make([]*Agent, 0, len(page.Agents)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Agents)); err != nil {
		return nil, err
	}

	for _, a := range page.Agents {
		var agent *Agent
		if agent, err = NewAgent(a); err != nil {
			return nil, err
		}
		out.Agents = append(out.Agents, agent)
	}

	return out, nil
}

// Convert the API type to the database model
func (a *Agent) ToModel() *models.Agent {
	out := &models.Agent{
		BaseModel: models.BaseModel{
			ID:       a.ID,
			Created:  a.Created,
			Modified: a.Modified,
		},
		Name:        a.Name,
		Description: a.Description,
		Slug:        a.Slug,
	}

	if a.BAO != nil {
		if bao, _ := a.BAO.ToModel(); bao != nil {
			out.SetBAO(bao)
		}
	}

	return out
}

func (a *Agent) Validate(create bool) (err error) {
	if create && !a.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	a.Name = strings.TrimSpace(a.Name)
	if a.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	a.Description = strings.TrimSpace(a.Description)
	if a.Description == "" {
		err = ValidationError(err, MissingField("description"))
	}

	// Validate the slug if provided, otherwise it will be auto-generated
	a.Slug = strings.TrimSpace(a.Slug)
	if a.Slug != "" {
		if verr := slugify.Validate(a.Slug); verr != nil {
			err = ValidationError(err, IncorrectField("slug", verr.Error()))
		}
	}

	// Validate the BAO if provided
	if a.BAO != nil {
		if verr := a.BAO.Validate(); verr != nil {
			var errs ValidationErrors
			if errors.As(verr, &errs) {
				err = ValidationError(err, errs.Prefix("bao")...)
			} else {
				err = ValidationError(err, IncorrectField("bao", verr.Error()))
			}
		}
	}

	return err
}
