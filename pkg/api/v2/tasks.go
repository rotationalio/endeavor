package api

import (
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

type Task struct {
	ID          ulid.ULID      `json:"id,omitzero"`
	Name        string         `json:"name"`
	Slug        string         `json:"slug"`
	Agent       string         `json:"agent,omitzero"`
	Description string         `json:"description"`
	Status      enum.TaskState `json:"status"`
	BAO         *BAO           `json:"bao,omitempty,omitzero"`
	Counts      *TaskCounts    `json:"counts,omitempty"`
	Metrics     []*Metric      `json:"metrics,omitempty"`
	Usage       *Usage         `json:"usage,omitempty"`
	Created     time.Time      `json:"created,omitzero"`
	Modified    time.Time      `json:"modified,omitzero"`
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
		ID:          t.ID,
		Name:        t.Name,
		Slug:        t.Slug,
		Agent:       t.Agent,
		Description: stringValue(t.Description),
		Status:      t.Status,
		BAO:         NewBAO(t.BAO),
		Usage:       NewUsage(t.Usage),
		Created:     t.Created.Time(),
		Modified:    t.Modified.Time(),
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

// TODO: this method is not finished yet.
func (t *Task) Model() (*models.Task, error) {
	if t == nil {
		return nil, nil
	}

	t.Normalize()

	out := &models.Task{
		BaseModel:   tidal.BaseModel{ID: t.ID, Created: fields.Time(t.Created), Modified: fields.Time(t.Modified)},
		Name:        t.Name,
		Slug:        t.Slug,
		Description: nullString(t.Description),
		Status:      t.Status,
	}

	return out, nil
}

// Check the business rules for a task that is sent to the API.
func (t *Task) Validate(create bool) (err error) {
	t.Normalize()

	// Handle ID validation - it must be zero for create, non-zero for update
	if create && !t.ID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("id"))
	}
	if !create && t.ID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("id"))
	}

	// Created and Modified should be read-only fields.
	if !t.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}
	if !t.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}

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
		if verr := t.BAO.Validate(create); verr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("bao", verr.Error()))
		}
	}

	// Info should be a read-only field.
	if t.Counts != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("info"))
	}

	// Validate metrics if provided
	for i, m := range t.Metrics {
		if verr := m.Validate(create); verr != nil {
			err = errors.ValidationError(err, errors.IncorrectFieldAtIndex("metrics", i, verr.Error()))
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
