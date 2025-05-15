package mock

import (
	"errors"

	"github.com/gocelery/gocelery"
)

// In-memory mock implementations of Celery brokers and backends for testing purposes.
type CeleryBroker struct{}
type CeleryBackend struct {
	results map[string]any
}

func New(results map[string]any) (*gocelery.CeleryClient, error) {
	return gocelery.NewCeleryClient(
		&CeleryBroker{},
		&CeleryBackend{
			results: results,
		},
		1,
	)
}

func NewBroker() gocelery.CeleryBroker {
	return &CeleryBroker{}
}

func NewBackend() gocelery.CeleryBackend {
	return &CeleryBackend{
		results: make(map[string]any),
	}
}

func (b *CeleryBroker) SendCeleryMessage(msg *gocelery.CeleryMessage) error {
	return nil
}

func (b *CeleryBroker) GetTaskMessage() (*gocelery.TaskMessage, error) {
	return &gocelery.TaskMessage{}, nil
}

func (b *CeleryBackend) GetResult(taskID string) (*gocelery.ResultMessage, error) {
	if result, ok := b.results[taskID]; ok {
		return &gocelery.ResultMessage{
			ID:     taskID,
			Result: result,
		}, nil
	}
	return nil, errors.New("result not found")
}

func (b *CeleryBackend) SetResult(taskID string, result *gocelery.ResultMessage) error {
	b.results[taskID] = result.Result
	return nil
}
