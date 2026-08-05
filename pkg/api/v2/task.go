package api

import (
	"net/http"
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

//============================================================================
// Task Definition
//============================================================================

type Task struct {
	DTO
	Name        string         `json:"name"`                   // required field
	Slug        string         `json:"slug"`                   // optional field, computed from name if omitted
	Agent       string         `json:"agent,omitzero"`         // readonly field
	Description string         `json:"description"`            // required field
	Status      enum.TaskState `json:"status"`                 // readonly field
	BAO         *BAO           `json:"bao,omitempty,omitzero"` // field currently unused
	Counts      *TaskCounts    `json:"counts,omitempty"`       // readonly field
	Metrics     []*Metric      `json:"metrics,omitempty"`      // optional field on create to directly assign metrics; readonly on update.
	Usage       *Usage         `json:"usage,omitempty"`        // readonly field
}

type TaskCounts struct {
	VersionCount    int64 `json:"versions"`
	ExperimentCount int64 `json:"experiments"`
	TestCaseCount   int64 `json:"testcases"`
	MetricCount     int64 `json:"metrics"`
}

type TaskList struct {
	Page  *paging.Page `json:"page"`
	Tasks []*Task      `json:"tasks"`
}

type TaskListQuery struct {
	paging.PageQuery
}

func NewTask(t *models.Task) *Task {
	if t == nil {
		return nil
	}

	out := &Task{
		DTO:         DTO{ID: t.ID, Created: t.Created.Time(), Modified: t.Modified.Time()},
		Name:        t.Name,
		Slug:        t.Slug,
		Agent:       t.Agent,
		Description: stringValue(t.Description),
		Status:      t.Status,
		BAO:         NewBAO(t.BAO),
		Usage:       NewUsage(t.Usage),
	}

	if t.Info != nil {
		out.Counts = &TaskCounts{
			VersionCount:    t.Info.VersionCount.Int64,
			ExperimentCount: t.Info.ExperimentCount.Int64,
			TestCaseCount:   t.Info.TestCaseCount.Int64,
			MetricCount:     t.Info.MetricCount.Int64,
		}
	}
	return out
}

func NewTaskList(tasks []*models.Task, query *paging.PageQuery) *TaskList {
	out := &TaskList{
		Page:  paging.NewPage(query),
		Tasks: make([]*Task, 0, len(tasks)),
	}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		out.Tasks = append(out.Tasks, NewTask(t))
	}
	return out
}

func (t *Task) URL(deleted bool) string {
	switch {
	case deleted && !t.ID.IsZero():
		return "/v2/tasks/" + t.ID.String()
	case t.Slug != "":
		return "/v2/tasks/" + t.Slug
	case !t.ID.IsZero():
		return "/v2/tasks/" + t.ID.String()
	default:
		return "#undef"
	}
}

func (t *Task) Model() (out *models.Task, err error) {
	if t == nil {
		return nil, nil
	}

	t.Normalize()

	// NOTE: id, created, and modified are always read-fields; no need to set them here.
	out = &models.Task{
		Name:        t.Name,
		Slug:        t.Slug,
		Description: nullString(t.Description),
		Metrics:     make([]*models.Metric, 0, len(t.Metrics)),
	}

	if out.BAO, err = t.BAO.Model(); err != nil {
		return nil, err
	}

	for _, m := range t.Metrics {
		var metric *models.Metric
		if metric, err = m.Model(); err != nil {
			return nil, err
		}
		out.Metrics = append(out.Metrics, metric)
	}

	return out, nil
}

