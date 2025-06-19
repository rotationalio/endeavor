package api

import (
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Task struct {
	ID              ulid.ULID         `json:"id,omitempty"`
	Name            string            `json:"name"`
	Description     string            `json:"description"`
	Type            string            `json:"type"`
	PromptTemplates []*PromptTemplate `json:"prompt_templates"`
	TestCases       []*TestCase       `json:"test_cases"`
	Metrics         []*Metric         `json:"metrics"`
	Created         time.Time         `json:"created,omitempty"`
	Modified        time.Time         `json:"modified,omitempty"`
}

type TaskList struct {
	Tasks []*Task `json:"tasks"`
}

func NewTask(t *models.Task) (task *Task, err error) {
	task = &Task{
		ID:          t.ID,
		Name:        t.Name,
		Description: t.Description,
		Type:        t.Type.String(),
		Created:     t.Created,
		Modified:    t.Modified,
	}

	var prompts []*models.PromptTemplate
	if prompts, err = t.PromptTemplates(); err != nil {
		return nil, err
	}

	task.PromptTemplates = make([]*PromptTemplate, 0, len(prompts))
	for _, p := range prompts {
		if m, verr := NewPromptTemplate(p); verr != nil {
			return nil, verr
		} else {
			task.PromptTemplates = append(task.PromptTemplates, m)
		}
	}

	var metrics []*models.Metric
	if metrics, err = t.Metrics(); err != nil {
		return nil, err
	}

	task.Metrics = make([]*Metric, 0, len(metrics))
	for _, m := range metrics {
		if m == nil {
			continue
		}
		task.Metrics = append(task.Metrics, NewMetric(m))
	}

	testCases := t.TestCases()
	task.TestCases = make([]*TestCase, 0, len(testCases))
	for _, tc := range testCases {
		if tc == nil {
			continue
		}
		if m, verr := NewTestCase(tc); verr != nil {
			return nil, verr
		} else {
			task.TestCases = append(task.TestCases, m)
		}
	}

	return task, nil
}

func NewTaskList(tasks []*models.Task) (out *TaskList, err error) {
	out = &TaskList{
		Tasks: make([]*Task, 0, len(tasks)),
	}
	for _, t := range tasks {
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
	}

	if model.Type, err = enum.ParseTaskType(t.Type); err != nil {
		return nil, ValidationError(err, IncorrectField("type", err.Error()))
	}

	prompts := make([]*models.PromptTemplate, 0, len(t.PromptTemplates))
	for _, p := range t.PromptTemplates {
		if p == nil {
			continue
		}
		prompt := &models.PromptTemplate{}
		if prompt, err = p.Model(); err != nil {
			return nil, ValidationError(err, IncorrectField("prompt_template", err.Error()))
		}
		prompts = append(prompts, prompt)
	}
	model.SetPromptTemplates(prompts)

	metrics := make([]*models.Metric, 0, len(t.Metrics))
	for _, m := range t.Metrics {
		if m == nil {
			continue
		}

		metric := &models.Metric{
			Criterion: models.Criterion{
				Name:        m.Name,
				Description: m.Description,
			},
		}
		if metric.Type, err = enum.ParseMetricType(m.Type); err != nil {
			return nil, ValidationError(err, IncorrectField("type", err.Error()))
		}
		metrics = append(metrics, metric)
	}
	model.SetMetrics(metrics)

	testCases := make([]*models.TestCase, 0, len(t.TestCases))
	for _, tc := range t.TestCases {
		if tc == nil {
			continue
		}

		var testCase *models.TestCase
		if testCase, err = tc.Model(); err != nil {
			return nil, err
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
	}

	if t.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	if t.Description == "" {
		err = ValidationError(err, MissingField("description"))
	}

	if t.Type == "" {
		err = ValidationError(err, MissingField("type"))
	}

	if _, verr := enum.ParseTaskType(t.Type); verr != nil {
		err = ValidationError(err, IncorrectField("type", verr.Error()))
	}

	// Should have at least one prompt template
	if len(t.PromptTemplates) == 0 {
		err = ValidationError(err, MissingField("prompt_templates"))
	} else {
		for i, p := range t.PromptTemplates {
			if verr := p.Validate(create); verr != nil {
				err = ValidationError(err, IncorrectFieldAtIndex("prompt_templates", i, verr.Error()))
			}
		}
	}

	// Should have at least one metric
	if len(t.Metrics) == 0 {
		err = ValidationError(err, MissingField("metrics"))
	} else {
		for i, m := range t.Metrics {
			if verr := m.Validate(create); verr != nil {
				err = ValidationError(err, IncorrectFieldAtIndex("metrics", i, verr.Error()))
			}
		}
	}

	return err
}
