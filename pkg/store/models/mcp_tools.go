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
	// JSON must be compacted for any JSONB fields because Postgres (and
	// possibly other databases) will return JSON stored in a JSONB with extra
	// spaces after the colon separating keys and values and after the comma
	// between the key/value pairs. Fallback is to simply use the JSONB as-is.
	var compactMeta, compactInput, compactOutput *bytes.Buffer
	if err := json.Compact(compactMeta, t.Meta); err != nil {
		compactMeta.Reset()
		compactMeta.Write(t.Meta)
	}
	if err := json.Compact(compactInput, t.InputSchema); err != nil {
		compactInput.Reset()
		compactInput.Write(t.InputSchema)
	}
	if err := json.Compact(compactOutput, t.OutputSchema); err != nil {
		compactOutput.Reset()
		compactOutput.Write(t.OutputSchema)
	}

	// Not including the BaseModel or IntegrationID fields
	var buf *bytes.Buffer
	buf.Write(compactMeta.Bytes())
	buf.Write([]byte(t.Description))
	buf.Write([]byte(t.Name))
	buf.Write([]byte(t.Title))
	buf.Write(compactInput.Bytes())
	buf.Write(compactOutput.Bytes())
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
