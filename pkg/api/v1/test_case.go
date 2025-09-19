package api

import (
	"encoding/csv"
	"io"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/prompts"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type TestCase struct {
	ID             ulid.ULID     `json:"id,omitempty"`
	Name           string        `json:"name,omitempty"`
	InputContext   string        `json:"input_context"`
	ExpectedOutput string        `json:"expected_output,omitempty"`
	OutputType     enum.MimeType `json:"output_type"`
	Created        time.Time     `json:"created"`
	Modified       time.Time     `json:"modified"`
}

type TestCaseList struct {
	TaskID    ulid.ULID   `json:"task_id,omitempty"`
	Page      *Page       `json:"page"`
	TestCases []*TestCase `json:"test_cases"`
}

type TestCaseListQuery struct {
	PageQuery
}

func NewTestCase(t *models.TestCase) (testCase *TestCase, err error) {
	testCase = &TestCase{
		ID:             t.ID,
		Name:           t.Name,
		ExpectedOutput: t.ExpectedOutput,
		OutputType:     t.OutputType,
		Created:        t.Created,
		Modified:       t.Modified,
	}

	if testCase.InputContext, err = t.InputContext.String(); err != nil {
		return nil, err
	}

	return testCase, nil
}

func NewTestCaseList(page *models.TestCasePage) (out *TestCaseList, err error) {
	out = &TestCaseList{
		TestCases: make([]*TestCase, 0, len(page.TestCases)),
	}

	if out.Page, err = NewPage(page.Page, len(page.TestCases)); err != nil {
		return nil, err
	}

	for _, t := range page.TestCases {
		var testCase *TestCase
		if testCase, err = NewTestCase(t); err != nil {
			return nil, err
		}
		out.TestCases = append(out.TestCases, testCase)
	}

	return out, nil
}

func (t *TestCaseList) WriteCSV(writer io.Writer) (err error) {
	w := csv.NewWriter(writer)
	defer w.Flush()

	// Write CSV header
	if err = w.Write([]string{"Name", "Input Context", "Expected Output", "Output Type"}); err != nil {
		return err
	}

	for _, tc := range t.TestCases {
		record := []string{
			tc.Name,
			tc.InputContext,
			tc.ExpectedOutput,
			tc.OutputType.String(),
		}
		if err = w.Write(record); err != nil {
			return err
		}
	}

	return nil
}

// Title returns a non-empty test case name to be rendered in templates
// (e.g. {{ .Title }}) which displays the ID if the name is missing.
func (t *TestCase) Title() string {
	if t.Name != "" {
		return t.Name
	}
	return t.ID.String()
}

// Convert the API type to the database model
func (t *TestCase) Model() (model *models.TestCase, err error) {
	if t == nil {
		return nil, nil
	}

	model = &models.TestCase{
		BaseModel: models.BaseModel{
			ID:       t.ID,
			Created:  t.Created,
			Modified: t.Modified,
		},
		Name:           t.Name,
		InputContext:   prompts.ParseContext(t.InputContext),
		ExpectedOutput: t.ExpectedOutput,
	}

	if model.OutputType, err = enum.ParseMimeType(t.OutputType); err != nil {
		return nil, err
	}

	return model, nil
}

// Validate a test case
func (t *TestCase) Validate(create bool) (err error) {
	if create && !t.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	// TODO: If the user wants this to be JSON, should we validate the JSON?
	if t.InputContext == "" {
		err = ValidationError(err, MissingField("input_context"))
	}

	if t.OutputType == enum.MimeTypeUnknown {
		err = ValidationError(err, MissingField("output_type"))
	}

	return err
}

func (q *TestCaseListQuery) Cursor() (cursor *models.ULIDCursor, err error) {
	if q.NextPageToken != "" {
		return models.ParseULIDCursor(q.NextPageToken)
	}

	return models.NewULIDCursor(ulid.Null, ulid.Null, uint32(q.PageSize)), nil
}
