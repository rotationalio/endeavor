package api

import (
	"time"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Workflow struct {
	ID          ulid.ULID `json:"id,omitempty"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Created     time.Time `json:"created,omitempty"`
	Modified    time.Time `json:"modified,omitempty"`
}

type WorkflowList struct {
	Page      *Page       `json:"page"`
	Workflows []*Workflow `json:"workflows"`
}

type WorkflowListQuery struct {
	PageQuery
}

// Convert the model to the API type
func NewWorkflow(w *models.Workflow) (*Workflow, error) {
	return &Workflow{
		ID:          w.ID,
		Name:        w.Name,
		Description: w.Description,
		Created:     w.Created,
		Modified:    w.Modified,
	}, nil
}

func NewWorkflowList(page *models.WorkflowPage) (*WorkflowList, error) {
	workflowList := &WorkflowList{
		Workflows: make([]*Workflow, len(page.Workflows)),
	}

	for i, w := range page.Workflows {
		var err error
		if workflowList.Workflows[i], err = NewWorkflow(w); err != nil {
			return nil, err
		}
	}

	return workflowList, nil
}

// Convert the API type to the database model
func (w *Workflow) ToModel() *models.Workflow {
	return &models.Workflow{
		BaseModel: models.BaseModel{
			ID:       w.ID,
			Created:  w.Created,
			Modified: w.Modified,
		},
		Name:        w.Name,
		Description: w.Description,
	}
}

func (w *Workflow) Validate(create bool) (err error) {
	if create && !w.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if w.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	if w.Description == "" {
		err = ValidationError(err, MissingField("description"))
	}

	return err
}
