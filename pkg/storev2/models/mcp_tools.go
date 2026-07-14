package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"hash"
	"strings"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

type MCPTool struct {
	tidal.BaseModel
	IntegrationID  ulid.ULID
	Meta           fields.NullJSONB
	Description    sql.NullString
	Name           string
	Title          string
	InputSchemaID  ulid.NullULID
	OutputSchemaID ulid.NullULID
	Annotations    *ToolAnnotations

	// Associations
	Integration  *Integration // The integration the tool belongs to
	InputSchema  *Schema      // The input schema referenced by the tool
	OutputSchema *Schema      // The output schema referenced by the tool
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
		&t.InputSchemaID,
		&t.OutputSchemaID,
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
			{Name: "input_schema", Value: t.InputSchemaID},
			{Name: "output_schema", Value: t.OutputSchemaID},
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
			{Name: "input_schema", Value: t.InputSchemaID},
			{Name: "output_schema", Value: t.OutputSchemaID},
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

// Returns a deep copy of the [MCPTool] without in-memory associations.
func (t *MCPTool) DeepCopy() *MCPTool {
	out := &MCPTool{
		BaseModel:      t.BaseModel,
		IntegrationID:  t.IntegrationID,
		Description:    t.Description,
		Name:           t.Name,
		Title:          t.Title,
		InputSchemaID:  t.InputSchemaID,
		OutputSchemaID: t.OutputSchemaID,
	}

	if t.Meta.Valid {
		out.Meta = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), t.Meta.JSONB...),
		}
	}

	if t.Annotations != nil {
		annotations := make(ToolAnnotations, len(*t.Annotations))
		for i, annotation := range *t.Annotations {
			if annotation != nil {
				cp := *annotation
				annotations[i] = &cp
			}
		}
		out.Annotations = &annotations
	}

	return out
}

//=============================================================================
// Equality
//=============================================================================

// Compare provides a stable total ordering over all ToolAnnotation fields.
func (a *ToolAnnotation) Compare(other *ToolAnnotation) int {
	if a == nil || other == nil {
		if a == other {
			return 0
		}
		if a == nil {
			return -1
		}
		return 1
	}
	if c := strings.Compare(a.Title, other.Title); c != 0 {
		return c
	}
	if c := CompareBool(a.ReadOnlyHint, other.ReadOnlyHint); c != 0 {
		return c
	}
	if c := CompareBool(a.DestructiveHint, other.DestructiveHint); c != 0 {
		return c
	}
	if c := CompareBool(a.IdempotentHint, other.IdempotentHint); c != 0 {
		return c
	}
	return CompareBool(a.OpenWorldHint, other.OpenWorldHint)
}

// Equal reports whether two ToolAnnotation values are field-for-field identical.
func (a *ToolAnnotation) Equal(other *ToolAnnotation) bool {
	if a == nil || other == nil {
		return a == other
	}
	return a.Title == other.Title &&
		a.ReadOnlyHint == other.ReadOnlyHint &&
		a.DestructiveHint == other.DestructiveHint &&
		a.IdempotentHint == other.IdempotentHint &&
		a.OpenWorldHint == other.OpenWorldHint
}

// Compare provides a stable lexicographic total ordering over annotations.
func (a *ToolAnnotations) Compare(other *ToolAnnotations) int {
	if a == nil || other == nil {
		if a == other {
			return 0
		}
		if a == nil {
			return -1
		}
		return 1
	}
	limit := min(len(*other), len(*a))
	for i := range limit {
		if c := (*a)[i].Compare((*other)[i]); c != 0 {
			return c
		}
	}
	return CompareInt64(int64(len(*a)), int64(len(*other)))
}

// Equal reports whether two ToolAnnotations slices are element-for-element
// identical (order-sensitive).
func (a *ToolAnnotations) Equal(other *ToolAnnotations) bool {
	if a == nil || other == nil {
		return a == other
	}
	if len(*a) != len(*other) {
		return false
	}
	for i := range *a {
		if !(*a)[i].Equal((*other)[i]) {
			return false
		}
	}
	return true
}

// Compare provides a stable total ordering over all persisted MCPTool fields.
func (t *MCPTool) Compare(other *MCPTool) int {
	if t == nil || other == nil {
		if t == other {
			return 0
		}
		if t == nil {
			return -1
		}
		return 1
	}
	if c := t.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := t.IntegrationID.Compare(other.IntegrationID); c != 0 {
		return c
	}
	if c := CompareNullJSONB(t.Meta, other.Meta); c != 0 {
		return c
	}
	if c := CompareNullString(t.Description, other.Description); c != 0 {
		return c
	}
	if c := strings.Compare(t.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(t.Title, other.Title); c != 0 {
		return c
	}
	if c := CompareNullULID(t.InputSchemaID, other.InputSchemaID); c != 0 {
		return c
	}
	if c := CompareNullULID(t.OutputSchemaID, other.OutputSchemaID); c != 0 {
		return c
	}
	if c := t.Annotations.Compare(other.Annotations); c != 0 {
		return c
	}
	if c := t.Created.Compare(other.Created); c != 0 {
		return c
	}
	return t.Modified.Compare(other.Modified)
}

// Equal reports whether two MCPTool values are field-for-field identical,
// excluding in-memory association fields.
func (t *MCPTool) Equal(other *MCPTool) bool {
	if t == nil || other == nil {
		return t == other
	}
	return t.BaseModel.Equal(other.BaseModel) &&
		t.IntegrationID == other.IntegrationID &&
		t.Description == other.Description &&
		t.Name == other.Name &&
		t.Title == other.Title &&
		CompareNullULID(t.InputSchemaID, other.InputSchemaID) == 0 &&
		CompareNullULID(t.OutputSchemaID, other.OutputSchemaID) == 0 &&
		t.Meta.Equal(other.Meta) &&
		t.Annotations.Equal(other.Annotations)
}
