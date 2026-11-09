package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
	"go.rtnl.ai/x/validation"
)

const contextKey = "context"

// Detail view of a test case (can be versioned to support different modalities).
// NOTE: this is a read-only data structure, use TestCaseForm to create or update a test case.
type TestCase struct {
	DTO
	Title         string                 `json:"title"`
	Description   string                 `json:"description,omitzero"`
	GoldenExample ulid.ULID              `json:"golden_example,omitzero"`
	Versions      []*TestCaseVersionURLs `json:"versions,omitempty,omitzero"`
	Latest        *TestCaseVersion       `json:"latest,omitempty,omitzero"`
	Selected      bool                   `json:"selected,omitzero"`
	HasGolden     bool                   `json:"has_golden,omitzero"`

	VersionDetails []*TestCaseVersion `json:"-"` // return version details in the htmx response
	SelectedCount  int                `json:"-"` // return the number of selected versions in the htmx response
}

// Allows versions to be listed for selection.
type TestCaseVersionURLs struct {
	Version int    `json:"version"` // used for display
	URL     string `json:"url"`     // used to fetch the version detail with htmx
}

// Detail view of a version of a test case.
type TestCaseVersion struct {
	ID            ulid.ULID         `json:"id,omitzero,omitempty"`  // readonly field
	Version       int               `json:"version"`                // readonly field
	Context       NestedJSON        `json:"context,omitempty"`      // renders the prompt template, must be empty object
	ContextType   mime.Type         `json:"context_type,omitempty"` // must be a text media type if present
	InputModality modality.Modality `json:"input_modality"`         // support multiple modalities per test case
	Created       time.Time         `json:"created,omitzero"`       // readonly field
	Selected      bool              `json:"selected,omitzero"`      // set when choosing versions for an experiment
	Attachments   []*Media          `json:"attachments,omitempty"`  // media attachments for the test case
}

// Used to create a new test case with the first version.
type TestCaseForm struct {
	Title         string            `json:"title"`                  // required title of the test case
	Description   string            `json:"description,omitzero"`   // optional description of the test case
	Context       string            `json:"context,omitzero"`       // renders the prompt template, must be empty object
	ContextJSON   NestedJSON        `json:"context_json,omitempty"` // renders the prompt template as a JSON object
	ContextType   mime.Type         `json:"context_type,omitempty"` // must be a text media type if present
	InputModality modality.Modality `json:"input_modality"`         // must contain text modality if context type is present

	// Attachments must be created using the media API and associated with the test case version.
	Attachments []ulid.ULID `json:"attachments,omitempty"` // optional attachments to associate with the test case

	// Associations are only allowed on create.
	TaskID       ulid.ULID `json:"task_id,omitzero"`       // optional task ID to associate with the test case (only on create)
	ExperimentID ulid.ULID `json:"experiment_id,omitzero"` // optional experiment ID to associate with the test case (only on create)
}

// TestCaseCreate is the schema-friendly request for creating a test case with an
// optional initial version. It carries the same fields as [TestCaseForm] using
// strings and arrays that a JSON schema can describe, and converts to the form so
// validation and persistence stay shared.
type TestCaseCreate struct {
	Title         string         `json:"title" jsonschema:"Title of the test case."`
	Description   string         `json:"description,omitempty" jsonschema:"Optional description of the test case."`
	Context       string         `json:"context,omitempty" jsonschema:"Input context as text, or a JSON document when context_type is an application type."`
	ContextJSON   map[string]any `json:"context_json,omitempty" jsonschema:"Input context as a JSON object, instead of context."`
	ContextType   string         `json:"context_type,omitempty" jsonschema:"Media type of the context, such as text/plain or application/json."`
	InputModality []string       `json:"input_modality,omitempty" jsonschema:"Input modalities such as text, image, audio, video, or document. Required with an initial version."`
	Attachments   []string       `json:"attachments,omitempty" jsonschema:"ULIDs of existing media to attach to the initial version."`
	TaskID        string         `json:"task_id,omitempty" jsonschema:"ULID of a task to associate the test case with."`
	ExperimentID  string         `json:"experiment_id,omitempty" jsonschema:"ULID of an experiment to select the initial version for. Requires an initial version."`
}

