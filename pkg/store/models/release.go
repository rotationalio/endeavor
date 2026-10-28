package models

import (
	"database/sql"
	"slices"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/gyro/tasks"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

//=============================================================================
// Release
//=============================================================================

// A Release is an immutable, environment-specific deployment snapshot of a task.
type Release struct {
	tidal.BaseModel
	TaskID        ulid.ULID      // The task this release belongs to.
	ExperimentID  ulid.NullULID  // The experiment this release was promoted from.
	EnvironmentID ulid.ULID      // The environment this release is deployed to.
	ProviderID    ulid.NullULID  // Optional provider override for this environment.
	UsageID       ulid.NullULID  // The persisted usage aggregate for this release.
	Version       semver.Version // The semantic version of the release.
	Horizon       fields.JSONB   // The serialized and immutable Horizon invocation state.
	DeployedOn    sql.NullTime   // The time the release was deployed.
	RetiredOn     sql.NullTime   // The time the release was retired.

	// Associations
	Task        *Task
	Experiment  *Experiment
	Environment *Environment

	// TODO: Load these associations when retrieving Release details.
	Provider     *Provider
	Usage        *Usage
	Integrations []*Integration
}

var (
	_ tidal.Model     = (*Release)(nil)
	_ tidal.Preparer  = (*Release)(nil)
	_ tidal.Validator = (*Release)(nil)
)

var releaseFields = [12]string{
	"id",
	"task_id",
	"experiment_id",
	"environment_id",
	"provider_id",
	"usage_id",
	"version",
	"horizon",
	"deployed_on",
	"retired_on",
	"created",
	"modified",
}

// Scan loads a Release from a database row.
func (r *Release) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&r.ID,
		&r.TaskID,
		&r.ExperimentID,
		&r.EnvironmentID,
		&r.ProviderID,
		&r.UsageID,
		&r.Version,
		&r.Horizon,
		&r.DeployedOn,
		&r.RetiredOn,
		&r.Created,
		&r.Modified,
	)
}

// Fields returns the database fields persisted for a Release.
func (r *Release) Fields(_ tidal.Operation) []string {
	return releaseFields[:]
}

// Params returns named database parameters for the requested operation.
func (r *Release) Params(op tidal.Operation) []sql.NamedArg {
	if op == tidal.Update {
		return []sql.NamedArg{
			{Name: "usage_id", Value: r.UsageID},
			{Name: "provider_id", Value: r.ProviderID},
			{Name: "deployed_on", Value: r.DeployedOn},
			{Name: "retired_on", Value: r.RetiredOn},
			{Name: "modified", Value: r.Modified},
			{Name: "id", Value: r.ID},
		}
	}
	return []sql.NamedArg{
		{Name: "id", Value: r.ID},
		{Name: "task_id", Value: r.TaskID},
		{Name: "experiment_id", Value: r.ExperimentID},
		{Name: "environment_id", Value: r.EnvironmentID},
		{Name: "provider_id", Value: r.ProviderID},
		{Name: "usage_id", Value: r.UsageID},
		{Name: "version", Value: r.Version},
		{Name: "horizon", Value: r.Horizon},
		{Name: "deployed_on", Value: r.DeployedOn},
		{Name: "retired_on", Value: r.RetiredOn},
		{Name: "created", Value: r.Created},
		{Name: "modified", Value: r.Modified},
	}
}

// Prepare applies common BaseModel timestamps before persistence.
func (r *Release) Prepare(op tidal.Operation) {
	r.BaseModel.Prepare(op)
}

func (r *Release) Validate(_ tidal.Operation) (err error) {
	return joinValidation(err,
		requireNotZero(r.TaskID, errors.ErrMissingTaskID),
		requireNotZero(r.EnvironmentID, errors.ErrMissingID),
		requireNotZero(r.Version, errors.ErrSemanticVersion),
		requireNotNull(r.Horizon, errors.ErrNoHorizon),
	)
}

