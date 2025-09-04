package api

import (
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/slug"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Agent struct {
	ID          ulid.ULID `json:"id"`             // Unique identifier for the agent
	Name        string    `json:"name"`           // Name of the agent
	Description string    `json:"description"`    // Brief description of the agent
	Slug        string    `json:"slug,omitempty"` // Slug for reference in URLs
	Created     time.Time `json:"created"`        // Creation timestamp
	Modified    time.Time `json:"modified"`       // Last modification timestamp
}

type AgentList struct {
	Page   *Page    `json:"page"`   // Pagination information
	Agents []*Agent `json:"agents"` // List of agents
}

type AgentListQuery struct {
	PageQuery
}

// Convert the model to the API type
func NewAgent(a *models.Agent) (*Agent, error) {
	return &Agent{
		ID:          a.ID,
		Name:        a.Name,
		Description: a.Description,
		Slug:        a.Slug,
		Created:     a.Created,
		Modified:    a.Modified,
	}, nil
}

func NewAgentList(page *models.AgentPage) (out *AgentList, err error) {
	out = &AgentList{
		Agents: make([]*Agent, 0, len(page.Agents)),
	}

	if out.Page, err = NewPage(page.Page, len(page.Agents)); err != nil {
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
	return &models.Agent{
		BaseModel: models.BaseModel{
			ID:       a.ID,
			Created:  a.Created,
			Modified: a.Modified,
		},
		Name:        a.Name,
		Description: a.Description,
		Slug:        a.Slug,
	}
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
		if verr := slug.Validate(a.Slug); verr != nil {
			err = ValidationError(err, IncorrectField("slug", verr.Error()))
		}
	}

	return err
}
