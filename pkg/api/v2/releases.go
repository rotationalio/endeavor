package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

//============================================================================
// Releases
//============================================================================

// Release describes a task deployment.
type Release struct {
	DTO
	TaskID        ulid.ULID      `json:"task_id,omitzero"`
	ExperimentID  ulid.ULID      `json:"experiment_id,omitzero"`
	EnvironmentID ulid.ULID      `json:"environment_id,omitzero"`
	ProviderID    ulid.ULID      `json:"provider_id,omitzero"`
	Version       semver.Version `json:"version"`
	Status        string         `json:"status"`
	DeployedOn    time.Time      `json:"deployed_on,omitzero"`
	IsDeployed    bool           `json:"is_deployed"`
	RetiredOn     time.Time      `json:"retired_on,omitzero"`
	IsRetired     bool           `json:"is_retired"`

	// Associated objects that may be available
	Task        *Task        `json:"task,omitempty"`
	Experiment  *Experiment  `json:"experiment,omitempty"`
	Environment *Environment `json:"environment,omitempty"`
	Endpoint    string       `json:"endpoint,omitempty"`
}

// ReleaseList is the paginated list response for releases.
type ReleaseList struct {
	Page     *paging.Page `json:"page"`
	Releases []*Release   `json:"releases"`
}

// ReleaseListQuery contains filters for listing Releases.
type ReleaseListQuery struct {
	paging.PageQuery
	TaskID        ulid.ULID `form:"task_id,parser=encoding.TextUnmarshaler"`
	EnvironmentID ulid.ULID `form:"environment_id,parser=encoding.TextUnmarshaler"`
	ExperimentID  ulid.ULID `form:"experiment_id,parser=encoding.TextUnmarshaler"`
	Version       string    `form:"version"`
	Deployed      *bool     `form:"deployed"`
	Retired       *bool     `form:"retired"`
}

// ReleasesOptions contains experiments and environments available for Release creation.
type ReleasesOptions struct {
	TaskID string `json:"task_id"`
	// Optional ExperimentID to allow an Experiment detail page to identify itself for deployment.
	ExperimentID string         `json:"experiment_id,omitempty"`
	Experiments  []*Experiment  `json:"experiments"`
	Environments []*Environment `json:"environments"`
	// NextVersion is the suggested semantic version for a new release: one
	// minor above the task's highest existing version (live or retired), or
	// 1.0.0 when the task has never been deployed.
	NextVersion string `json:"next_version,omitempty"`
}

// NewRelease converts a store Release model to its API representation.
func NewRelease(v *models.Release) *Release {
	if v == nil {
		return nil
	}

	out := &Release{
		DTO:           DTO{ID: v.ID, Created: v.Created.Time(), Modified: v.Modified.Time()},
		TaskID:        v.TaskID,
		ExperimentID:  ulidValue(v.ExperimentID),
		EnvironmentID: v.EnvironmentID,
		ProviderID:    ulidValue(v.ProviderID),
		Version:       v.Version,
		Status:        releaseStatus(v),
		IsDeployed:    v.IsDeployed(),
		IsRetired:     v.IsRetired(),
		Task:          NewTask(v.Task),
		Experiment:    NewExperiment(v.Experiment),
		Environment:   NewEnvironment(v.Environment),
	}
	if v.DeployedOn.Valid && !v.DeployedOn.Time.IsZero() {
		out.DeployedOn = v.DeployedOn.Time
	}
	if v.IsRetired() {
		out.RetiredOn = v.RetiredOn.Time
	}

	return out
}

// Returns a descriptive status string for the release.
func releaseStatus(r *models.Release) string {
	switch {
	case r.IsRetired():
		return "Retired"
	case r.IsDeployed():
		return "Live"
	default:
		return "Not deployed"
	}
}

// URL returns the API URL for the Release.
func (t *Release) URL(deleted bool) string {
	switch {
	case deleted && !t.ID.IsZero():
		return "/v2/releases/" + t.ID.String()
	case !t.ID.IsZero():
		return "/v2/releases/" + t.ID.String()
	default:
		return "#undef"
	}
}

// Return the endpoint if this release is currently deployed.
func (t *Release) EndpointURL() string {
	if !t.IsDeployed {
		return ""
	}

	// Construct the horizon route from the release.
	route := endpoints.HorizonRoute{
		TaskID:  t.TaskID,
		Version: &t.Version,
	}

	if t.Task != nil {
		route.AgentID = t.Task.AgentID
	}

	if t.Environment != nil {
		route.Environment = t.Environment.Slug
	}

	if endpoint, err := endpoints.NewHorizon(route); err == nil {
		return endpoint.String()
	} else {
		fmt.Println(err)
	}

	return ""
}