// HorizonTask converts the immutable stored snapshot into a Horizon [task.Task].
func (r *Release) HorizonTask() (*task.Task, error) {
	if r == nil {
		return nil, errors.New("release is required")
	}
	if len(r.Horizon) == 0 {
		return nil, errors.ErrNoHorizon
	}

	tsk, err := tasks.DecodeSnapshot(r.Horizon)
	if err != nil {
		return nil, errors.Fmt("decode release %s Horizon snapshot: %w", r.ID, err)
	}
	if tsk == nil {
		return nil, errors.ErrNoHorizon
	}

	tsk.ID = r.ID
	if err := execution.Stamp(tsk, execution.Release); err != nil {
		return nil, errors.Fmt("set release execution policy: %w", err)
	}
	return tsk, nil
}

// Clone returns a new environment-scoped release with immutable deployment state copied.
func (r *Release) Clone(environmentID ulid.ULID) *Release {
	clone := *r
	clone.BaseModel = tidal.BaseModel{}
	clone.EnvironmentID = environmentID
	clone.ProviderID = ulid.NullULID{}
	clone.UsageID = ulid.NullULID{}
	clone.DeployedOn = sql.NullTime{}
	clone.RetiredOn = sql.NullTime{}
	clone.Integrations = nil
	return &clone
}

// IsDeployed reports whether the Release is deployed and not retired.
func (r *Release) IsDeployed() bool {
	return r != nil && r.DeployedOn.Valid && !r.DeployedOn.Time.IsZero() && !r.IsRetired()
}

// IsRetired reports whether the Release has a retirement timestamp.
func (r *Release) IsRetired() bool {
	return r != nil && r.RetiredOn.Valid && !r.RetiredOn.Time.IsZero()
}

// SortReleasesByLiveVersion orders live releases first, then retired (or
// undeployed) releases, with semantic versions descending within each group.
func SortReleasesByLiveVersion(releases []*Release) {
	slices.SortStableFunc(releases, compareReleasesByLiveVersion)
}

func compareReleasesByLiveVersion(a, b *Release) int {
	if a == nil || b == nil {
		switch {
		case a == b:
			return 0
		case a == nil:
			return 1
		default:
			return -1
		}
	}
	if aLive, bLive := a.IsDeployed(), b.IsDeployed(); aLive != bLive {
		if aLive {
			return -1
		}
		return 1
	}
	if c := a.Version.Compare(b.Version); c != 0 {
		return -c
	}
	return 0
}

// Endpoint returns the canonical Horizon endpoint for a deployed release.
func (r *Release) Endpoint() (string, error) {
	endpoint, err := r.horizonEndpoint(&r.Version)
	if err != nil || endpoint == nil {
		return "", err
	}
	return endpoint.String(), nil
}

// EndpointPaths returns handler-relative paths for every versioned release endpoint.
func (r *Release) EndpointPaths() ([]string, error) {
	endpoint, err := r.horizonEndpoint(&r.Version)
	if err != nil || endpoint == nil {
		return nil, err
	}
	return endpoint.RoutePaths(), nil
}

// LatestEndpointPaths returns unversioned handler paths for a deployed release.
func (r *Release) LatestEndpointPaths() ([]string, error) {
	endpoint, err := r.horizonEndpoint(nil)
	if err != nil || endpoint == nil {
		return nil, err
	}
	return endpoint.RoutePaths(), nil
}

// horizonEndpoint builds Horizon endpoint variants for a deployed release.
func (r *Release) horizonEndpoint(version *semver.Version) (*endpoints.Endpoint, error) {
	if !r.IsDeployed() {
		return nil, nil
	}

	route := endpoints.HorizonRoute{
		TaskID:  r.TaskID,
		Version: version,
	}
	if r.Task != nil {
		route.TaskSlug = r.Task.Slug
		route.AgentID = r.Task.AgentID
		if r.Task.Agent != nil {
			route.AgentSlug = r.Task.Agent.Slug
		}
	}
	if r.Environment != nil {
		route.Environment = r.Environment.Slug
	}
	return endpoints.NewHorizon(route)
}

