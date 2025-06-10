package mock

import (
	"errors"

	"github.com/rotationalio/endeavor/pkg/tasks/messages"
	"go.rtnl.ai/ulid"
)

// AsyncTasks is a mock implementation of an async task client
type AsyncTaskClient struct {
	tasks   map[string]string
	results map[string]any
}

func New() *AsyncTaskClient {
	return &AsyncTaskClient{
		tasks:   make(map[string]string),
		results: make(map[string]any),
	}
}

func (c *AsyncTaskClient) SetMockResult(taskName string, result any) {
	taskID := ulid.Make().String()
	c.tasks[taskName] = taskID
	c.results[taskID] = result
}

func (c *AsyncTaskClient) Delay(task messages.TaskMessage) (taskID string, err error) {
	if taskID, ok := c.tasks[task.Name()]; ok {
		return taskID, nil
	}
	return "", errors.New("task not found in mock client")
}

func (c *AsyncTaskClient) DelayKwargs(task messages.TaskMessage) (taskID string, err error) {
	if taskID, ok := c.tasks[task.Name()]; ok {
		return taskID, nil
	}
	return "", errors.New("task not found in mock client")
}

func (c *AsyncTaskClient) GetResult(taskID string) (result any, err error) {
	if result, ok := c.results[taskID]; ok {
		return result, nil
	}
	return nil, errors.New("result not found for task ID")
}