// Check the business rules for a task that is sent to the API.
func (t *Task) Validate(method string) (err error) {
	t.Normalize()
	err = t.DTO.Validate(method)

	// Name and Description are required.
	if t.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if t.Description == "" {
		err = errors.ValidationError(err, errors.MissingField("description"))
	}

	// Validate the slug if provided, otherwise it will be auto-generated
	if t.Slug != "" {
		if verr := slugify.Validate(t.Slug); verr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("slug", verr.Error()))
		}
	}

	// The agent and status should be read-only fields.
	if t.Agent != "" {
		err = errors.ValidationError(err, errors.ReadOnlyField("agent"))
	}
	if t.Status != enum.TaskStateUnknown {
		err = errors.ValidationError(err, errors.ReadOnlyField("status"))
	}

	// Validate the BAO if provided
	if t.BAO != nil {
		if verr := t.BAO.Validate(method); verr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("bao", verr.Error()))
		}
	}

	// Counts should be a read-only field.
	if t.Counts != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("counts"))
	}

	// Metrics can be provided on create but not on update.
	if method == http.MethodPost {
		for i, m := range t.Metrics {
			if verr := m.Validate(method); verr != nil {
				err = errors.ValidationError(err, errors.IncorrectFieldAtIndex("metrics", i, verr.Error()))
			}
		}
	} else {
		if len(t.Metrics) > 0 {
			err = errors.ValidationError(err, errors.ReadOnlyField("metrics"))
		}
	}

	// Usage should be a read-only field.
	if t.Usage != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("usage"))
	}

	return err
}

func (t *Task) Normalize() {
	if t == nil {
		return
	}

	t.Name = strings.TrimSpace(t.Name)
	t.Description = strings.TrimSpace(t.Description)
	t.Slug = strings.TrimSpace(t.Slug)
}

//============================================================================
// Task Deployments
//============================================================================

// Displays the "deployment configuration" for a task, namely the current version
// deployed for each environment defined for the system.
type TaskEnvironments struct {
	Environments []*TaskDeployment `json:"environments"`
}

type TaskDeployment struct {
	Environment string       `json:"environment"`
	Endpoint    string       `json:"endpoint"`
	Status      string       `json:"status"`
	Version     *TaskVersion `json:"version,omitempty"`
}

func NewTaskDeployment(env *models.Environment, task *models.DeployedTask) *TaskDeployment {
	out := &TaskDeployment{
		Environment: env.Name,
	}

	// If there is no deployed task, assume that the task is not deployed to this environment.
	if task == nil {
		out.Status = "Not deployed"
		return out
	}

	// Determine if the status is deprecated or live.
	if task.IsDeprecated {
		out.Status = "Deprecated"
	} else {
		out.Status = "Live"
	}

	// Set the version if it is available.
	if task.TaskVersion != nil {
		out.Version = NewTaskVersion(task.TaskVersion)

		// TODO: Correctly handle the endpoint URL when SC-39725 is merged.
	}

	return out
}

//============================================================================
// Task Versions
//============================================================================

// Used to display the usage of a task, augmented with additional information such as
// the error rate, daily queries, and if there is any associated feedback.
type TaskTraffic struct {
	Usage
	DailyInvocations int64 `json:"daily_invocations"`
	PositiveFeedback int64 `json:"positive_feedback"`
	NegativeFeedback int64 `json:"negative_feedback"`
}

// TaskVersion describes a deployed task.
type TaskVersion struct {
	DTO
	Version      semver.Version    `json:"version"`
	Status       string            `json:"status"`
	Environments []*TaskDeployment `json:"environments,omitempty"`
	Experiment   *Experiment       `json:"experiment,omitempty"`
	Model        string            `json:"model"`
}

// TaskVersionList is the paginated list response for task versions.
type TaskVersionList struct {
	Page     *paging.Page   `json:"page"`
	Versions []*TaskVersion `json:"versions"`
}

type TaskVersionListQuery struct {
	paging.PageQuery
}

// Returns a list of experiments that are not associated with a task version along
// with the available environments to assign the task version to.
type TaskVersionsOptions struct {
	TaskID       string         `json:"task_id"`
	Experiments  []*Experiment  `json:"experiments"`
	Environments []*Environment `json:"environments"`
}

