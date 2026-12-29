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

// Detail view of a test case and its versions. Writable fields are supplied through
// the shared create and update request types.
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

	HasOlderVersions bool `json:"-"`
}

// Writable fields for creating a test case and its optional initial version.
type TestCaseCreate struct {
	Title         string            `json:"title" jsonschema:"Title of the test case."`                                                             // required title of the test case
	Description   string            `json:"description,omitzero" jsonschema:"Optional description of the test case."`                               // optional description of the test case
	Context       string            `json:"context,omitzero" jsonschema:"Input context as text, or JSON text with application/json."`               // text input or JSON text when ContextType is application/json
	ContextType   mime.Type         `json:"context_type,omitempty" jsonschema:"Media type of the context, such as text/plain or application/json."` // must be a text media type if present
	InputModality modality.Modality `json:"input_modality,omitempty" jsonschema:"Input modalities such as text, image, audio, video, or document."` // must contain text modality if context type is present

	// An optional convenience for supplying application/json context as an object.
	ContextJSON *map[string]any `json:"context_json,omitempty"`

	// Attachments must be created using the media API and associated with the test case version.
	Attachments []ulid.ULID `json:"attachments,omitempty" jsonschema:"ULIDs of existing media to attach to the initial version."` // optional attachments to associate with the test case

	// Associations are only allowed on create.
	TaskID       ulid.ULID `json:"task_id,omitempty" jsonschema:"ULID of a task to associate the test case with."`                // optional task ID to associate with the test case (only on create)
	ExperimentID ulid.ULID `json:"experiment_id,omitempty" jsonschema:"ULID of an experiment to select the initial version for."` // optional experiment ID to associate with the test case (only on create)
}

// Writable fields for replacing all or part of an existing test case.
type TestCaseUpdate struct {
	Title         *string            `json:"title,omitempty" jsonschema:"Replacement test case title."`
	Description   *string            `json:"description,omitempty" jsonschema:"Replacement description."`
	Context       *string            `json:"context,omitempty" jsonschema:"Replacement text context or JSON text for application/json."`
	ContextType   *mime.Type         `json:"context_type,omitempty" jsonschema:"Replacement context media type."`
	InputModality *modality.Modality `json:"input_modality,omitempty" jsonschema:"Replacement input modalities."`

	// A convenience for supplying application/json context as an object.
	ContextJSON *map[string]any `json:"context_json,omitempty"`

	Attachments *[]ulid.ULID `json:"attachments,omitempty" jsonschema:"Replacement media attachment ULIDs."`
}

// Applies only supplied fields and preserves the current test case's read-only data.
func (in TestCaseUpdate) Patch(current *TestCase) (*TestCase, error) {
	if current == nil {
		return nil, errors.New("current test case is required")
	}
	out := *current
	if current.Latest != nil {
		latest := *current.Latest
		latest.Attachments = slices.Clone(current.Latest.Attachments)
		out.Latest = &latest
	}
	if in.Title != nil {
		out.Title = *in.Title
	}
	if in.Description != nil {
		out.Description = *in.Description
	}

	if in.ContextJSON != nil {
		context := ""
		contextType := mime.Type("")
		if in.Context != nil {
			context = *in.Context
		}
		if in.ContextType != nil {
			contextType = *in.ContextType
		}
		if err := applyContextJSON(&context, &contextType, in.ContextJSON); err != nil {
			return nil, err
		}
		if err := out.setContext(context, contextType); err != nil {
			return nil, err
		}
	} else if in.Context != nil || in.ContextType != nil {
		if out.Latest == nil {
			out.Latest = &TestCaseVersion{}
		}
		contextType := out.Latest.ContextType
		if in.ContextType != nil {
			contextType = *in.ContextType
			out.Latest.ContextType = contextType
		}
		if in.Context != nil {
			if err := out.setContext(*in.Context, contextType); err != nil {
				return nil, err
			}
		}
	}

	if in.InputModality != nil {
		if out.Latest == nil {
			out.Latest = &TestCaseVersion{}
		}
		out.Latest.InputModality = *in.InputModality
	}
	if in.Attachments != nil {
		if out.Latest == nil {
			out.Latest = &TestCaseVersion{}
		}
		out.Latest.Attachments = make([]*Media, len(*in.Attachments))
		for i, id := range *in.Attachments {
			out.Latest.Attachments[i] = &Media{DTO: DTO{ID: id}}
		}
	}
	return &out, nil
}

