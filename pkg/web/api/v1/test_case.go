package api

import (
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type TestCase struct {
	ID             ulid.ULID `json:"id,omitempty"`
	InputContext   string    `json:"input_context"`
	ExpectedOutput string    `json:"expected_output"`
	OutputType     string    `json:"output_type"`
	Created        time.Time `json:"created,omitempty"`
	Modified       time.Time `json:"modified,omitempty"`
}

type TestCaseList struct {
	Page      *Page       `json:"page"`
	TestCases []*TestCase `json:"test_cases"`
}

type TestCaseListQuery struct {
	PageQuery
}

func NewTestCase(t *models.TestCase) (testCase *TestCase, err error) {
	testCase = &TestCase{
		ID:             t.ID,
		ExpectedOutput: t.ExpectedOutput,
		OutputType:     t.OutputType.String(),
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
		InputContext:   models.ParseTemplateContext(t.InputContext),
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

	if t.ExpectedOutput == "" {
		err = ValidationError(err, MissingField("expected_output"))
	}

	if t.OutputType == "" {
		err = ValidationError(err, MissingField("output_type"))
	}

	if _, verr := enum.ParseOutputType(t.OutputType); verr != nil {
		err = ValidationError(err, IncorrectField("output_type", verr.Error()))
	}

	return err
}

func (q *TestCaseListQuery) Cursor() (cursor *models.ULIDCursor, err error) {
	if q.NextPageToken != "" {
		return models.ParseULIDCursor(q.NextPageToken)
	}

	return models.NewULIDCursor(ulid.Null, ulid.Null, uint32(q.PageSize)), nil
}
