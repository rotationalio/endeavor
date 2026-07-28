/*
Package feedback provides a set of functions and types for performing evaluations of
generations during experiments and to provide feedback.
*/
package evaluation

import (
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

const (
	NullComputedMetricID int16 = iota
	PRCoherenceID
	LexicalDiversityID
	FKReadingEaseID
	FKGradeLevelID
)

// NOTE: any external configuration should be added here.
func init() {
	register(&PromptResponseCoherence{})
	register(&LexicalDiversity{})
	register(&FleschReadingEase{})
	register(&FleschKincaidGradeLevel{})
}

// A computed metric is a system defined evaluation that the user can add to a task to
// evaluate a generation, however unlike feedback metrics that are supplied by the user,
// computed metrics are computed automatically by the system while the experiment is
// running. All computed metrics must implement this interface.
type ComputedMetric interface {
	SystemID() int16                           // The unique id of the system metric (if applicable) to load the computed metric.
	Model() *models.Metric                     // Used to save the metric in the database.
	Score(*models.Generation) (float64, error) // The score for the generation.
}

func Score(metricID int16, generation *models.Generation) (_ float64, err error) {
	if cm, ok := computedMetrics[metricID]; ok {
		return cm.Score(generation)
	}
	return 0.0, errors.Join(errors.ErrUnknownComputedMetric, fmt.Errorf("unknown system id %d", metricID))
}

// Add computed metrics here so that they can be used to evaluate generations.
var (
	computedMetrics = map[int16]ComputedMetric{}
)

func register(cm ComputedMetric) {
	computedMetrics[cm.SystemID()] = cm
}
