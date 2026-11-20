package api

import (
	"database/sql"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
	"go.rtnl.ai/x/semver"
	"go.rtnl.ai/x/validation"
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
	Usage       *Usage       `json:"usage,omitempty"`

	// Input capabilities of the release, taken from its experiment.
	HasInputContext bool     `json:"has_input_context"`         // true if the experiment has an input context type
	InputMimeTypes  []string `json:"input_mimetypes,omitempty"` // attachment media types accepted for the input modality
}

// ReleaseList is the paginated list response for releases.
type ReleaseList struct {
	Page     *paging.Page `json:"page"`
	Releases []*Release   `json:"releases"`
}

// ReleaseListQuery contains filters for listing Releases. Singular IDs and ID
// lists will be merged. If an exact Version is set, then the min/max version
// filtering will be ignored.
type ReleaseListQuery struct {
	paging.PageQuery

	AgentID       ulid.ULID `form:"agent_id,parser=encoding.TextUnmarshaler"`
	TaskID        ulid.ULID `form:"task_id,parser=encoding.TextUnmarshaler"`
	EnvironmentID ulid.ULID `form:"environment_id,parser=encoding.TextUnmarshaler"`
	ExperimentID  ulid.ULID `form:"experiment_id,parser=encoding.TextUnmarshaler"`

	AgentIDs       []ulid.ULID `form:"agent_ids,parser=encoding.TextUnmarshaler"`
	TaskIDs        []ulid.ULID `form:"task_ids,parser=encoding.TextUnmarshaler"`
	EnvironmentIDs []ulid.ULID `form:"environment_ids,parser=encoding.TextUnmarshaler"`
	ExperimentIDs  []ulid.ULID `form:"experiment_ids,parser=encoding.TextUnmarshaler"`

	Version    string `form:"version"`
	VersionMin string `form:"version_min"`
	VersionMax string `form:"version_max"`

	CreatedAfter   time.Time `form:"created_after"`
	CreatedBefore  time.Time `form:"created_before"`
	ModifiedAfter  time.Time `form:"modified_after"`
	ModifiedBefore time.Time `form:"modified_before"`

	Deployed       *bool     `form:"deployed"`
	DeployedAfter  time.Time `form:"deployed_after"`
	DeployedBefore time.Time `form:"deployed_before"`

	Retired       *bool     `form:"retired"`
	RetiredAfter  time.Time `form:"retired_after"`
	RetiredBefore time.Time `form:"retired_before"`
}