// NewReleaseList converts store Release models to a paginated API response.
func NewReleaseList(versions []*models.Release, query *paging.PageQuery) *ReleaseList {
	if query == nil {
		query = &paging.PageQuery{}
	}
	out := &ReleaseList{
		Page:     paging.NewPage(query),
		Releases: make([]*Release, 0, len(versions)),
	}
	for _, v := range versions {
		if v == nil {
			continue
		}
		out.Releases = append(out.Releases, NewRelease(v))
	}
	return out
}

//============================================================================
// Release Forms
//============================================================================

// ReleaseCreateForm allows the front end to create a new Release in the specified environment(s).
type ReleaseCreateForm struct {
	Task         string   `json:"task_id,omitempty"`
	Experiment   string   `json:"experiment_id"` // The ULID or slug of the experiment to deploy.
	Environments []string `json:"environments"`  // The ULIDs or slugs of the environments to deploy the Release to.
	Version      string   `json:"version"`       // The semantic version of the Release to deploy.
}

// ReleasePatchForm contains mutable Release deployment metadata.
type ReleasePatchForm struct {
	ProviderID *string    `json:"provider_id,omitempty"`
	DeployedOn *time.Time `json:"deployed_on,omitempty"`
	RetiredOn  *time.Time `json:"retired_on,omitempty"`
}

// ReleaseTestForm contains context for testing a deployed release.
type ReleaseTestForm struct {
	Input string `json:"input"`
}

type ReleaseTestResponse struct {
	Output string `json:"output"`
}

func (f *ReleaseTestForm) Normalize() {
	f.Input = strings.TrimSpace(f.Input)
}

func (f *ReleaseTestForm) Validate() (err error) {
	f.Normalize()
	if f.Input == "" {
		return errors.MissingField("input")
	}
	return nil
}

func (f *ReleaseTestForm) MarshalJSON() ([]byte, error) {
	raw := []byte(f.Input)
	if json.Valid(raw) {
		return raw, nil
	}
	return json.Marshal(map[string]string{
		"context": f.Input,
	})
}

// ReleaseUpdateForm is the PUT form for Release metadata.
type ReleaseUpdateForm = ReleasePatchForm

// HasChanges reports whether an update form contains at least one mutable field.
func (f *ReleasePatchForm) HasChanges() bool {
	return f != nil && (f.ProviderID != nil || f.DeployedOn != nil || f.RetiredOn != nil)
}

// Merge applies supplied deployment metadata onto a stored Release.
func (f *ReleasePatchForm) Merge(release *models.Release) error {
	if f == nil || release == nil {
		return nil
	}
	if f.ProviderID != nil {
		if *f.ProviderID == "" {
			release.ProviderID = ulid.NullULID{}
		} else {
			providerID, err := ulid.Parse(*f.ProviderID)
			if err != nil {
				return err
			}
			release.ProviderID = ulid.NullULID{ULID: providerID, Valid: true}
		}
	}
	if f.DeployedOn != nil {
		release.DeployedOn = sql.NullTime{Time: *f.DeployedOn, Valid: true}
	}
	if f.RetiredOn != nil {
		release.RetiredOn = sql.NullTime{Time: *f.RetiredOn, Valid: true}
	}
	return nil
}

// Update replaces mutable deployment metadata on a stored Release.
func (f *ReleasePatchForm) Update(release *models.Release) error {
	if f == nil || release == nil {
		return nil
	}
	if f.ProviderID == nil || *f.ProviderID == "" {
		release.ProviderID = ulid.NullULID{}
	} else {
		providerID, err := ulid.Parse(*f.ProviderID)
		if err != nil {
			return err
		}
		release.ProviderID = ulid.NullULID{ULID: providerID, Valid: true}
	}
	if f.DeployedOn == nil {
		release.DeployedOn = sql.NullTime{}
	} else {
		release.DeployedOn = sql.NullTime{Time: *f.DeployedOn, Valid: true}
	}
	if f.RetiredOn == nil {
		release.RetiredOn = sql.NullTime{}
	} else {
		release.RetiredOn = sql.NullTime{Time: *f.RetiredOn, Valid: true}
	}
	return nil
}

// ReleaseCloneForm contains the destination environments for cloning a Release.
type ReleaseCloneForm struct {
	Environments []string `json:"environments"`
}

// Normalize trims destination environment identifiers.
func (f *ReleaseCloneForm) Normalize() {
	for i, environment := range f.Environments {
		f.Environments[i] = strings.TrimSpace(environment)
	}
}

