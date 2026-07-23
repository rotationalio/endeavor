package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Detail view of a test case (can be versioned to support different modalities).
type TestCase struct {
	DTO
	Title         string                `json:"title"`                   // required title of the test case
	Description   string                `json:"description,omitzero"`    // optional description of the test case
	GoldenExample ulid.ULID             `json:"golden_example,omitzero"` // reference to a generation
	Versions      []TestCaseVersionURLs `json:"versions,omitempty"`      // readonly field
}

// Allows versions to be listed for selection.
type TestCaseVersionURLs struct {
	Version int    `json:"version"` // used for display
	URL     string `json:"url"`     // used to fetch the version detail with htmx
}

// Detail view of a version of a test case.
type TestCaseVersion struct {
	ID          ulid.ULID  `json:"id,omitzero,omitempty"`      // readonly field
	Version     int        `json:"version"`                    // readonly field
	Context     NestedJSON `json:"context"`                    // renders the prompt template, must be empty object
	ContextType media.Type `json:"context_type"`               // must be a text media type
	Created     time.Time  `json:"created,omitzero,omitempty"` // readonly field

	Attachments []TestCaseAttachment `json:"attachments,omitempty"`
}

// Description of a file that is associated with a test case version.
// NOTE: editing attachments must be done through the media API.
type TestCaseAttachment struct {
	Name        string     `json:"name"`                       // the name of the file (readonly)
	Description string     `json:"description,omitzero"`       // optional description of the file (readonly)
	URL         string     `json:"url"`                        // link to the media file for rendering (readonly)
	ContentType media.Type `json:"content_type"`               // the media type of the file (readonly)
	Created     time.Time  `json:"created,omitzero,omitempty"` // timestamp the attachment was created (readonly)
}

// Used to create a new test case with the first version.
type TestCaseForm struct {
	Title       string     `json:"title"`                // required title of the test case
	Description string     `json:"description,omitzero"` // optional description of the test case
	Context     NestedJSON `json:"context"`              // renders the prompt template, must be empty object
	ContextType media.Type `json:"context_type"`         // must be a text media type

	// Attachments must be created using the media API and associated with the test case version.
	Attachments []ulid.ULID `json:"attachments,omitempty"` // optional attachments to associate with the test case

	// Associations are only allowed on create.
	TaskID       ulid.ULID `json:"task_id,omitzero"`       // optional task ID to associate with the test case (only on create)
	ExperimentID ulid.ULID `json:"experiment_id,omitzero"` // optional experiment ID to associate with the test case (only on create)
}

type TestCaseList struct {
	Page      *paging.Page `json:"page"`
	TestCases []*TestCase  `json:"testcases"`
}

type TestCaseListQuery struct {
	paging.PageQuery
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
		Versions:      []TestCaseVersionURLs{},
	}

	// TODO: add the version URLs to the test case
	// for _, version := range tc.Versions {
	// 	out.Versions = append(out.Versions, TestCaseVersionURLs{
	// 		Version: version.Version,
	// 		URL:     version.URL,
	// 	})
	// }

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

//============================================================================
// TestCaseVersion Methods
//============================================================================

func NewTestCaseVersion(tv *models.TestCaseVersion) *TestCaseVersion {
	if tv == nil {
		return nil
	}

	out := &TestCaseVersion{
		ID:          tv.ID,
		Version:     tv.Version,
		Context:     NestedJSON(tv.Context.JSONB),
		ContextType: media.Type(tv.ContextType),
		Created:     tv.Created.Time(),
		Attachments: []TestCaseAttachment{},
	}

	// TODO: add the attachments to the test case version

	return out
}

// ContextString returns the input context as a human-readable string for display.
// Empty or zero-valued context returns an empty string.
func (t *TestCaseVersion) ContextString() (string, error) {
	if t == nil || t.Context.IsZero() {
		return "", nil
	}

	var buf bytes.Buffer
	if err := json.Indent(&buf, t.Context, "", "  "); err != nil {
		return string(t.Context), nil
	}
	return buf.String(), nil
}

//============================================================================
// TestCaseForm Methods
//============================================================================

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
		Context:     nullJSON(t.Context),
		ContextType: t.ContextType,
	}

	return tc, tv, nil
}

func (t *TestCaseForm) Normalize() {
	if t == nil {
		return
	}

	t.Title = strings.TrimSpace(t.Title)
	t.Description = strings.TrimSpace(t.Description)

	// Remove all zero valued IDs from the attachments slice.
	t.Attachments = slices.DeleteFunc(t.Attachments, func(id ulid.ULID) bool {
		return id.IsZero()
	})
}

func (t *TestCaseForm) Validate(method string) (err error) {
	t.Normalize()

	if t.Title == "" {
		err = errors.ValidationError(err, errors.MissingField("title"))
	}

	if t.Context.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("context"))
	}

	if merr := t.ContextType.Validate(); merr != nil {
		err = errors.ValidationError(err, errors.IncorrectField("context_type", merr.Error()))
	} else {
		// Context type must be text or application types.
		if !t.ContextType.IsText() && !t.ContextType.IsApplication() {
			err = errors.ValidationError(err, errors.IncorrectField("context_type", "context type must be text or application"))
		}
	}

	// Associations are only allowed on create.
	if method != http.MethodPost {
		if !t.TaskID.IsZero() {
			err = errors.ValidationError(err, errors.IncorrectField("task_id", "task associations are only allowed on create"))
		}
		if !t.ExperimentID.IsZero() {
			err = errors.ValidationError(err, errors.IncorrectField("experiment_id", "experiment associations are only allowed on create"))
		}
	}

	return err
}
