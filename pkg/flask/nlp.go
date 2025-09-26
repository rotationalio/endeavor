package flask

import (
	"context"

	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
)

// TODO: @ChrisOkuda -- you can implement this task to compute NLP metrics.
// See AggregateGenerationsTask as a reference implementation.
type NLPMetricsTask struct {
	RunID ulid.ULID
	flask *Flask
}

// Ensure NLPMetricsTask implements the radish.Task interface.
var _ radish.Task = (*NLPMetricsTask)(nil)

// Execute the NLP metrics task.
func (t *NLPMetricsTask) Do(ctx context.Context) (err error) {
	return nil
}
