package models

import (
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/media"
	"go.rtnl.ai/ulid"
)

// A TestCase consists of a set of inputs filled into a prompt template and the
// expected output.
type TestCase struct {
	BaseModel
	TaskID       ulid.ULID       `json:"task_id"`               // The ID of the task this test case belongs to
	Name         string          `json:"name"`                  // Name of the test case
	InputContext horizon.Context `json:"input_context"`         // Input context to be filled into the prompt
	InputType    media.Type      `json:"input_type,omitempty"`  // The type of input (e.g. text, json, etc.)
	Expected     string          `json:"expected,omitempty"`    // Expected output from the prompt in string format
	OutputType   media.Type      `json:"output_type,omitempty"` // The type of output (e.g. text, json, etc.)
	task         *Task           // The task this test case belongs to
}

type TestCasePage struct {
	Page
	TestCases []*TestCase
}

var _ Model = (*TestCase)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (t *TestCase) Scan(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.TaskID,
		&t.Name,
		&t.InputContext,
		&t.InputType,
		&t.Expected,
		&t.OutputType,
		&t.Created,
		&t.Modified,
	)
}

func (t *TestCase) Params() []any {
	return []any{
		t.ID,
		t.TaskID,
		t.Name,
		t.InputContext,
		t.InputType,
		t.Expected,
		t.OutputType,
		t.Created,
		t.Modified,
	}
}

func (t *TestCase) UpdateParams() []any {
	return []any{
		t.Name,
		t.InputContext,
		t.InputType,
		t.Expected,
		t.OutputType,
		t.Modified,
		t.ID,
	}
}

//===========================================================================
// Associations
//===========================================================================

func (t *TestCase) SetTask(task *Task) {
	t.TaskID = task.ID
}

func (t *TestCase) Task() (*Task, error) {
	if t.TaskID.IsZero() {
		return nil, errors.ErrMissingAssociation
	}
	return t.task, nil
}
