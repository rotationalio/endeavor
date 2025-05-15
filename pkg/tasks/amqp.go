package tasks

import "github.com/gocelery/gocelery"

func newAMQPBroker(url string) gocelery.CeleryBroker {
	return gocelery.NewAMQPCeleryBroker(url)
}

func newAMQPBackend(url string) gocelery.CeleryBackend {
	return gocelery.NewAMQPCeleryBackend(url)
}
