package models

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
)

//=============================================================================
// TestCase
//=============================================================================

// TestCase is one persisted test case row.
type TestCase struct {
	tidal.BaseModel
	Title         string
	Description   sql.NullString
	GoldenExample ulid.NullULID
	Prompt        fields.NullJSONB
	GeneratedBy   fields.NullJSONB

	// Associations may or may not be present, caller should check and verify.
	Versions []*TestCaseVersion // Will only contain the version ID and version number
	Latest   *TestCaseVersion   // Will be complete if available
}

var (
	_ tidal.Model     = (*TestCase)(nil)
	_ tidal.Validator = (*TestCase)(nil)
)

var testCaseFields = [8]string{
	"id",
	"title",
	"description",
	"golden_example",
	"prompt",
	"generated_by",
	"created",
	"modified",
}

func (t *TestCase) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.Title,
		&t.Description,
		&t.GoldenExample,
		&t.Prompt,
		&t.GeneratedBy,
		&t.Created,
		&t.Modified,
	)
}

func (t *TestCase) Fields(_ tidal.Operation) []string {
	return testCaseFields[:]
}

func (t *TestCase) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "title", Value: t.Title},
			{Name: "description", Value: t.Description},
			{Name: "golden_example", Value: t.GoldenExample},
			{Name: "modified", Value: t.Modified},
			{Name: "id", Value: t.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: t.ID},
			{Name: "title", Value: t.Title},
			{Name: "description", Value: t.Description},
			{Name: "golden_example", Value: t.GoldenExample},
			{Name: "prompt", Value: t.Prompt},
			{Name: "generated_by", Value: t.GeneratedBy},
			{Name: "created", Value: t.Created},
			{Name: "modified", Value: t.Modified},
		}
	}
}

func (t *TestCase) Validate(_ tidal.Operation) error {
	return joinValidation(nil,
		requireNonEmpty(t.Title),
		requireMaxLength(t.Title, maxVarchar256),
		requireNullStringMaxLength(t.Description, maxVarchar512),
	)
}

//=============================================================================
// TestCaseVersion
//=============================================================================

// InitialTestCaseVersion matches the default in both database schemas.
const InitialTestCaseVersion = 1

// TestCaseVersion is one persisted test case version row.
type TestCaseVersion struct {
	ID            ulid.ULID
	Version       int
	TestCaseID    ulid.ULID
	Context       fields.NullJSONB
	ContextType   mime.Type
	InputModality modality.Modality
	GenerationID  ulid.NullULID
	Created       fields.Timestamp

	// Populated when retrieving the latest version.
	HasOlderVersions bool `json:"-"`

	// Associations may or may not be present, caller should check and verify.
	Attachments []*Media
}

var (
	_ tidal.Model    = (*TestCaseVersion)(nil)
	_ tidal.Preparer = (*TestCaseVersion)(nil)
)

var testCaseVersionFields = [8]string{
	"id",
	"version",
	"test_case_id",
	"context",
	"context_type",
	"input_modality",
	"generation_id",
	"created",
}

var testCaseVersionSummaryFields = [4]string{
	"id",
	"version",
	"test_case_id",
	"generation_id",
}

func (t *TestCaseVersion) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	switch op {
	case tidal.List:
		return scanner.Scan(
			&t.ID,
			&t.Version,
			&t.TestCaseID,
			&t.GenerationID,
		)
	default:
		return scanner.Scan(
			&t.ID,
			&t.Version,
			&t.TestCaseID,
			&t.Context,
			&t.ContextType,
			&t.InputModality,
			&t.GenerationID,
			&t.Created,
		)
	}
}

func (t *TestCaseVersion) Fields(op tidal.Operation) []string {
	switch op {
	case tidal.List:
		return testCaseVersionSummaryFields[:]
	default:
		return testCaseVersionFields[:]
	}
}

func (t *TestCaseVersion) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "context", Value: t.Context},
			{Name: "context_type", Value: t.ContextType},
			{Name: "input_modality", Value: t.InputModality},
			{Name: "generation_id", Value: t.GenerationID},
			{Name: "id", Value: t.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: t.ID},
			{Name: "version", Value: t.Version},
			{Name: "test_case_id", Value: t.TestCaseID},
			{Name: "context", Value: t.Context},
			{Name: "context_type", Value: t.ContextType},
			{Name: "input_modality", Value: t.InputModality},
			{Name: "generation_id", Value: t.GenerationID},
			{Name: "created", Value: t.Created},
		}
	}
}

func (t *TestCaseVersion) Prepare(op tidal.Operation) {
	if op == tidal.Create {
		t.ID = ulid.MakeSecure()
		t.Created = fields.TimeNow()
	}
}

//============================================================================
// Horizon Handling
//============================================================================

func (t *TestCaseVersion) Horizon() (out *task.Input, err error) {
	out = &task.Input{
		Source: "tcv_" + t.ID.String(),
	}

	// Return a generic empty context if the context is not valid.
	if t.Context.Valid {
		if err = t.Context.JSONB.UnmarshalTo(&out.Context); err != nil {
			return nil, err
		}
	} else {
		out.Context = map[string]any{
			"context": "",
		}
	}

	return out, nil
}

