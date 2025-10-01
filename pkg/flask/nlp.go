package flask

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
)

// ############################################################################
// "Generation" NLP Metrics Task
// ############################################################################

// NLPMetricsGenerationTask runs NLP metrics for a [models.Generation].
type NLPMetricsGenerationTask struct {
	RunID      ulid.ULID
	flask      *Flask
	generation *models.Generation
}

// Ensure NLPMetricsGenerationTask implements the [radish.Task] interface.
var _ radish.Task = (*NLPMetricsGenerationTask)(nil)

// Runs NLP metrics for a [models.Generation].
func (t *NLPMetricsGenerationTask) Do(ctx context.Context) (err error) {
	// TODO@CO: See AggregateGenerationsTask as a reference implementation.

	// TODO@CO: readability (FKGL and FRE):
	//	* Create a "FKGL" and an "FRE" Metric (2) associated to this Generation's Task
	//	* Initialize the NLP Text for the "Generation.Output" (using default options for now)
	//	* Add both the "FKGL" and "FRE" scores to the Generation Scores map
	//	* Update the Generation in the Store to save the Scores
	//	* Set this task as completed

	return nil
}

// ############################################################################
// "Experiment Run" NLP Metrics Aggregation Task
// ############################################################################

// NLPMetricsExperimentRunTask aggregates the NLP metrics across all
// [models.Generation]s for a given [models.Run] of an [models.Experiment].
type NLPMetricsExperimentRunTask struct {
	RunID ulid.ULID
	flask *Flask
	run   *models.Run
}

// Ensure NLPMetricsExperimentRunTask implements the [radish.Task] interface.
var _ radish.Task = (*NLPMetricsExperimentRunTask)(nil)

// Aggregates the NLP metrics across [models.Generation]s for a given
// [models.Run] of an [models.Experiment].
func (t *NLPMetricsExperimentRunTask) Do(ctx context.Context) (err error) {
	// TODO@CO: See AggregateGenerationsTask as a reference implementation.

	// TODO@CO: aggregate the Generation Scores for this Run:
	//	* For each Generation:
	//	    * Load all of the Metrics associated with it
	//	    * For each Metric Criterion:
	//	    	* (unseen metric) Create the new Metrics that we want for the Run (just the 'mean' for now)
	//	    	* (unseen metric) Create a new stats.Stats to keep track of the aggregated stats for this Metric
	//	    	* (all) Update the stats.Stats with this Metric's Score from the Generation
	//	* Add each of the Run Metrics as a value on the Run.Scores map
	//	* Update the Run in the Store to save the Scores
	//	* Set this task as completed

	return nil
}
