package api

import (
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type TestCase struct {
	ID         ulid.ULID              `json:"id,omitempty"`
	Inputs     map[string]*TypedValue `json:"inputs"`
	Output     string                 `json:"output"`
	OutputType string                 `json:"output_type"`
	Created    time.Time              `json:"created,omitempty"`
	Modified   time.Time              `json:"modified,omitempty"`
}

type TestCaseList struct {
	Page      *TestCaseListQuery `json:"page"`
	TestCases []*TestCase        `json:"test_cases"`
}

type TestCaseListQuery struct {
	PageQuery
}

func NewTestCase(t *models.TestCase) (testCase *TestCase, err error) {
	testCase = &TestCase{
		ID:         t.ID,
		Inputs:     NewInputs(t.Inputs),
		Output:     t.Output,
		OutputType: t.OutputType.String(),
		Created:    t.Created,
		Modified:   t.Modified,
	}

	return testCase, nil
}

func NewTestCaseList(page *models.TestCasePage) (out *TestCaseList, err error) {
	out = &TestCaseList{
		TestCases: make([]*TestCase, 0, len(page.TestCases)),
	}

	if page.PrevPage != nil {
		out.Page = &TestCaseListQuery{
			PageQuery: PageQuery{},
		}

		if out.Page.NextPageToken, err = page.PrevPage.Token(); err != nil {
			return nil, err
		}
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

type TypedValue struct {
	Type  enum.DataType `json:"type"`
	Value any           `json:"value"`
}

func NewInputs(args models.TemplateArgs) (inputs map[string]*TypedValue) {
	if args == nil {
		return make(map[string]*TypedValue)
	}

	inputs = make(map[string]*TypedValue, len(args))
	for k, v := range args {
		inputs[k] = &TypedValue{
			Type:  v.Type,
			Value: v.Value,
		}
	}

	return inputs
}

func (tv *TypedValue) Model() *models.TypedValue {
	return &models.TypedValue{
		Type:  tv.Type,
		Value: tv.Value,
	}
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
		Output: t.Output,
	}

	if len(t.Inputs) > 0 {
		model.Inputs = make(models.TemplateArgs, len(t.Inputs))
		for k, v := range t.Inputs {
			model.Inputs[k] = v.Model()
		}
	}

	if model.OutputType, err = enum.ParseOutputType(t.OutputType); err != nil {
		return nil, err
	}

	return model, nil
}

// Validate a test case
func (t *TestCase) Validate(create bool) (err error) {
	if create && !t.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	// Ensure inputs is a map
	if t.Inputs == nil {
		t.Inputs = make(map[string]*TypedValue)
	}

	if t.Output == "" {
		err = ValidationError(err, MissingField("output"))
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
