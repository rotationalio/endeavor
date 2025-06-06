package tasks

import (
	"fmt"
	"strings"

	"github.com/gocelery/gocelery"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/tasks/dsn"
	"github.com/rotationalio/endeavor/pkg/tasks/mock"
)

// AsyncTaskClient is an interface for sending asynchronous tasks to a task queue and
// retrieving the results.
type AsyncTaskClient interface {
	Delay(task TaskMessage) (taskID string, err error)
	DelayKwargs(task TaskMessage) (taskID string, err error)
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

	var broker gocelery.CeleryBroker
	switch brokerType {
	case dsn.Mock:
		broker = mock.NewBroker()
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
	case dsn.Mock:
		c.backend = mock.NewBackend()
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

type GoceleryClient struct {
	appName string
	client  *gocelery.CeleryClient
	backend gocelery.CeleryBackend
}

func (c *GoceleryClient) TaskName(task string) string {
	return strings.Join([]string{c.appName, "tasks", task}, ".")
}

func (c *GoceleryClient) Delay(task TaskMessage) (taskID string, err error) {
	var result *gocelery.AsyncResult
	if result, err = c.client.Delay(c.TaskName(task.Name()), task.Args()...); err != nil {
		return "", err
	}
	return result.TaskID, nil
}

func (c *GoceleryClient) DelayKwargs(task TaskMessage) (taskID string, err error) {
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
		return nil, fmt.Errorf("no result returned for task ID %s", taskID)
	}

	if message.Status != "SUCCESS" {
		return nil, fmt.Errorf("task %s failed with status %s", taskID, message.Status)
	}

	return message.Result, nil
}