// Form converts the request into a [TestCaseForm]. Malformed identifiers,
// modalities, and context are reported as validation errors.
func (in TestCaseCreate) Form() (*TestCaseForm, error) {
	var err error
	out := &TestCaseForm{
		Title:       in.Title,
		Description: in.Description,
		Context:     in.Context,
		ContextType: mime.Type(in.ContextType),
	}

	if len(in.ContextJSON) > 0 {
		data, merr := json.Marshal(in.ContextJSON)
		if merr != nil {
			err = validation.Error(err, validation.Incorrect("context_json", merr.Error()))
		}
		out.ContextJSON = NestedJSON(data)
	}

	if len(in.InputModality) > 0 {
		mod, merr := modality.Parse(in.InputModality)
		if merr != nil {
			err = validation.Error(err, validation.Incorrect("input_modality", merr.Error()))
		}
		out.InputModality = mod
	}

	for i, attachment := range in.Attachments {
		id, perr := ulid.Parse(strings.TrimSpace(attachment))
		if perr != nil {
			err = validation.Error(err, validation.Incorrect("attachments", "must be a ULID").Index(i))
			continue
		}
		out.Attachments = append(out.Attachments, id)
	}

	var ferr *validation.FieldError
	if out.TaskID, ferr = parseOptionalULID("task_id", in.TaskID); ferr != nil {
		err = validation.Error(err, ferr)
	}
	if out.ExperimentID, ferr = parseOptionalULID("experiment_id", in.ExperimentID); ferr != nil {
		err = validation.Error(err, ferr)
	}
	return out, err
}

// parseOptionalULID parses a ULID string, treating an empty value as the zero ULID.
func parseOptionalULID(field, value string) (ulid.ULID, *validation.FieldError) {
	value = strings.TrimSpace(value)
	if value == "" {
		return ulid.Zero, nil
	}
	id, err := ulid.Parse(value)
	if err != nil {
		return ulid.Zero, validation.Incorrect(field, "must be a ULID")
	}
	return id, nil
}

// GoldenExampleRequest is the request body for setting a generation as a golden example.
type GoldenExampleRequest struct {
	GenerationID ulid.ULID `json:"generation_id,omitzero"`
}

type TestCaseList struct {
	Page      *paging.Page `json:"page"`
	TestCases []*TestCase  `json:"testcases"`
	HasGolden bool         `json:"has_golden,omitzero"`
}

// Can optionally filter test cases by agent, task, or ID (either ULID or slug) but
// can only specify one of the three.
type TestCaseListQuery struct {
	paging.PageQuery
	Agent         string            `json:"agent,omitempty" form:"agent_id"`                // optional agent ID or slug to filter by
	Task          string            `json:"task,omitempty" form:"task_id"`                  // optional task ID or slug to filter by
	Experiment    string            `json:"experiment,omitempty" form:"experiment_id"`      // optional experiment ID or slug to filter by
	ContextType   mime.Type         `json:"context_type,omitempty" form:"context_type"`     // optional context type to filter by
	InputModality modality.Modality `json:"input_modality,omitempty" form:"input_modality"` // optional input modality to filter by
}

type TestCaseVersions struct {
	TestCaseVersionIDs []ulid.ULID `json:"test_case_version_ids"`
}

//============================================================================
// TestCase Methods
//============================================================================

func NewTestCase(tc *models.TestCase) *TestCase {
	if tc == nil {
		return nil
	}

	out := &TestCase{
		DTO:           DTO{ID: tc.ID, Created: tc.Created.Time(), Modified: tc.Modified.Time()},
		Title:         tc.Title,
		Description:   stringValue(tc.Description),
		GoldenExample: tc.GoldenExample.ULID,
		Latest:        NewTestCaseVersion(tc.Latest),
	}

	if tc.Versions != nil {
		out.Versions = make([]*TestCaseVersionURLs, 0, len(tc.Versions))
		for _, version := range tc.Versions {
			if version != nil {
				out.Versions = append(out.Versions, &TestCaseVersionURLs{
					Version: version.Version,
					URL:     out.VersionURL(version),
				})
			}
		}
	}

	return out
}

