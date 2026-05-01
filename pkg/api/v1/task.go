package api

import (
	"fmt"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/media"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

type Task struct {
	ID            ulid.ULID      `json:"id,omitempty"`
	Name          string         `json:"name"`
	Slug          string         `json:"slug,omitempty"`
	Description   string         `json:"description"`
	State         enum.TaskState `json:"state"`
	InputType     media.Type     `json:"input_type"`
	OutputType    media.Type     `json:"output_type"`
	TestCases     []*TestCase    `json:"test_cases"`
	Metrics       []*Metric      `json:"metrics"`
	TaskCounts    *TaskCounts    `json:"task_counts,omitempty"`
	NextAction    *TaskAction    `json:"next_action,omitempty"`
	SetupComplete bool           `json:"setup_complete"`
	Created       time.Time      `json:"created"`
	Modified      time.Time      `json:"modified"`
}

type TaskCounts struct {
	Experiments int64 `json:"experiments"`
	TestCases   int64 `json:"test_cases"`
	Metrics     int64 `json:"metrics"`
}

type TaskAction struct {
	Name       string `json:"name"`
	Text       string `json:"text"`
	Link       string `json:"link"`
	ButtonText string `json:"button_text"`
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
		ID:          t.ID,
		Name:        t.Name,
		Description: t.Description,
		Slug:        t.Slug,
		State:       t.State,
		InputType:   t.InputType,
		OutputType:  t.OutputType,
		TaskCounts: &TaskCounts{
			Experiments: t.CountExperiments(),
			TestCases:   t.CountTestCases(),
			Metrics:     t.CountMetrics(),
		},
		Created:  t.Created,
		Modified: t.Modified,
	}

	if a := task.GetNextAction(); a != enum.TaskActionUnknown {
		task.NextAction = &TaskAction{
			Name:       a.String(),
			Text:       a.AlertText(),
			Link:       a.ButtonLink(),
			ButtonText: a.ButtonText(),
		}
	}

	task.SetupComplete = task.SetupCompleted()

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
			if tc.OutputType == media.UnknownMediaType {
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

	if t.InputType == media.UnknownMediaType {
		err = ValidationError(err, MissingField("input_type"))
	}

	if t.OutputType == media.UnknownMediaType {
		err = ValidationError(err, MissingField("output_type"))
	}

	return err
}

//===========================================================================
// Helper Methods
//===========================================================================

// GetNextAction provides the next action required for a user to complete setting up a task in the UI.
func (t *Task) GetNextAction() enum.TaskAction {
	switch {
	case t.TaskCounts.TestCases == 0:
		return enum.TaskActionAddTestcase
	case t.TaskCounts.Metrics == 4:
		return enum.TaskActionAddMetric
	case t.TaskCounts.Experiments == 0:
		return enum.TaskActionAddExperiment
	default:
		return enum.TaskActionUnknown
	}
}

// SetupCompleted helps the UI determine if the "complete setup" alert and button should be displayed.
func (t *Task) SetupCompleted() bool {
	return !t.SetupComplete && t.State == enum.TaskStateExperimenting
}
