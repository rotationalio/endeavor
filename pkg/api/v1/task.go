package api

import (
	"fmt"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

type Task struct {
	ID              ulid.ULID      `json:"id,omitempty"`
	Name            string         `json:"name"`
	Slug            string         `json:"slug,omitempty"`
	Description     string         `json:"description"`
	State           enum.TaskState `json:"state"`
	InputType       enum.MimeType  `json:"input_type"`
	OutputType      enum.MimeType  `json:"output_type"`
	TestCases       []*TestCase    `json:"test_cases"`
	Metrics         []*Metric      `json:"metrics"`
	ExperimentCount int64          `json:"experiment_count,omitempty"`
	TestCaseCount   int64          `json:"test_case_count,omitempty"`
	MetricCount     int64          `json:"metric_count,omitempty"`
	Created         time.Time      `json:"created"`
	Modified        time.Time      `json:"modified"`
}

type TaskList struct {
	Page  *paging.Page `json:"page"`
	Tasks []*Task      `json:"tasks"`
}

type TaskListQuery struct {
	paging.PageQuery
}

func NewTask(t *models.Task) (task *Task, err error) {
	task = &Task{
		ID:              t.ID,
		Name:            t.Name,
		Description:     t.Description,
		Slug:            t.Slug,
		State:           t.State,
		InputType:       t.InputType,
		OutputType:      t.OutputType,
		ExperimentCount: t.CountExperiments(),
		TestCaseCount:   t.CountTestCases(),
		MetricCount:     t.CountMetrics(),
		Created:         t.Created,
		Modified:        t.Modified,
	}

	return task, nil
}

func NewTaskList(page *models.TaskPage) (out *TaskList, err error) {
	out = &TaskList{
		Tasks: make([]*Task, 0, len(page.Tasks)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Tasks)); err != nil {
		return nil, err
	}

	for _, t := range page.Tasks {
		var task *Task
		if task, err = NewTask(t); err != nil {
			return nil, err
		}
		out.Tasks = append(out.Tasks, task)
	}
	return out, nil
}

func (t *Task) Model() (model *models.Task, err error) {
	if t == nil {
		return nil, nil
	}

	model = &models.Task{
		BaseModel: models.BaseModel{
			ID: t.ID,
		},
		Name:        t.Name,
		Description: t.Description,
		Slug:        t.Slug,
		State:       t.State,
		InputType:   t.InputType,
		OutputType:  t.OutputType,
	}

	metrics := make([]*models.Metric, 0, len(t.Metrics))
	for _, m := range t.Metrics {
		if m == nil {
			continue
		}
		metrics = append(metrics, m.Model())
	}
	model.SetMetrics(metrics)

	testCases := make([]*models.TestCase, 0, len(t.TestCases))
	for i, tc := range t.TestCases {
		if tc == nil {
			continue
		}

		var testCase *models.TestCase
		if testCase, err = tc.Model(); err != nil {
			return nil, err
		}

		if testCase.Name == "" {
			testCase.Name = fmt.Sprintf("Test Case %d", i+1)
		}
		testCases = append(testCases, testCase)
	}
	model.SetTestCases(testCases)

	return model, nil
}

func (t *Task) Validate(create bool) (err error) {
	if create {
		if !t.ID.IsZero() {
			err = ValidationError(err, ReadOnlyField("id"))
		}

		// Validate metrics if provided
		for i, m := range t.Metrics {
			if verr := m.Validate(create); verr != nil {
				err = ValidationError(err, IncorrectFieldAtIndex("metrics", i, verr.Error()))
			}
		}

		// Validate test cases if provided
		for i, tc := range t.TestCases {
			// Inherit output type from task if not set
			if tc.OutputType == enum.MimeTypeUnknown {
				tc.OutputType = t.OutputType
			}

			if verr := tc.Validate(create); verr != nil {
				err = ValidationError(err, IncorrectFieldAtIndex("test_cases", i, verr.Error()))
			}
		}
	}

	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	t.Description = strings.TrimSpace(t.Description)
	if t.Description == "" {
		err = ValidationError(err, MissingField("description"))
	}

	// Validate the slug if provided, otherwise it will be auto-generated
	t.Slug = strings.TrimSpace(t.Slug)
	if t.Slug != "" {
		if verr := slugify.Validate(t.Slug); verr != nil {
			err = ValidationError(err, IncorrectField("slug", verr.Error()))
		}
	}

	if !create && t.State == enum.TaskStateUnknown {
		err = ValidationError(err, MissingField("state"))
	}

	if t.InputType == enum.MimeTypeUnknown {
		err = ValidationError(err, MissingField("input_type"))
	}

	if t.OutputType == enum.MimeTypeUnknown {
		err = ValidationError(err, MissingField("output_type"))
	}

	return err
}
