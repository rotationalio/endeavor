package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"hash"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

type MCPTool struct {
	tidal.BaseModel
	IntegrationID ulid.ULID
	Meta          fields.NullJSONB
	Description   sql.NullString
	Name          string
	Title         string
	InputSchema   ulid.NullULID
	OutputSchema  ulid.NullULID
	Annotations   *ToolAnnotations

	// Associations
	Integration *Integration // The integration the tool belongs to
}

type ToolAnnotation struct {
	DestructiveHint bool
	IdempotentHint  bool
	OpenWorldHint   bool
	ReadOnlyHint    bool
	Title           string
}

type ToolAnnotations []*ToolAnnotation

var _ tidal.Model = (*MCPTool)(nil)

//===========================================================================
// Database Methods
//===========================================================================

var mcpToolFields = [11]string{
	"id",
	"integration_id",
	"meta",
	"description",
	"name",
	"title",
	"input_schema",
	"output_schema",
	"annotations",
	"created",
	"modified",
}

func (t *MCPTool) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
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

func (t *MCPTool) Fields(_ tidal.Operation) []string {
	return mcpToolFields[:]
}

func (t *MCPTool) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "meta", Value: t.Meta},
			{Name: "description", Value: t.Description},
			{Name: "name", Value: t.Name},
			{Name: "title", Value: t.Title},
			{Name: "input_schema", Value: t.InputSchema},
			{Name: "output_schema", Value: t.OutputSchema},
			{Name: "annotations", Value: t.Annotations},
			{Name: "modified", Value: t.Modified},
			{Name: "id", Value: t.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: t.ID},
			{Name: "integration_id", Value: t.IntegrationID},
			{Name: "meta", Value: t.Meta},
			{Name: "description", Value: t.Description},
			{Name: "name", Value: t.Name},
			{Name: "title", Value: t.Title},
			{Name: "input_schema", Value: t.InputSchema},
			{Name: "output_schema", Value: t.OutputSchema},
			{Name: "annotations", Value: t.Annotations},
			{Name: "created", Value: t.Created},
			{Name: "modified", Value: t.Modified},
		}
	}
}

func (a *ToolAnnotations) Scan(src any) error {
	var j fields.JSONB
	if err := j.Scan(src); err != nil {
		return err
	}
	return j.UnmarshalTo(a)
}

func (a ToolAnnotations) Value() (driver.Value, error) {
	var j fields.JSONB
	if err := j.MarshalFrom(a); err != nil {
		return nil, err
	}
	return j.Value()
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
	var buf bytes.Buffer
	if t.Meta.Valid {
		buf.Write(t.Meta.JSONB.Normalize())
	}
	if t.Description.Valid {
		buf.WriteString(t.Description.String)
	}
	buf.WriteString(t.Name)
	buf.WriteString(t.Title)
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
		InputSchema:   t.InputSchema,
		OutputSchema:  t.OutputSchema,
	}

	if t.Meta.Valid {
		out.Meta = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), t.Meta.JSONB...),
		}
	}

	if t.Annotations != nil {
		annotations := make(ToolAnnotations, 0, len(*t.Annotations))
		for _, annotation := range *t.Annotations {
			if annotation != nil {
				cp := *annotation
				annotations = append(annotations, &cp)
			}
		}
		out.Annotations = &annotations
	}

	return out
}
