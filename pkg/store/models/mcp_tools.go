package models

import (
	"database/sql/driver"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

type MCPTool struct {
	BaseModel
	IntegrationID ulid.ULID
	Meta          JSONB
	Description   string
	Name          string
	Title         string
	InputSchema   JSONB
	OutputSchema  JSONB
	Annotations   *ToolAnnotations
	integration   *Integration
}

type ToolAnnotations struct {
	DestructiveHint bool
	IdempotentHint  bool
	OpenWorldHint   bool
	ReadOnlyHint    bool
	Title           string
}

type MCPToolPage struct {
	Page
	Tools []*MCPTool
}

var _ Model = (*MCPTool)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (a *ToolAnnotations) Scan(src any) error {
	var j JSONB
	if err := j.Scan(src); err != nil {
		return err
	}

	return j.UnmarshalTo(a)
}

func (a ToolAnnotations) Value() (driver.Value, error) {
	var j JSONB
	if err := j.MarshalFrom(a); err != nil {
		return nil, err
	}
	return j.Value()
}

func (t *MCPTool) Scan(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.IntegrationID,
		&t.Meta,
		&t.Description,
		&t.Name,
		&t.Title,
		&t.InputSchema,
		&t.OutputSchema,
		&t.Annotations,
		&t.Created,
		&t.Modified,
	)
}

func (t *MCPTool) Params() []any {
	return []any{
		t.ID,
		t.IntegrationID,
		t.Meta,
		t.Description,
		t.Name,
		t.Title,
		t.InputSchema,
		t.OutputSchema,
		t.Annotations,
		t.Created,
		t.Modified,
	}
}

func (t *MCPTool) UpdateParams() []any {
	return []any{
		t.Meta,
		t.Description,
		t.Name,
		t.Title,
		t.InputSchema,
		t.OutputSchema,
		t.Annotations,
		t.Modified,
		t.ID,
	}
}

//===========================================================================
// Associations
//===========================================================================

func (t *MCPTool) SetIntegration(integration *Integration) {
	t.IntegrationID = integration.ID
}

func (t *MCPTool) Integration() (*Integration, error) {
	if t.IntegrationID.IsZero() {
		return nil, errors.ErrMissingAssociation
	}
	return t.integration, nil
}