// Validate checks the destination environment identifiers for cloning.
func (f *ReleaseCloneForm) Validate() (err error) {
	f.Normalize()
	if len(f.Environments) == 0 {
		return errors.MissingField("environments")
	}
	for i, environment := range f.Environments {
		if ferr := ValidateIdentifier("environments", environment); ferr != nil {
			err = errors.ValidationError(err, ferr.SubfieldArray("environments", i))
		}
	}
	return err
}

// EnvironmentsIDs resolves destination environment identifiers as ULIDs or slugs.
func (f *ReleaseCloneForm) EnvironmentsIDs() (out []any, herr *errors.HTTPError) {
	out = make([]any, 0, len(f.Environments))
	for _, environment := range f.Environments {
		if uid, err := ulid.Parse(environment); err == nil {
			out = append(out, uid)
			continue
		}
		if err := slugify.Validate(environment); err == nil {
			out = append(out, environment)
			continue
		}
		return nil, Error(http.StatusNotFound, errors.ErrNotFound, "unknown identifier for environment")
	}
	return out, nil
}

// Normalize trims identifiers and the semantic version supplied in the form.
func (f *ReleaseCreateForm) Normalize() {
	f.Task = strings.TrimSpace(f.Task)
	f.Experiment = strings.TrimSpace(f.Experiment)
	for i, env := range f.Environments {
		f.Environments[i] = strings.TrimSpace(env)
	}
	f.Version = strings.TrimSpace(f.Version)
}

// Model converts the form and resolved identifiers into a store Release model.
// Call [ReleaseCreateForm.Validate] before using this method, or the [Release.Version]
// may be invalid.
func (f *ReleaseCreateForm) Model(taskID, experimentID, environmentID ulid.ULID) *models.Release {
	out := &models.Release{
		TaskID:        taskID,
		ExperimentID:  ulid.NullULID{ULID: experimentID, Valid: true},
		EnvironmentID: environmentID,
	}
	out.Version, _ = semver.Parse(f.Version)
	return out
}

// Validate checks the required identifiers and semantic version for Release creation.
func (f *ReleaseCreateForm) Validate() (err error) {
	f.Normalize()

	err = errors.ValidationError(err, ValidateIdentifier("task_id", f.Task))
	err = errors.ValidationError(err, ValidateIdentifier("experiment_id", f.Experiment))

	if len(f.Environments) == 0 {
		err = errors.ValidationError(err, errors.MissingField("environments"))
	} else {
		for i, env := range f.Environments {
			if ferr := ValidateIdentifier("environments", env); ferr != nil {
				err = errors.ValidationError(err, ferr.SubfieldArray("environments", i))
			}
		}
	}

	if f.Version == "" {
		err = errors.ValidationError(err, errors.MissingField("version"))
	} else if _, ferr := semver.Parse(f.Version); ferr != nil {
		err = errors.ValidationError(err, errors.IncorrectField("version", "must be a valid semantic version"))
	}

	return err
}

// ExperimentID resolves the experiment identifier as a ULID or slug.
func (f *ReleaseCreateForm) ExperimentID() (any, *errors.HTTPError) {
	if uid, err := ulid.Parse(f.Experiment); err == nil {
		return uid, nil
	}

	if err := slugify.Validate(f.Experiment); err == nil {
		return f.Experiment, nil
	}

	return nil, Error(http.StatusNotFound, errors.ErrNotFound, "unknown identifier for experiment")
}

// TaskID resolves the task identifier as a ULID or slug.
func (f *ReleaseCreateForm) TaskID() (any, *errors.HTTPError) {
	if uid, err := ulid.Parse(f.Task); err == nil {
		return uid, nil
	}
	if err := slugify.Validate(f.Task); err == nil {
		return f.Task, nil
	}
	return nil, Error(http.StatusNotFound, errors.ErrNotFound, "unknown identifier for task")
}

// EnvironmentsIDs resolves each environment identifier as a ULID or slug.
func (f *ReleaseCreateForm) EnvironmentsIDs() (out []any, herr *errors.HTTPError) {
	out = make([]any, 0, len(f.Environments))
	for _, env := range f.Environments {
		if uid, err := ulid.Parse(env); err == nil {
			out = append(out, uid)
			continue
		}

		if err := slugify.Validate(env); err == nil {
			out = append(out, env)
			continue
		}

		return nil, Error(http.StatusNotFound, errors.ErrNotFound, "unknown identifier for environment")
	}

	return out, nil
}
