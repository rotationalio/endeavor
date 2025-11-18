package api

import (
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type LLMTool struct {
	ID          ulid.ULID          `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Type        enum.LLMToolType   `json:"type"`
	Status      enum.LLMToolStatus `json:"status"`
	Icon        string             `json:"icon,omitempty"`
	Created     time.Time          `json:"created"`
	Modified    time.Time          `json:"modified"`
}

type LLMToolList struct {
	Page     *Page      `json:"page"`
	LLMTools []*LLMTool `json:"llm_tools"`
}

type LLMToolListQuery struct {
	PageQuery
}

// Convert the model to the API type
func NewLLMTool(t *models.LLMTool) (out *LLMTool, err error) {
	out = &LLMTool{
		ID:          t.ID,
		Name:        t.Name,
		Description: t.Description,
		Type:        t.Type,
		Status:      t.Status,
		Icon:        t.Icon,
		Created:     t.Created,
		Modified:    t.Modified,
	}
	return out, nil
}

func NewToolList(page *models.LLMToolPage) (out *LLMToolList, err error) {
	out = &LLMToolList{
		LLMTools: make([]*LLMTool, 0, len(page.LLMTools)),
	}

	if out.Page, err = NewPage(page.Page, len(page.LLMTools)); err != nil {
		return nil, err
	}

	for _, t := range page.LLMTools {
		var tool *LLMTool
		if tool, err = NewLLMTool(t); err != nil {
			return nil, err
		}
		out.LLMTools = append(out.LLMTools, tool)
	}
	return out, nil
}

// Convert the API type to the database model
func (t *LLMTool) ToModel() *models.LLMTool {
	out := &models.LLMTool{
		BaseModel: models.BaseModel{
			ID:       t.ID,
			Created:  t.Created,
			Modified: t.Modified,
		},
		Name:        t.Name,
		Description: t.Description,
		Type:        t.Type,
		Status:      t.Status,
		Icon:        t.Icon,
	}
	return out
}

func (t *LLMTool) Validate(create bool) (err error) {
	if create && !t.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	t.Type = enum.LLMToolTypeUnknown
	if _, verr := enum.ParseLLMToolType(t.Type); verr != nil {
		err = ValidationError(err, IncorrectField("type", verr.Error()))
	}

	if _, verr := enum.ParseLLMToolStatus(t.Status); verr != nil {
		err = ValidationError(err, IncorrectField("status", verr.Error()))
	}

	return err
}
