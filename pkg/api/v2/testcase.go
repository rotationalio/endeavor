package api

import (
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
	Version int    `json:"version"`
	URL     string `json:"url"`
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
// TODO: allow the association of attachments to the test case.
type TestCaseForm struct {
	Title       string               `json:"title"`                // required title of the test case
	Description string               `json:"description,omitzero"` // optional description of the test case
	Context     NestedJSON           `json:"context"`              // renders the prompt template, must be empty object
	ContextType media.Type           `json:"context_type"`         // must be a text media type
	Attachments []TestCaseAttachment `json:"attachments,omitempty"`
}

type TestCaseList struct {
	Page      *paging.Page `json:"page"`
	TestCases []*TestCase  `json:"testcases"`
}

type TestCaseListQuery struct {
	paging.PageQuery
}

type TestCaseVersionList struct {
	Page             *paging.Page       `json:"page"`
	TestCaseVersions []*TestCaseVersion `json:"testcase_versions"`
}

type TestCaseVersionListQuery struct {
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

func (t *TestCase) Model() (out *models.TestCase, err error) {
	if t == nil {
		return nil, nil
	}

	t.Normalize()

	// NOTE: id, created, and modified are always read-fields; no need to set them here.
	out = &models.TestCase{
		Title:         t.Title,
		Description:   nullString(t.Description),
		GoldenExample: ulid.NullULID{ULID: t.GoldenExample, Valid: !t.GoldenExample.IsZero()},
	}

	return out, nil
}

func (t *TestCase) Normalize() {
	if t == nil {
		return
	}

	t.Title = strings.TrimSpace(t.Title)
	t.Description = strings.TrimSpace(t.Description)
}

func (t *TestCase) Validate(method string) (err error) {
	t.Normalize()
	err = t.DTO.Validate(method)

	if t.Title == "" {
		err = errors.ValidationError(err, errors.MissingField("title"))
	}

	if len(t.Versions) != 0 {
		err = errors.ValidationError(err, errors.ReadOnlyField("versions"))
	}

	return err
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
