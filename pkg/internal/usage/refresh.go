package usage

import "go.rtnl.ai/endeavor/pkg/store/resource"

// Refreshes (asynchronously) the root resource's usage statistics by updating
// its decendant tree (children, children's children, etc.) from the leaf
// nodes up to the selected root resource. The boundary value is the lowest
// level on this tree to re-calculate for (not included). The root and boundary
// resources may only be of the types [resource.Agent] (only for root),
// [resource.Task], [resource.Experiment], or [resource.Generation] (only
// for boundary). Incorrect resource inputs will return [errors.ErrInvalidResource].
// A nil root resource will refresh the global usage statistics. Returns the
// job queue's taskID in case the caller wishes to look up the results.
//
// NOTE: this method may lock multiple rows or the whole usages table,
// depending on the root and boundary scope.
//
// Examples:
//   - Root: [resource.Agent]
//     Boundary: [resource.Task]
//     Result: refreshes only the root [resource.Agent]
//   - Root: [resource.Agent]
//     Boundary: [resource.Generation]
//     Result: refreshes the root [resource.Agent] and all [resource.Task] and
//     [resource.Experiment] resources below it
//   - Root: [resource.Task]
//     Boundary: [resource.Generation]
//     Result: refreshes the root [resource.Task] and all [resource.Experiment]
//     resources below it
//   - Root: nil
//     Boundary: [resource.Generation]
//     Result: refreshes all usage statistics
//   - Root: [resource.Generation]
//     Boundary: any
//     Result: returns [errors.ErrInvalidResource]
//   - Root: [resource.Agent]
//     Boundary: [resource.Agent]
//     Result: returns [errors.ErrInvalidResource]
type Refresher interface {
	RefreshUsage(root *resource.Reference, boundary resource.Resource) (taskID int64, err error)
}