// Replaces writable fields with supplied values, zeroing omitted fields while preserving identity and metadata.
func (in TestCaseUpdate) Put(current *TestCase) (*TestCase, error) {
	if current == nil {
		return nil, errors.New("current test case is required")
	}
	out := *current
	out.Title, out.Description = "", ""
	if current.Latest != nil {
		latest := *current.Latest
		latest.Context = nil
		latest.ContextType = mime.Type("")
		latest.InputModality = 0
		latest.Attachments = nil
		out.Latest = &latest
	} else {
		out.Latest = &TestCaseVersion{}
	}
	return in.Patch(&out)
}

// Converts an update to store models while retaining server-owned fields from the current record.
func (in TestCaseUpdate) Model(current *models.TestCase, method string) (*models.TestCase, *models.TestCaseVersion, error) {
	if current == nil {
		return nil, nil, errors.New("current test case is required")
	}

	currentAPI := NewTestCase(current)
	var updatedAPI *TestCase
	var err error
	switch method {
	case http.MethodPut:
		updatedAPI, err = in.Put(currentAPI)
	case http.MethodPatch:
		updatedAPI, err = in.Patch(currentAPI)
	default:
		return nil, nil, errors.New("test case update method must be PUT or PATCH")
	}
	if err != nil {
		return nil, nil, err
	}
	if err := updatedAPI.Validate(); err != nil {
		return nil, nil, err
	}

	updated := *current
	updated.Title = updatedAPI.Title
	updated.Description = nullString(updatedAPI.Description)
	latest := updatedAPI.Latest
	if latest == nil {
		return &updated, nil, nil
	}
	versionContext := latest.Context
	if versionContext.IsZero() && !latest.ContextType.IsApplication() {
		versionContext = NestedJSON(`{"context":""}`)
	}
	nullableContext := nullJSON(versionContext)
	if latest.ContextType.IsApplication() {
		nullableContext.Valid = true
	}
	version := &models.TestCaseVersion{
		TestCaseID:    current.ID,
		Context:       nullableContext,
		ContextType:   latest.ContextType,
		InputModality: latest.InputModality,
	}
	if current.Latest != nil {
		version.GenerationID = current.Latest.GenerationID
	}
	for _, attachment := range latest.Attachments {
		if attachment == nil {
			continue
		}
		media := &models.Media{}
		media.ID = attachment.ID
		version.Attachments = append(version.Attachments, media)
	}
	slices.SortFunc(version.Attachments, func(a, b *models.Media) int {
		return a.ID.Compare(b.ID)
	})
	return &updated, version, nil
}

// Validates the complete writable test-case representation.
func (t *TestCase) Validate() (err error) {
	if t == nil {
		return errors.New("test case is required")
	}

	t.Title = strings.TrimSpace(t.Title)
	t.Description = strings.TrimSpace(t.Description)
	if t.Title == "" {
		err = validation.Error(err, validation.Missing("title"))
	}

	context := ""
	contextType := mime.Type("")
	inputModality := modality.Modality(0)
	if t.Latest == nil {
		return err
	}

	contextType = t.Latest.ContextType
	inputModality = t.Latest.InputModality
	var contextErr error
	context, contextErr = t.Latest.ContextString()
	if contextErr != nil {
		err = validation.Error(err, validation.Incorrect("context", contextErr.Error()))
		context = ""
	}
	return validation.Error(err, validateTestCaseVersion(context, contextType, inputModality))
}

// Enforces the shared context, media type, and modality rules for a test case version.
func validateTestCaseVersion(context string, contextType mime.Type, inputModality modality.Modality) (err error) {
	if contextType.IsUnknown() && inputModality.IsZero() {
		err = validation.Error(err, validation.OneOfMissing("context_type", "input_modality"))
	}

	if !contextType.IsUnknown() {
		if context == "" {
			err = validation.Error(err, validation.Missing("context"))
		}
		if typeErr := contextType.Validate(); typeErr != nil {
			err = validation.Error(err, validation.Incorrect("context_type", typeErr.Error()))
		} else if (!contextType.IsText() && !contextType.IsApplication()) || contextType.IsUnknown() {
			err = validation.Error(err, validation.Incorrect("context_type", "context type must be text or application"))
		}

		if _, contextErr := (&TestCaseCreate{Context: context, ContextType: contextType}).encodeContext(); contextErr != nil {
			err = validation.Error(err, validation.Incorrect("context", contextErr.Error()))
		}
		if !inputModality.IsText() {
			err = validation.Error(err, validation.Incorrect("input_modality", "input modality must contain text if context is present"))
		}
	}
	return err
}

// Stores context in the structured format returned by the API.
func (t *TestCase) setContext(context string, contextType mime.Type) error {
	input := TestCaseCreate{Context: strings.TrimSpace(context), ContextType: contextType}
	data, err := input.encodeContext()
	if err != nil {
		return validation.Error(nil, validation.Incorrect("context", err.Error()))
	}
	if t.Latest == nil {
		t.Latest = &TestCaseVersion{}
	}
	t.Latest.Context = NestedJSON(data)
	t.Latest.ContextType = contextType
	return nil
}