//=============================================================================
// TestCaseAttachment
//=============================================================================

// TestCaseAttachment is an association between a test case version and media.
type TestCaseAttachment struct {
	TestCaseVersionID ulid.ULID
	MediaID           ulid.ULID
	Created           fields.Timestamp
}

var (
	_ tidal.Model    = (*TestCaseAttachment)(nil)
	_ tidal.Preparer = (*TestCaseAttachment)(nil)
)

var testCaseAttachmentFields = [3]string{
	"test_case_version_id",
	"media_id",
	"created",
}

func (t *TestCaseAttachment) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&t.TestCaseVersionID,
		&t.MediaID,
		&t.Created,
	)
}

func (t *TestCaseAttachment) Fields(_ tidal.Operation) []string {
	return testCaseAttachmentFields[:]
}

func (t *TestCaseAttachment) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "test_case_version_id", Value: t.TestCaseVersionID},
		{Name: "media_id", Value: t.MediaID},
		{Name: "created", Value: t.Created},
	}
}

func (t *TestCaseAttachment) Prepare(op tidal.Operation) {
	if op == tidal.Create && t.Created.IsZero() {
		t.Created = fields.TimeNow()
	}
}

//=============================================================================
// Equality and Comparison
//=============================================================================

// Compare provides a stable total ordering over all persisted TestCase fields.
func (t *TestCase) Compare(other *TestCase) int {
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
	if c := strings.Compare(t.Title, other.Title); c != 0 {
		return c
	}
	if c := CompareNullString(t.Description, other.Description); c != 0 {
		return c
	}
	if c := CompareNullULID(t.GoldenExample, other.GoldenExample); c != 0 {
		return c
	}
	if c := CompareNullJSONB(t.Prompt, other.Prompt); c != 0 {
		return c
	}
	if c := CompareNullJSONB(t.GeneratedBy, other.GeneratedBy); c != 0 {
		return c
	}
	if c := t.Created.Compare(other.Created); c != 0 {
		return c
	}
	return t.Modified.Compare(other.Modified)
}

// Equal reports whether two TestCase values are field-for-field identical.
func (t *TestCase) Equal(other *TestCase) bool {
	if t == nil || other == nil {
		return t == other
	}
	return t.Compare(other) == 0
}

// Compare provides a stable total ordering over all persisted TestCaseVersion fields.
func (t *TestCaseVersion) Compare(other *TestCaseVersion) int {
	if t == nil || other == nil {
		if t == other {
			return 0
		}
		if t == nil {
			return -1
		}
		return 1
	}
	if c := t.ID.Compare(other.ID); c != 0 {
		return c
	}
	if c := CompareInt64(int64(t.Version), int64(other.Version)); c != 0 {
		return c
	}
	if c := t.TestCaseID.Compare(other.TestCaseID); c != 0 {
		return c
	}
	if c := CompareNullJSONB(t.Context, other.Context); c != 0 {
		return c
	}
	if c := mime.Compare(t.ContextType, other.ContextType); c != 0 {
		return c
	}
	if c := CompareNullULID(t.GenerationID, other.GenerationID); c != 0 {
		return c
	}
	return t.Created.Compare(other.Created)
}

// Equal reports whether two TestCaseVersion values are field-for-field identical.
func (t *TestCaseVersion) Equal(other *TestCaseVersion) bool {
	if t == nil || other == nil {
		return t == other
	}
	return t.ID == other.ID &&
		t.Version == other.Version &&
		t.TestCaseID == other.TestCaseID &&
		t.Context.Equal(other.Context) &&
		t.ContextType == other.ContextType &&
		CompareNullULID(t.GenerationID, other.GenerationID) == 0 &&
		t.Created.Equal(other.Created)
}

// Changed reports whether the input TestCaseVersion differs from the receiver in such
// a way that requires a new version to be created. E.g. it ignores the ID, Version,
// TestCaseID, and Created fields and only directly checks the editable fields: context,
// context type, and generation ID.
func (t *TestCaseVersion) Changed(other *TestCaseVersion) bool {
	return !t.Context.Equal(other.Context) ||
		t.ContextType != other.ContextType ||
		t.InputModality != other.InputModality ||
		CompareNullULID(t.GenerationID, other.GenerationID) != 0 ||
		CompareAttachments(t.Attachments, other.Attachments) != 0
}

// Compare provides a stable total ordering over all persisted TestCaseAttachment fields.
func (t *TestCaseAttachment) Compare(other *TestCaseAttachment) int {
	if t == nil || other == nil {
		if t == other {
			return 0
		}
		if t == nil {
			return -1
		}
		return 1
	}

	if c := t.TestCaseVersionID.Compare(other.TestCaseVersionID); c != 0 {
		return c
	}
	if c := t.MediaID.Compare(other.MediaID); c != 0 {
		return c
	}
	return t.Created.Compare(other.Created)
}

// Equal reports whether two TestCaseAttachment values are field-for-field identical.
func (t *TestCaseAttachment) Equal(other *TestCaseAttachment) bool {
	if t == nil || other == nil {
		return t == other
	}
	return t.Compare(other) == 0
}

//============================================================================
// Resource
//============================================================================

func (t *TestCase) Resource() resource.Resource {
	return resource.TestCase
}
