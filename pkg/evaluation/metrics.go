/*
Package feedback provides a set of functions and types for performing evaluations of
generations during experiments and to provide feedback.
*/
package evaluation

import "go.rtnl.ai/endeavor/pkg/store/models"

// A computed metric is a system defined evaluation that the user can add to a task to
// evaluate a generation, however unlike feedback metrics that are supplied by the user,
// computed metrics are computed automatically by the system while the experiment is
// running. All computed metrics must implement this interface.
type ComputedMetric interface {
	SystemID() int16                  // The unique id of the system metric (if applicable) to load the computed metric.
	Model() *models.Metric            // Used to save the metric in the database.
	Score(*models.Generation) float64 // The score for the generation.
}
