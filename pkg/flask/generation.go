package flask

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
)

// A generation task executes an inference request for a given run and test case and
// saves the result to the database. After the inference is successfully completed,
// the experiment is updated with the current status of the run.
type GenerationTask struct {
	RunID      ulid.ULID
	TestCaseID ulid.ULID
	LLM        *models.LLM
}

// Ensure GenerationTask implements the radish.Task interface.
var _ radish.Task = (*GenerationTask)(nil)

func (t *GenerationTask) Do(ctx context.Context) error {
	return nil
}