func NewTestCaseList(testCases []*models.TestCase, query *paging.PageQuery) *TestCaseList {
	if testCases == nil {
		return nil
	}

	out := &TestCaseList{
		Page:      paging.NewPage(query),
		TestCases: make([]*TestCase, len(testCases)),
	}

	for i, tc := range testCases {
		if tc == nil {
			continue
		}
		out.TestCases[i] = NewTestCase(tc)
	}
	return out
}

func (t *TestCase) URL() string {
	if !t.ID.IsZero() {
		return "/v2/testcases/" + t.ID.String()
	}
	return "#undef"
}

func (t *TestCase) VersionURL(version any) string {
	if t.ID.IsZero() || version == nil {
		return "#undef"
	}

	base := t.URL()
	switch v := version.(type) {
	case *TestCaseVersion:
		return base + "/versions/" + strconv.Itoa(v.Version)
	case *models.TestCaseVersion:
		return base + "/versions/" + strconv.Itoa(v.Version)
	case int:
		return base + "/versions/" + strconv.Itoa(v)
	default:
		return "#undef"
	}
}

// Return the URL of the golden example for this test case.
func (t *TestCase) GoldenExampleURL() string {
	if !t.GoldenExample.IsZero() {
		return "/v2/generations/" + t.GoldenExample.String()
	}
	return "#undef"
}

//============================================================================
// TestCaseVersion Methods
//============================================================================

func NewTestCaseVersion(tv *models.TestCaseVersion) *TestCaseVersion {
	if tv == nil {
		return nil
	}

	return &TestCaseVersion{
		ID:            tv.ID,
		Version:       tv.Version,
		Context:       NestedJSON(tv.Context.JSONB),
		ContextType:   mime.Type(tv.ContextType),
		InputModality: modality.Modality(tv.InputModality),
		Created:       tv.Created.Time(),
		Attachments:   NewMediaAttachments(tv.Attachments),
	}
}

// ContextString returns the input context as a human-readable string for display.
// Empty or zero-valued context returns an empty string.
func (t *TestCaseVersion) ContextString() (_ string, err error) {
	if t == nil || t.Context.IsZero() {
		return "", nil
	}

	if t.ContextType.IsApplication() {
		var buf bytes.Buffer
		if err := json.Indent(&buf, t.Context, "", "  "); err != nil {
			return string(t.Context), nil
		}
		return buf.String(), nil
	} else {
		var context map[string]string
		if err = json.Unmarshal(t.Context, &context); err != nil {
			return "", err
		}

		if s, ok := context[contextKey]; ok {
			return s, nil
		} else {
			return "", nil
		}
	}
}

//============================================================================
// TestCaseForm Methods
//============================================================================

func NewTestCaseForm(g *models.Generation, fromInput bool) *TestCaseForm {
	if g == nil {
		return nil
	}

	out := &TestCaseForm{}

	if g.Title.Valid {
		out.Title = g.Title.String
	}

	if fromInput {
		if g.Context.Valid {
			// TODO: Set the context type correctly rather than assuming
			// application/json.
			out.ContextJSON = NestedJSON(g.Context.JSONB)
			out.ContextType = mime.ApplicationJSON
		}

		if g.InputModality.Valid {
			out.InputModality = g.InputModality.Modality
		}
	} else {
		if g.OutputText.Valid {
			// TODO: Set the context type correctly rather than assuming
			// text/plain.
			out.Context = g.OutputText.String
			out.ContextType = mime.TextPlain
		}

		if g.OutputModality.Valid {
			out.InputModality = g.OutputModality.Modality
		}

		// If the test case is being created from the generation output, the
		// attachments are used as the test case input.
		for _, attachment := range g.OutputAttachments {
			out.Attachments = append(out.Attachments, attachment.ID)
		}
	}

	return out
}

