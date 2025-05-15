package tasks

import (
	"fmt"

	"github.com/gocelery/gocelery"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/tasks/dsn"
	"github.com/rotationalio/endeavor/pkg/tasks/mock"
)

// Create a new task client from the given configuration.
func New(conf config.TaskConfig) (client *gocelery.CeleryClient, err error) {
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

	var broker gocelery.CeleryBroker
	switch brokerType {
	case dsn.MOCK:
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

	var backend gocelery.CeleryBackend
	switch backendType {
	case dsn.MOCK:
		backend = mock.NewBackend()
	case dsn.AMQP:
		backend = newAMQPBackend(conf.BackendURL)
	case dsn.Redis:
		if backend, err = newRedisBackend(conf.BackendURL); err != nil {
			return nil, err
		}
	default:
		panic(fmt.Errorf("unknown backend type: %s", backendType))
	}

	return gocelery.NewCeleryClient(broker, backend, conf.NumWorkers)
}
