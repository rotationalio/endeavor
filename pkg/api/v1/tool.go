package api

import (
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Tool struct {
	ID          ulid.ULID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Type        string    `json:"type"`   // TODO: Replace with enum after PR with enum tool type is merged
	Status      string    `json:"status"` // TODO: Replace with enum after PR with enum tool status is merged
	Created     time.Time `json:"created"`
	Modified    time.Time `json:"modified"`
}

type ToolList struct {
	Page  *Page   `json:"page"`
	Tools []*Tool `json:"tools"`
}

type ToolListQuery struct {
	PageQuery
}

// Convert the model to the API type
// TODO: Use the tool db model once it is merged into main
func NewTool(t *Tool) (out *Tool, err error) {
	out = &Tool{
		ID:          t.ID,
		Name:        t.Name,
		Description: t.Description,
		Type:        t.Type,
		Status:      t.Status,
		Created:     t.Created,
		Modified:    t.Modified,
	}
	return out, nil
}

func NewToolList(page *models.ToolPage) (out *ToolList, err error) {
	out = &ToolList{
		Tools: make([]*Tool, 0, len(page.Tools)),
	}

	if out.Page, err = NewPage(page.Page, len(page.Tools)); err != nil {
		return nil, err
	}

	for _, t := range page.Tools {
		var tool *Tool
		if tool, err = NewTool(t); err != nil {
			return nil, err
		}
		out.Tools = append(out.Tools, tool)
	}
	return out, nil
}

// Convert the API type to the database model
func (t *Tool) ToModel() *models.Tool {
	out := &models.Tool{
		BaseModel: models.BaseModel{
			ID:       t.ID,
			Created:  t.Created,
			Modified: t.Modified,
		},
		Name:        t.Name,
		Description: t.Description,
		Type:        t.Type,
		Status:      t.Status,
	}
	return out
}

// TODO: Confirm if tool description is required
func (t *Tool) Validate(create bool) (err error) {
	if create && !t.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	t.Type = strings.TrimSpace(t.Type)
	if t.Type == "" {
		err = ValidationError(err, MissingField("type"))
	}
	return err
}