func (t *TestCaseForm) Models() (tc *models.TestCase, tv *models.TestCaseVersion, err error) {
	if t == nil {
		return nil, nil, nil
	}

	t.Normalize()

	tc = &models.TestCase{
		Title:       t.Title,
		Description: nullString(t.Description),
	}

	tv = &models.TestCaseVersion{
		ContextType:   t.ContextType,
		InputModality: t.InputModality,
	}

	var data json.RawMessage
	if data, err = t.encodeContext(); err != nil {
		return nil, nil, err
	}
	tv.Context = nullJSON(NestedJSON(data))

	// Attachments on the form are media IDs. Changed() compares []*Media by ID, so map
	// those IDs to stubs for a fair comparison.
	tv.Attachments = make([]*models.Media, len(t.Attachments))
	for i, mediaID := range t.Attachments {
		tv.Attachments[i] = &models.Media{}
		tv.Attachments[i].ID = mediaID
	}
	slices.SortFunc(tv.Attachments, func(a, b *models.Media) int {
		return a.ID.Compare(b.ID)
	})

	return tc, tv, nil
}

func (t *TestCaseForm) Normalize() {
	if t == nil {
		return
	}

	t.Title = strings.TrimSpace(t.Title)
	t.Description = strings.TrimSpace(t.Description)
	t.Context = strings.TrimSpace(t.Context)

	// Remove all zero valued IDs from the attachments slice.
	t.Attachments = slices.DeleteFunc(t.Attachments, func(id ulid.ULID) bool {
		return id.IsZero()
	})
}

func (t *TestCaseForm) encodeContext() (data json.RawMessage, err error) {
	if !t.ContextJSON.IsZero() {
		return json.RawMessage(t.ContextJSON), nil
	}

	if t.ContextType.IsApplication() {
		if !json.Valid([]byte(t.Context)) {
			return nil, errors.New("expected a valid JSON object")
		}
		return json.RawMessage(t.Context), nil
	} else {
		// If the type is not JSON, store in a context field
		context := map[string]string{
			contextKey: t.Context,
		}
		return json.Marshal(context)
	}
}

// HasVersion reports whether the form carries any initial version content. A form
// with only a title and description describes a test case without versions.
func (t *TestCaseForm) HasVersion() bool {
	t.Normalize()
	return !t.ContextType.IsUnknown() ||
		t.Context != "" ||
		!t.ContextJSON.IsZero() ||
		!t.InputModality.IsZero() ||
		len(t.Attachments) > 0
}

// ValidateCreate validates a create request whose initial version is optional.
// A form without version content only needs a title and cannot be associated
// with an experiment, since experiments select specific versions.
func (t *TestCaseForm) ValidateCreate() (err error) {
	if t.HasVersion() {
		return t.Validate(http.MethodPost)
	}

	if t.Title == "" {
		err = validation.Error(err, validation.Missing("title"))
	}
	if !t.ExperimentID.IsZero() {
		err = validation.Error(err, validation.Incorrect("experiment_id", "experiment associations require an initial version"))
	}
	return err
}

func (t *TestCaseForm) Validate(method string) (err error) {
	t.Normalize()

	if t.Title == "" {
		err = validation.Error(err, validation.Missing("title"))
	}

	// Either context type or input modality must be present.
	if t.ContextType.IsUnknown() && t.InputModality.IsZero() {
		err = validation.Error(err, validation.OneOfMissing("context_type", "input_modality"))
	}

	if !t.ContextType.IsUnknown() {
		if t.Context == "" {
			err = validation.Error(err, validation.Missing("context"))
		}

		if merr := t.ContextType.Validate(); merr != nil {
			err = validation.Error(err, validation.Incorrect("context_type", merr.Error()))
		} else {
			// Context type must be text or application types.
			if (!t.ContextType.IsText() && !t.ContextType.IsApplication()) || t.ContextType.IsUnknown() {
				err = validation.Error(err, validation.Incorrect("context_type", "context type must be text or application"))
			}
		}

		if _, cerr := t.encodeContext(); cerr != nil {
			err = validation.Error(err, validation.Incorrect("context", cerr.Error()))
		}

		// Text modality must be present if context type is present.
		if !t.InputModality.IsText() {
			err = validation.Error(err, validation.Incorrect("input_modality", "input modality must contain text if context is present"))
		}
	}

	// Associations are only allowed on create.
	if method != http.MethodPost {
		if !t.TaskID.IsZero() {
			err = validation.Error(err, validation.Incorrect("task_id", "task associations are only allowed on create"))
		}
		if !t.ExperimentID.IsZero() {
			err = validation.Error(err, validation.Incorrect("experiment_id", "experiment associations are only allowed on create"))
		}
	}

	return err
}

