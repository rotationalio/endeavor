package tasks

import (
	"fmt"
	"strings"

	"github.com/gocelery/gocelery"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/tasks/dsn"
	"github.com/rotationalio/endeavor/pkg/tasks/messages"
	"github.com/rotationalio/endeavor/pkg/tasks/mock"
)

const (
	CeleryStatusSuccess = "SUCCESS"
)

// AsyncTaskClient is an interface for sending asynchronous tasks to a task queue and
// retrieving the results.
type AsyncTaskClient interface {
	Delay(task messages.TaskMessage) (taskID string, err error)
	DelayKwargs(task messages.TaskMessage) (taskID string, err error)
	GetResult(taskID string) (result any, err error)
}

// Create a new task client from the given configuration.
func New(conf config.TaskConfig) (client AsyncTaskClient, err error) {
	if err = conf.Validate(); err != nil {
		return nil, err
	}

	var brokerType string
	if brokerType, err = dsn.ParseScheme(conf.BrokerURL); err != nil {
		return nil, err
	}

	var backendType string
	if backendType, err = dsn.ParseScheme(conf.BackendURL); err != nil {
		return nil, err
	}

	c := &GoceleryClient{
		appName: conf.AppName,
	}

	// Use the mock if specified
	if brokerType == dsn.Mock || backendType == dsn.Mock {
		return mock.New(), nil
	}

	var broker gocelery.CeleryBroker
	switch brokerType {
	case dsn.AMQP:
		broker = newAMQPBroker(conf.BrokerURL)
	case dsn.Redis:
		if broker, err = newRedisBroker(conf.BrokerURL); err != nil {
			return nil, err
		}
	default:
		panic(fmt.Errorf("unknown broker type: %s", brokerType))
	}

	switch backendType {
	case dsn.AMQP:
		c.backend = newAMQPBackend(conf.BackendURL)
	case dsn.Redis:
		if c.backend, err = newRedisBackend(conf.BackendURL); err != nil {
			return nil, err
		}
	default:
		panic(fmt.Errorf("unknown backend type: %s", backendType))
	}

	if c.client, err = gocelery.NewCeleryClient(broker, c.backend, conf.NumWorkers); err != nil {
		return nil, err
	}

	return c, nil
}

// Ensure that clients implement the AsyncTaskClient interface.
var (
	_ AsyncTaskClient = (*GoceleryClient)(nil)
	_ AsyncTaskClient = (*mock.AsyncTaskClient)(nil)
)

type GoceleryClient struct {
	appName string
	client  *gocelery.CeleryClient
	backend gocelery.CeleryBackend
}

func (c *GoceleryClient) TaskName(task string) string {
	return strings.Join([]string{c.appName, "tasks", task}, ".")
}

func (c *GoceleryClient) Delay(task messages.TaskMessage) (taskID string, err error) {
	var result *gocelery.AsyncResult
	if result, err = c.client.Delay(c.TaskName(task.Name()), task.Args()...); err != nil {
		return "", err
	}
	return result.TaskID, nil
}

func (c *GoceleryClient) DelayKwargs(task messages.TaskMessage) (taskID string, err error) {
	var kwargs map[string]any
	if kwargs, err = task.Kwargs(); err != nil {
		return "", err
	}

	var result *gocelery.AsyncResult
	if result, err = c.client.DelayKwargs(c.TaskName(task.Name()), kwargs); err != nil {
		return "", err
	}
	return result.TaskID, nil
}

func (c *GoceleryClient) GetResult(taskID string) (result any, err error) {
	var message *gocelery.ResultMessage
	if message, err = c.backend.GetResult(taskID); err != nil {
		return nil, err
	}

	if message == nil {
		return nil, nil
	}

	if message.Status != CeleryStatusSuccess || message.Result == nil {
		return nil, ErrTaskFailed
	}

	return message.Result, nil
}