// Filter converts Release list query parameters into a database filter.
func (q *ReleaseListQuery) Filter(defaultOrder ...string) *filter.Filter {
	f := q.PageQuery.Filter(defaultOrder...)

	// Merge singular and plural identifiers, removing duplicates.
	q.AgentIDs = mergeIDs(q.AgentID, q.AgentIDs)
	q.TaskIDs = mergeIDs(q.TaskID, q.TaskIDs)
	q.EnvironmentIDs = mergeIDs(q.EnvironmentID, q.EnvironmentIDs)
	q.ExperimentIDs = mergeIDs(q.ExperimentID, q.ExperimentIDs)

	// TODO: add AgentIDs filter once we can do a subquery with tidal.Filter

	if len(q.TaskIDs) > 0 {
		f = f.And("task_id", filter.In, q.TaskIDs)
	}
	if len(q.EnvironmentIDs) > 0 {
		f = f.And("environment_id", filter.In, q.EnvironmentIDs)
	}
	if len(q.ExperimentIDs) > 0 {
		f = f.And("experiment_id", filter.In, q.ExperimentIDs)
	}

	// Versions filtering; if we have a version, use equality, otherwise use range
	if q.Version != "" {
		f = f.And("version", filter.Eq, q.Version)
	} else {
		if q.VersionMin != "" {
			if version, err := semver.Parse(q.VersionMin); err == nil {
				f = f.And("version", filter.Gte, version)
			}
		}
		if q.VersionMax != "" {
			if version, err := semver.Parse(q.VersionMax); err == nil {
				f = f.And("version", filter.Lte, version)
			}
		}
	}

	// Created/modified timestamp filtering
	if !q.CreatedAfter.IsZero() {
		f = f.And("created", filter.Gte, q.CreatedAfter)
	}
	if !q.CreatedBefore.IsZero() {
		f = f.And("created", filter.Lte, q.CreatedBefore)
	}
	if !q.ModifiedAfter.IsZero() {
		f = f.And("modified", filter.Gte, q.ModifiedAfter)
	}
	if !q.ModifiedBefore.IsZero() {
		f = f.And("modified", filter.Lte, q.ModifiedBefore)
	}

	// Deployed state and timestamp filtering
	if q.Deployed != nil {
		if *q.Deployed {
			f = f.And("deployed_on", tidal.IsNot, tidal.Null)
		} else {
			f = f.And("deployed_on", tidal.Is, tidal.Null)
		}
	}
	if !q.DeployedAfter.IsZero() {
		f = f.And("deployed_on", filter.Gte, q.DeployedAfter)
	}
	if !q.DeployedBefore.IsZero() {
		f = f.And("deployed_on", filter.Lte, q.DeployedBefore)
	}

	// Retired state and timestamp filtering
	if q.Retired != nil {
		if *q.Retired {
			f = f.And("retired_on", tidal.IsNot, tidal.Null)
		} else {
			f = f.And("retired_on", tidal.Is, tidal.Null)
		}
	}
	if !q.RetiredAfter.IsZero() {
		f = f.And("retired_on", filter.Gte, q.RetiredAfter)
	}
	if !q.RetiredBefore.IsZero() {
		f = f.And("retired_on", filter.Lte, q.RetiredBefore)
	}

	return f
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

// TaskSandboxOptions holds live release choices for sandbox testing.
// Each Release option value is the release ID used by POST /v2/releases/:id/test.
type TaskSandboxOptions struct {
	TaskID   string     `json:"task_id"`
	Releases []*Release `json:"releases,omitempty"`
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
		Usage:         NewUsage(v.Usage),
	}
	if v.DeployedOn.Valid && !v.DeployedOn.Time.IsZero() {
		out.DeployedOn = v.DeployedOn.Time
	}
	if v.IsRetired() {
		out.RetiredOn = v.RetiredOn.Time
	}
	if out.Experiment != nil {
		out.HasInputContext = out.Experiment.ContextType != ""
		out.InputMimeTypes = InputMimeTypes(out.Experiment.InputModality, out.Experiment.ContextType)
	}

	return out
}