//============================================================================
// TestCaseListQuery Methods
//============================================================================

func (t *TestCaseListQuery) Normalize() {
	if t == nil {
		return
	}

	t.Agent = strings.TrimSpace(t.Agent)
	t.Task = strings.TrimSpace(t.Task)
	t.Experiment = strings.TrimSpace(t.Experiment)
}

func (t *TestCaseListQuery) Validate() (err error) {
	if t == nil {
		return nil
	}

	t.Normalize()
	if t.Agent != "" {
		if t.Task != "" || t.Experiment != "" {
			return validation.Error(err, validation.OneOfTooMany("agent", "task", "experiment"))
		}

		// Validate that the agent is either a valid ULID or a valid slug.
		if _, perr := ulid.Parse(t.Agent); perr != nil {
			if perr := slugify.Validate(t.Agent); perr != nil {
				err = validation.Error(err, validation.Incorrect("agent", "must be a valid ULID or slug"))
			}
		}
	}

	if t.Task != "" {
		if t.Agent != "" || t.Experiment != "" {
			return validation.Error(err, validation.OneOfTooMany("agent", "task", "experiment"))
		}

		// Validate that the task is either a valid ULID or a valid slug.
		if _, perr := ulid.Parse(t.Task); perr != nil {
			if perr := slugify.Validate(t.Task); perr != nil {
				err = validation.Error(err, validation.Incorrect("task", "must be a valid ULID or slug"))
			}
		}
	}

	if t.Experiment != "" {
		if t.Agent != "" || t.Task != "" {
			return validation.Error(err, validation.OneOfTooMany("agent", "task", "experiment"))
		}

		// Validate that the experiment is either a valid ULID or a valid slug.
		if _, perr := ulid.Parse(t.Experiment); perr != nil {
			if perr := slugify.Validate(t.Experiment); perr != nil {
				err = validation.Error(err, validation.Incorrect("experiment", "must be a valid ULID or slug"))
			}
		}
	}

	return err
}

func (t *TestCaseListQuery) AgentParam(prefix string) (sql.NamedArg, bool) {
	if t.Agent == "" {
		return sql.NamedArg{}, false
	}

	if agentID, err := ulid.Parse(t.Agent); err == nil {
		return sql.NamedArg{Name: prefix + "id", Value: agentID}, true
	} else {
		return sql.NamedArg{Name: prefix + "slug", Value: t.Agent}, true
	}
}

func (t *TestCaseListQuery) TaskParam(prefix string) (sql.NamedArg, bool) {
	if t.Task == "" {
		return sql.NamedArg{}, false
	}

	if taskID, err := ulid.Parse(t.Task); err == nil {
		return sql.NamedArg{Name: prefix + "id", Value: taskID}, true
	} else {
		return sql.NamedArg{Name: prefix + "slug", Value: t.Task}, true
	}
}

func (t *TestCaseListQuery) ExperimentParam(prefix string) (sql.NamedArg, bool) {
	if t.Experiment == "" {
		return sql.NamedArg{}, false
	}

	if experimentID, err := ulid.Parse(t.Experiment); err == nil {
		return sql.NamedArg{Name: prefix + "id", Value: experimentID}, true
	} else {
		return sql.NamedArg{Name: prefix + "slug", Value: t.Experiment}, true
	}
}
