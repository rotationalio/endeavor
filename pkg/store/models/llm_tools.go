package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/x/slugify"
)

type LLMTool struct {
	BaseModel
	Name        string
	Slug        string
	Description string
	Type        enum.LLMToolType
	Status      enum.LLMToolStatus
	Icon        string
}

type LLMToolPage struct {
	Page
	LLMTools []*LLMTool
}

var _ Model = (*LLMTool)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (t *LLMTool) Prepare() (created bool, err error) {
	if t.Slug == "" && t.Name != "" {
		t.Slug = slugify.Slugify(t.Name)
	}
	return t.BaseModel.Prepare()
}

func (t *LLMTool) Scan(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.Name,
		&t.Slug,
		&t.Description,
		&t.Type,
		&t.Status,
		&t.Icon,
		&t.Created,
		&t.Modified,
	)
}

func (t *LLMTool) Params() []any {
	return []any{
		t.ID,
		t.Name,
		t.Slug,
		t.Description,
		t.Type,
		t.Status,
		t.Icon,
		t.Created,
		t.Modified,
	}
}

func (t *LLMTool) UpdateParams() []any {
	return []any{
		t.Name,
		t.Slug,
		t.Description,
		t.Type,
		t.Status,
		t.Icon,
		t.Modified,
		t.ID,
	}
}