func NewTaskVersion(v *models.TaskVersion) *TaskVersion {
	if v == nil {
		return nil
	}

	out := &TaskVersion{
		DTO:          DTO{ID: v.ID, Created: v.Created.Time(), Modified: v.Modified.Time()},
		Version:      v.Version,
		Status:       v.Status(),
		Environments: make([]*TaskDeployment, 0, len(v.Environments)),
		Experiment:   NewExperiment(v.Experiment),
	}

	if v.Experiment != nil {
		out.Model = v.Experiment.ModelName.String
	}

	for _, e := range v.Environments {
		if e == nil || e.Environment == nil {
			continue
		}
		out.Environments = append(out.Environments, &TaskDeployment{
			Environment: e.Environment.Name,
		})
	}

	return out
}

func (t *TaskVersion) URL(deleted bool) string {
	switch {
	case deleted && !t.ID.IsZero():
		return "/v2/tasks/versions/" + t.ID.String()
	case !t.ID.IsZero():
		return "/v2/tasks/versions/" + t.ID.String()
	default:
		return "#undef"
	}
}

func NewTaskVersionList(versions []*models.TaskVersion, query *paging.PageQuery) *TaskVersionList {
	out := &TaskVersionList{
		Page:     paging.NewPage(query),
		Versions: make([]*TaskVersion, 0, len(versions)),
	}
	for _, v := range versions {
		if v == nil {
			continue
		}
		out.Versions = append(out.Versions, NewTaskVersion(v))
	}
	return out
}

//============================================================================
// TaskVersionForm
//============================================================================

// TaskVersionForm allows the front end to create a new task version in the specified environment(s).
type TaskVersionForm struct {
	Experiment   string   `json:"experiment_id"` // The ULID or slug of the experiment to deploy.
	Environments []string `json:"environments"`  // The ULIDs or slugs of the environments to deploy the task version to.
	Version      string   `json:"version"`       // The semantic version of the task version to deploy.
}

func (f *TaskVersionForm) Normalize() {
	f.Experiment = strings.TrimSpace(f.Experiment)
	for i, env := range f.Environments {
		f.Environments[i] = strings.TrimSpace(env)
	}
	f.Version = strings.TrimSpace(f.Version)
}

// All this does is parse the semantic version and add it to the task version model.
func (f *TaskVersionForm) Model() *models.TaskVersion {
	out := &models.TaskVersion{}
	out.Version, _ = semver.Parse(f.Version)
	return out
}

func (f *TaskVersionForm) Validate(method string) (err error) {
	f.Normalize()

	// Experiment is a required field on create but cannot be changed on update.
	if method == http.MethodPost {
		err = errors.ValidationError(err, ValidateIdentifier("experiment_id", f.Experiment))
	} else {
		if f.Experiment != "" {
			err = errors.ValidationError(err, errors.ReadOnlyField("experiment_id"))
		}
	}

	if len(f.Environments) == 0 {
		err = errors.ValidationError(err, errors.MissingField("environments"))
	} else {
		for i, env := range f.Environments {
			if ferr := ValidateIdentifier("environments", env); ferr != nil {
				err = errors.ValidationError(err, ferr.SubfieldArray("environments", i))
			}
		}
	}

	if f.Version != "" {
		if _, ferr := semver.Parse(f.Version); ferr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("version", "must be a valid semantic version"))
		}
	}

	return err
}

func (f *TaskVersionForm) ExperimentID() (any, *errors.HTTPError) {
	if uid, err := ulid.Parse(f.Experiment); err == nil {
		return uid, nil
	}

	if err := slugify.Validate(f.Experiment); err == nil {
		return f.Experiment, nil
	}

	return nil, Error(http.StatusNotFound, errors.ErrNotFound, "unknown identifier for experiment")
}

func (f *TaskVersionForm) EnvironmentsIDs() (out []any, herr *errors.HTTPError) {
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
