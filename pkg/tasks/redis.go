package tasks

import (
	"github.com/gocelery/gocelery"
	"github.com/gomodule/redigo/redis"
)

func newRedisPool(url string) (*redis.Pool, error) {
	redisPool := &redis.Pool{
		Dial: func() (redis.Conn, error) {
			c, err := redis.DialURL(url)
			if err != nil {
				return nil, err
			}
			return c, err
		},
	}

	return redisPool, nil
}

func newRedisBroker(url string) (gocelery.CeleryBroker, error) {
	redisPool, err := newRedisPool(url)
	if err != nil {
		return nil, err
	}

	return gocelery.NewRedisBroker(redisPool), nil
}

func newRedisBackend(url string) (gocelery.CeleryBackend, error) {
	redisPool, err := newRedisPool(url)
	if err != nil {
		return nil, err
	}

	return gocelery.NewRedisBackend(redisPool), nil
}
