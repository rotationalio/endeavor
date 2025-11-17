package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/x/slugify"
)

type Tool struct {
	BaseModel
	Name        string
	Slug        string
	Description string
	Type        enum.ToolType
	Status      enum.ToolStatus
}

type ToolPage struct {
	Page
	Tools []*Tool
}

var _ Model = (*Tool)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (t *Tool) Prepare() (created bool, err error) {
	if t.Slug == "" && t.Name != "" {
		t.Slug = slugify.Slugify(t.Name)
	}
	return t.BaseModel.Prepare()
}

func (t *Tool) Scan(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.Name,
		&t.Slug,
		&t.Description,
		&t.Type,
		&t.Status,
		&t.Created,
		&t.Modified,
	)
}

func (t *Tool) Params() []any {
	return []any{
		t.ID,
		t.Name,
		t.Slug,
		t.Description,
		t.Type,
		t.Status,
		t.Created,
		t.Modified,
	}
}

func (t *Tool) UpdateParams() []any {
	return []any{
		t.Name,
		t.Slug,
		t.Description,
		t.Type,
		t.Status,
		t.Modified,
		t.ID,
	}
}