// InputMimeTypes returns the attachment media types accepted for each modality set
// in the input modality. Text attachments accept any text type when no context type
// is configured, otherwise they accept the configured context type. Modalities without
// a known attachment type contribute nothing.
func InputMimeTypes(m modality.Modality, contextType string) []string {
	var out []string
	if m.IsText() {
		if contextType == "" {
			out = append(out, string(mime.TextAll))
		} else {
			out = append(out, contextType)
		}
	}
	if m.IsImage() {
		out = append(out, string(mime.ImageAll))
	}
	if m.IsAudio() {
		out = append(out, string(mime.AudioAll))
	}
	if m.IsVideo() {
		out = append(out, string(mime.VideoAll))
	}
	if m.IsDocument() {
		out = append(out, string(mime.ApplicationAll))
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
// Release Inputs
//============================================================================

// ReleaseCreate contains the fields for creating a Release in the specified environments.
type ReleaseCreate struct {
	Task         string   `json:"task_id"`
	Experiment   string   `json:"experiment_id"` // The ULID or slug of the experiment to deploy.
	Environments []string `json:"environments"`  // The ULIDs or slugs of the environments to deploy the Release to.
	Version      string   `json:"version"`       // The semantic version of the Release to deploy.
}

// ReleaseTestForm contains context for testing a deployed release.
type ReleaseTestForm struct {
	Input       string                  `json:"input"`
	Attachments []*multipart.FileHeader `json:"-"` // multipart requests only
}

type ReleaseTestResponse struct {
	OutputText string `json:"output_text,omitempty"`
	Error      string `json:"error,omitempty"`
}

func (f *ReleaseTestForm) Normalize() {
	f.Input = strings.TrimSpace(f.Input)
}

func (f *ReleaseTestForm) Validate() (err error) {
	f.Normalize()
	if f.Input == "" && len(f.Attachments) == 0 {
		return validation.Missing("input")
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

// ReleaseUpdate contains mutable Release deployment metadata for PUT and PATCH requests.
type ReleaseUpdate struct {
	ProviderID *string    `json:"provider_id,omitempty"`
	DeployedOn *time.Time `json:"deployed_on,omitempty"`
	RetiredOn  *time.Time `json:"retired_on,omitempty"`
}

// HasChanges reports whether at least one mutable field was supplied.
func (f *ReleaseUpdate) HasChanges() bool {
	return f != nil && (f.ProviderID != nil || f.DeployedOn != nil || f.RetiredOn != nil)
}

// Patch applies only the supplied deployment metadata to a stored Release.
func (f *ReleaseUpdate) Patch(release *models.Release) error {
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

// Put replaces mutable deployment metadata on a stored Release.
func (f *ReleaseUpdate) Put(release *models.Release) error {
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
		return validation.Missing("environments")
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
func (f *ReleaseCreate) Normalize() {
	f.Task = strings.TrimSpace(f.Task)
	f.Experiment = strings.TrimSpace(f.Experiment)
	for i, env := range f.Environments {
		f.Environments[i] = strings.TrimSpace(env)
	}
	f.Version = strings.TrimSpace(f.Version)
}

// Model returns a store Release model populated by the given identifiers, which
// must be resolved from the slug or ULID strings from the [ReleaseCreate]
// model. Call [ReleaseCreate.Validate] before using this method, or the
// [Release.Version] may be invalid.
func (f *ReleaseCreate) Model(taskID, experimentID, environmentID ulid.ULID) *models.Release {
	out := &models.Release{
		TaskID:        taskID,
		ExperimentID:  ulid.NullULID{ULID: experimentID, Valid: true},
		EnvironmentID: environmentID,
	}
	out.Version, _ = semver.Parse(f.Version)
	return out
}

// Validate checks the required identifiers and semantic version for Release creation.
func (f *ReleaseCreate) Validate() (err error) {
	f.Normalize()

	err = errors.ValidationError(err, ValidateIdentifier("task_id", f.Task))
	err = errors.ValidationError(err, ValidateIdentifier("experiment_id", f.Experiment))

	if len(f.Environments) == 0 {
		err = validation.Error(err, validation.Missing("environments"))
	} else {
		for i, env := range f.Environments {
			if ferr := ValidateIdentifier("environments", env); ferr != nil {
				err = errors.ValidationError(err, ferr.SubfieldArray("environments", i))
			}
		}
	}

	if f.Version == "" {
		err = validation.Error(err, validation.Missing("version"))
	} else if _, ferr := semver.Parse(f.Version); ferr != nil {
		err = validation.Error(err, validation.Incorrect("version", "must be a valid semantic version"))
	}

	return err
}

// ExperimentID resolves the experiment identifier as a ULID or slug.
func (f *ReleaseCreate) ExperimentID() (any, *errors.HTTPError) {
	if uid, err := ulid.Parse(f.Experiment); err == nil {
		return uid, nil
	}

	if err := slugify.Validate(f.Experiment); err == nil {
		return f.Experiment, nil
	}

	return nil, Error(http.StatusNotFound, errors.ErrNotFound, "unknown identifier for experiment")
}

// TaskID resolves the task identifier as a ULID or slug.
func (f *ReleaseCreate) TaskID() (any, *errors.HTTPError) {
	if uid, err := ulid.Parse(f.Task); err == nil {
		return uid, nil
	}
	if err := slugify.Validate(f.Task); err == nil {
		return f.Task, nil
	}
	return nil, Error(http.StatusNotFound, errors.ErrNotFound, "unknown identifier for task")
}

// EnvironmentsIDs resolves each environment identifier as a ULID or slug.
func (f *ReleaseCreate) EnvironmentsIDs() (out []any, herr *errors.HTTPError) {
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
