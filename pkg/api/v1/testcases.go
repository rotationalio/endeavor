package api

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/prompts"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type TestCase struct {
	ID           ulid.ULID       `json:"id,omitempty"`
	Name         string          `json:"name,omitempty"`
	InputContext json.RawMessage `json:"input_context"`
	InputType    enum.MimeType   `json:"input_type,omitempty"`
	Expected     string          `json:"expected,omitempty"`
	OutputType   enum.MimeType   `json:"output_type"`
	Created      time.Time       `json:"created"`
	Modified     time.Time       `json:"modified"`
	context      prompts.Context
}

type TestCaseList struct {
	TaskID    ulid.ULID    `json:"task_id,omitempty"`
	Page      *paging.Page `json:"page"`
	TestCases []*TestCase  `json:"test_cases"`
}

type TestCaseListQuery struct {
	paging.PageQuery
}

func NewTestCase(t *models.TestCase) (testCase *TestCase, err error) {
	testCase = &TestCase{
		ID:         t.ID,
		Name:       t.Name,
		InputType:  t.InputType,
		Expected:   t.Expected,
		OutputType: t.OutputType,
		Created:    t.Created,
		Modified:   t.Modified,
		context:    t.InputContext,
	}

	if testCase.InputContext, err = json.Marshal(t.InputContext); err != nil {
		return nil, err
	}

	return testCase, nil
}

func NewTestCaseList(page *models.TestCasePage) (out *TestCaseList, err error) {
	out = &TestCaseList{
		TestCases: make([]*TestCase, 0, len(page.TestCases)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.TestCases)); err != nil {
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
	if err = w.Write([]string{"Name", "Input Context", "Input Type", "Expected Output", "Output Type"}); err != nil {
		return err
	}

	for _, tc := range t.TestCases {
		var context string
		if context, err = tc.ContextString(); err != nil {
			return err
		}

		record := []string{
			tc.Name,
			context,
			tc.InputType.String(),
			tc.Expected,
			tc.OutputType.String(),
		}

		if err = w.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func (t *TestCaseList) ReadCSV(reader io.Reader) (err error) {
	t.TestCases = make([]*TestCase, 0)
	r := csv.NewReader(reader)

	// Read CSV header
	var header []string
	if header, err = r.Read(); err != nil {
		return err
	}

	fields := make(map[string]int, len(header))
	for i, field := range header {
		fields[field] = i
	}

	for {
		var record []string
		if record, err = r.Read(); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		tc := &TestCase{}
		for i, v := range record {
			if i >= len(header) {
				continue
			}

			switch header[i] {
			case "Name":
				tc.Name = v
			case "Input Context":
				if tc.InputContext, err = json.Marshal(v); err != nil {
					return fmt.Errorf("invalid input context on line %d: %w", len(t.TestCases)+2, err)
				}
			case "Input Type":
				if tc.InputType, err = enum.ParseMimeType(v); err != nil {
					return fmt.Errorf("invalid input type on line %d: %w", len(t.TestCases)+2, err)
				}
			case "Output Type":
				if tc.OutputType, err = enum.ParseMimeType(v); err != nil {
					return fmt.Errorf("invalid output type on line %d: %w", len(t.TestCases)+2, err)
				}
			case "Expected Output":
				tc.Expected = v
			}
		}

		t.TestCases = append(t.TestCases, tc)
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
		Name:       t.Name,
		InputType:  t.InputType,
		Expected:   t.Expected,
		OutputType: t.OutputType,
	}

	if model.InputContext, err = t.Context(); err != nil {
		return nil, err
	}

	return model, nil
}

// Validate a test case
func (t *TestCase) Validate(create bool) (err error) {
	if create && !t.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if len(t.InputContext) == 0 {
		err = ValidationError(err, MissingField("input_context"))
	}

	if t.InputType == enum.MimeTypeUnknown {
		err = ValidationError(err, MissingField("input_type"))
	}

	// Parse the input context as the provided type
	if _, verr := t.Context(); verr != nil {
		err = ValidationError(err, IncorrectField("input_context", verr.Error()))
	}

	if t.OutputType == enum.MimeTypeUnknown {
		err = ValidationError(err, MissingField("output_type"))
	}

	return err
}

func (t *TestCase) Context() (context prompts.Context, err error) {
	if t.context != nil {
		return t.context, nil
	}

	switch t.InputType {
	case enum.MimeTypeApplicationJSON:
		if context, err = prompts.JSONContext(t.InputContext); err != nil {
			return nil, err
		}
	default:
		// Assume text string if not JSON
		var data string
		if err = json.Unmarshal(t.InputContext, &data); err != nil {
			return nil, err
		}
		context = prompts.StringContext(data)
	}

	t.context = context
	return t.context, nil
}

func (q *TestCaseListQuery) Cursor() (cursor *models.ULIDCursor, err error) {
	if q.NextPageToken != "" {
		return models.ParseULIDCursor(q.NextPageToken)
	}

	return models.NewULIDCursor(ulid.Null, ulid.Null, uint32(q.PageSize)), nil
}

//===========================================================================
// Template Functions
//===========================================================================

// Title returns a non-empty test case name to be rendered in templates
// (e.g. {{ .Title }}) which displays the ID if the name is missing.
func (t *TestCase) Title() string {
	if t.Name != "" {
		return t.Name
	}
	return t.ID.String()
}

// ContextString returns the input context as a human-readable string for editing
// purposes.
func (t *TestCase) ContextString() (s string, err error) {
	var context prompts.Context
	if context, err = t.Context(); err != nil {
		return "", err
	}

	// For plain text, return the text without the context key
	if t.InputType == enum.MimeTypeTextPlain {
		if text := context.TextString(); text != "" {
			return text, nil
		}
	}

	// Otherwise render the context as a JSON string
	return context.JSONString()
}
