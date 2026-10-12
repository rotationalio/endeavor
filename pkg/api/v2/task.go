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
)

//============================================================================
// Task Definition
//============================================================================

type Task struct {
	DTO
	AgentID      ulid.ULID      `json:"agent_id,omitzero"`      // readonly field
	Name         string         `json:"name"`                   // required field
	Slug         string         `json:"slug"`                   // optional field, computed from name if omitted
	Agent        string         `json:"agent,omitzero"`         // readonly field
	Description  string         `json:"description"`            // required field
	Status       enum.TaskState `json:"status"`                 // readonly field
	BAO          *BAO           `json:"bao,omitempty,omitzero"` // field currently unused
	Counts       *TaskCounts    `json:"counts,omitempty"`       // readonly field
	Metrics      []*Metric      `json:"metrics,omitempty"`      // optional field on create to directly assign metrics; readonly on update.
	Usage        *Usage         `json:"usage,omitempty"`        // readonly field
	IsDeployable bool           `json:"-"`                      // return if task has at least one experiment that can be deployed in htmx response
}

type TaskCounts struct {
	ReleaseCount    int64 `json:"releases"`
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
		AgentID:     t.AgentID,
		Name:        t.Name,
		Slug:        t.Slug,
		Description: stringValue(t.Description),
		Status:      t.Status,
		BAO:         NewBAO(t.BAO),
		Usage:       NewUsage(t.Usage),
	}

	if t.Agent != nil {
		out.Agent = t.Agent.Name
	}

	if t.Info != nil {
		out.Counts = &TaskCounts{
			ReleaseCount:    t.Info.ReleaseCount.Int64,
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

// Displays the "deployment configuration" for a task, namely the current Release
// deployed for each environment defined for the system.
type TaskEnvironments struct {
	Environments []*TaskDeploymentInfo `json:"environments"`
}

// LiveEnvironments returns the names of environments with a live deployment.
func (t *TaskEnvironments) LiveEnvironments() []string {
	if t == nil {
		return nil
	}

	names := make([]string, 0, len(t.Environments))
	for _, env := range t.Environments {
		if env != nil && env.Status == "Live" && env.Environment != "" {
			names = append(names, env.Environment)
		}
	}
	return names
}

// TaskDeploymentInfo displays the "deployment configuration" for a task, namely the current Release
// deployed for each environment defined for the system.
type TaskDeploymentInfo struct {
	Environment string   `json:"environment"`
	Endpoint    string   `json:"endpoint"`
	Status      string   `json:"status"`
	Release     *Release `json:"release"`
}

func NewTaskDeploymentInfo(env *models.Environment, release *models.Release) *TaskDeploymentInfo {
	out := &TaskDeploymentInfo{
		Environment: env.Name,
	}

	if release == nil {
		out.Status = "Not deployed"
		out.Release = &Release{}
		return out
	}

	if release.IsRetired() {
		out.Status = "Retired"
	} else if release.IsDeployed() {
		out.Status = "Live"
	} else {
		out.Status = "Not deployed"
	}

	out.Release = NewRelease(release)

	return out
}

// TaskTraffic displays task usage augmented with additional information such
// as the error rate, daily queries, and associated feedback.
type TaskTraffic struct {
	Usage
	DailyInvocations int64 `json:"daily_invocations"`
	PositiveFeedback int64 `json:"positive_feedback"`
	NegativeFeedback int64 `json:"negative_feedback"`
}
