package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql/driver"
	"encoding/json"
	"hash"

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

//===========================================================================
// Hashing
//===========================================================================

// Returns an SHA256 hash for the [MCPTool] suitable for comparing two
// instances' data.
func (t *MCPTool) Hash() hash.Hash {
	h := sha256.New()
	h.Write(t.HashDataBytes())
	return h
}

// Returns a byte slice of the relevant data for hashing this [MCPTool].
func (t *MCPTool) HashDataBytes() []byte {
	// JSONB fields use [JSONBytesForHash] so spacing and object key order do not
	// affect equality with freshly marshaled JSON from the MCP server.
	var buf bytes.Buffer
	buf.Write(JSONBytesForHash(t.Meta))
	buf.WriteString(t.Description)
	buf.WriteString(t.Name)
	buf.WriteString(t.Title)
	buf.Write(JSONBytesForHash(t.InputSchema))
	buf.Write(JSONBytesForHash(t.OutputSchema))
	if annotations, err := json.Marshal(t.Annotations); err == nil {
		buf.Write(annotations)
	}

	return buf.Bytes()
}

//===========================================================================
// Copies
//===========================================================================

// Returns a deep copy of the [MCPTool]. Does not associate it with its
// [Integration].
func (t *MCPTool) DeepCopy() *MCPTool {
	out := &MCPTool{
		BaseModel:     t.BaseModel,
		IntegrationID: t.IntegrationID,
		Description:   t.Description,
		Name:          t.Name,
		Title:         t.Title,
	}

	if t.Meta != nil {
		out.Meta = append(out.Meta, t.Meta...)
	}

	if t.InputSchema != nil {
		out.InputSchema = append(out.InputSchema, t.InputSchema...)
	}

	if t.OutputSchema != nil {
		out.OutputSchema = append(out.OutputSchema, t.OutputSchema...)
	}

	if t.Annotations != nil {
		out.Annotations = &ToolAnnotations{
			DestructiveHint: t.Annotations.DestructiveHint,
			IdempotentHint:  t.Annotations.IdempotentHint,
			OpenWorldHint:   t.Annotations.OpenWorldHint,
			ReadOnlyHint:    t.Annotations.ReadOnlyHint,
			Title:           t.Annotations.Title,
		}
	}

	return out
}