// Converts the optional object convenience field into canonical JSON context.
func applyContextJSON(context *string, contextType *mime.Type, input *map[string]any) error {
	if input == nil {
		return nil
	}
	if strings.TrimSpace(*context) != "" || !contextType.IsUnknown() {
		return validation.Error(nil, validation.Incorrect("context_json", "cannot be combined with context or context_type"))
	}
	data, err := json.Marshal(*input)
	if err != nil {
		return validation.Error(nil, validation.Incorrect("context_json", err.Error()))
	}
	*context = string(data)
	*contextType = mime.ApplicationJSON
	return nil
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

// Validate requires the selection field to be present, while allowing an empty slice.
func (t *TestCaseVersions) Validate() error {
	if t.TestCaseVersionIDs == nil {
		return validation.Error(nil, validation.Missing("test_case_version_ids"))
	}
	return nil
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
		ID:               tv.ID,
		Version:          tv.Version,
		Context:          NestedJSON(tv.Context.JSONB),
		ContextType:      mime.Type(tv.ContextType),
		InputModality:    modality.Modality(tv.InputModality),
		Created:          tv.Created.Time(),
		Attachments:      NewMediaAttachments(tv.Attachments),
		HasOlderVersions: tv.HasOlderVersions,
	}
}

// Returns application/json context as formatted JSON and text context as its string value.
func (t *TestCaseVersion) ContextString() (_ string, err error) {
	if t == nil || (t.Context.IsZero() && !t.ContextType.IsApplication()) {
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

// Derives test-case input from a generation for the convert endpoint.
func NewTestCaseCreate(g *models.Generation, fromInput bool) *TestCaseCreate {
	if g == nil {
		return nil
	}

	out := &TestCaseCreate{}

	if g.Title.Valid {
		out.Title = g.Title.String
	}

	if fromInput {
		if g.Context.Valid {
			// TODO: Set the context type correctly rather than assuming
			// application/json.
			out.Context = string(g.Context.JSONB)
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

// Converts writable fields into the store models used for persistence.
func (t *TestCaseCreate) Models() (tc *models.TestCase, tv *models.TestCaseVersion, err error) {
	if t == nil {
		return nil, nil, nil
	}

	if err = t.normalizeContextJSON(); err != nil {
		return nil, nil, err
	}
	t.Normalize()

	tc = &models.TestCase{
		Title:       t.Title,
		Description: nullString(t.Description),
	}

	tv = &models.TestCaseVersion{
		Version:       models.InitialTestCaseVersion,
		ContextType:   t.ContextType,
		InputModality: t.InputModality,
	}

	var data json.RawMessage
	if data, err = t.encodeContext(); err != nil {
		return nil, nil, err
	}
	tv.Context = nullJSON(NestedJSON(data))
	if !t.ContextType.IsUnknown() {
		// An explicit context type makes even an empty JSON value present input.
		tv.Context.Valid = true
	}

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

// Trims user-provided strings and removes zero-valued attachment IDs.
func (t *TestCaseCreate) Normalize() {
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

// Encodes text contexts in the prompt-template object format and preserves JSON contexts.
func (t *TestCaseCreate) encodeContext() (data json.RawMessage, err error) {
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

// Applies the optional object convenience field before validation or storage.
func (t *TestCaseCreate) normalizeContextJSON() error {
	if t == nil || t.ContextJSON == nil {
		return nil
	}
	if err := applyContextJSON(&t.Context, &t.ContextType, t.ContextJSON); err != nil {
		return err
	}
	t.ContextJSON = nil
	return nil
}

// Reports whether the request carries initial version content.
func (t *TestCaseCreate) HasVersion() bool {
	t.Normalize()
	return !t.ContextType.IsUnknown() ||
		t.Context != "" ||
		t.ContextJSON != nil ||
		!t.InputModality.IsZero() ||
		len(t.Attachments) > 0
}

// Validates a request whose initial version is optional. Without version content,
// only a title is required and experiment association is not allowed.
func (t *TestCaseCreate) ValidateCreate() (err error) {
	if err = t.normalizeContextJSON(); err != nil {
		return err
	}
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

// Validates writable fields and restricts task and experiment associations to creates.
func (t *TestCaseCreate) Validate(method string) (err error) {
	if err = t.normalizeContextJSON(); err != nil {
		return err
	}
	t.Normalize()

	if t.Title == "" {
		err = validation.Error(err, validation.Missing("title"))
	}

	err = validation.Error(err, validateTestCaseVersion(t.Context, t.ContextType, t.InputModality))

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
