package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/prompts"
	"go.rtnl.ai/ulid"
)

// A TestCase consists of a set of inputs filled into a prompt template and the
// expected output.
type TestCase struct {
	BaseModel
	TaskID         ulid.ULID       `json:"task_id"`                   // The ID of the task this test case belongs to
	Name           string          `json:"name"`                      // Name of the test case
	InputContext   prompts.Context `json:"input_context"`             // Input context to be filled into the prompt
	InputType      enum.MimeType   `json:"input_type,omitempty"`      // The type of input (e.g. text, json, etc.)
	Attachments    []*File         `json:"attachments,omitempty"`     // Attachments to be included with the test case
	ExpectedOutput string          `json:"expected_output,omitempty"` // Expected output from the prompt in string format
	OutputType     enum.MimeType   `json:"output_type,omitempty"`     // The type of output (e.g. text, json, etc.)
	task           *Task           // The task this test case belongs to
}

func (t *TestCase) SetTask(task *Task) {
	t.TaskID = task.ID
}

func (t *TestCase) Task() (*Task, error) {
	if t.TaskID.IsZero() {
		return nil, errors.ErrMissingAssociation
	}
	return t.task, nil
}

// Represents an uploaded file associated with a test case.
// TODO: Use honu mimetypes
type File struct {
	Name     string        `json:"name"`     // Name of the file
	MimeType enum.MimeType `json:"mimetype"` // MIME type of the file (e.g. text/plain, application/pdf)
	Size     int64         `json:"size"`     // Size of the file in bytes
	Content  []byte        `json:"content"`  // The content of the file in bytes
}