// ExperimentDeployState describes whether an experiment is live and which
// release to retire or re-deploy. A zero LiveReleaseID and RedeployReleaseID
// means the experiment has never been deployed.
type ExperimentDeployState struct {
	Live              bool      // True when the experiment has a live (deployed, not retired) release.
	LiveReleaseID     ulid.ULID // Most recently deployed live release to retire.
	RedeployReleaseID ulid.ULID // Most recently retired release to re-activate when not live.
}

// Compare provides a stable total ordering over all persisted Release fields.
func (r *Release) Compare(other *Release) int {
	if r == nil || other == nil {
		if r == other {
			return 0
		}
		if r == nil {
			return -1
		}
		return 1
	}
	if c := r.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := r.TaskID.Compare(other.TaskID); c != 0 {
		return c
	}
	if c := CompareNullULID(r.ExperimentID, other.ExperimentID); c != 0 {
		return c
	}
	if c := r.EnvironmentID.Compare(other.EnvironmentID); c != 0 {
		return c
	}
	if c := CompareNullULID(r.ProviderID, other.ProviderID); c != 0 {
		return c
	}
	if c := CompareNullULID(r.UsageID, other.UsageID); c != 0 {
		return c
	}
	if c := r.Version.Compare(other.Version); c != 0 {
		return c
	}
	if c := CompareJSONB(r.Horizon, other.Horizon); c != 0 {
		return c
	}
	if c := CompareNullTime(r.DeployedOn, other.DeployedOn); c != 0 {
		return c
	}
	if c := CompareNullTime(r.RetiredOn, other.RetiredOn); c != 0 {
		return c
	}
	if c := r.Created.Compare(other.Created); c != 0 {
		return c
	}
	return r.Modified.Compare(other.Modified)
}

// Equal reports whether two Release values are field-for-field identical.
func (r *Release) Equal(other *Release) bool {
	if r == nil || other == nil {
		return r == other
	}
	return r.Compare(other) == 0
}

// Resource identifies the store resource represented by a Release.
func (t *Release) Resource() resource.Resource {
	return resource.Release
}

//=============================================================================
// ReleaseIntegration
//=============================================================================

// ReleaseIntegration snapshots an integration association for a Release.
type ReleaseIntegration struct {
	ReleaseID     ulid.ULID
	IntegrationID ulid.ULID
	Created       fields.Timestamp
}

var (
	_ tidal.Model    = (*ReleaseIntegration)(nil)
	_ tidal.Preparer = (*ReleaseIntegration)(nil)
)

var releaseIntegrationFields = [3]string{"release_id", "integration_id", "created"}

// Scan loads a ReleaseIntegration from a database row.
func (r *ReleaseIntegration) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(&r.ReleaseID, &r.IntegrationID, &r.Created)
}

// Fields returns the database fields persisted for a ReleaseIntegration.
func (r *ReleaseIntegration) Fields(_ tidal.Operation) []string {
	return releaseIntegrationFields[:]
}

// Params returns named database parameters for a ReleaseIntegration.
func (r *ReleaseIntegration) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "release_id", Value: r.ReleaseID},
		{Name: "integration_id", Value: r.IntegrationID},
		{Name: "created", Value: r.Created},
	}
}

// Prepare initializes the association timestamp before insertion.
func (r *ReleaseIntegration) Prepare(op tidal.Operation) {
	if op == tidal.Create && r.Created.IsZero() {
		r.Created = fields.TimeNow()
	}
}

// Compare provides a stable total ordering over all persisted ReleaseIntegration fields.
func (r *ReleaseIntegration) Compare(other *ReleaseIntegration) int {
	if r == nil || other == nil {
		if r == other {
			return 0
		}
		if r == nil {
			return -1
		}
		return 1
	}
	if c := r.ReleaseID.Compare(other.ReleaseID); c != 0 {
		return c
	}
	if c := r.IntegrationID.Compare(other.IntegrationID); c != 0 {
		return c
	}
	return r.Created.Compare(other.Created)
}

// Equal reports whether two ReleaseIntegration values are field-for-field identical.
func (r *ReleaseIntegration) Equal(other *ReleaseIntegration) bool {
	if r == nil || other == nil {
		return r == other
	}
	return r.Compare(other) == 0
}
