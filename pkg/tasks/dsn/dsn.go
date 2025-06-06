package dsn

import (
	"fmt"
	"strings"
)

const (
	Mock  = "mock"
	AMQP  = "amqp"
	Redis = "redis"
)

func ParseScheme(dsn string) (string, error) {
	dsn = strings.TrimSpace(dsn)
	switch {
	case strings.HasPrefix(dsn, Mock):
		return Mock, nil
	case strings.HasPrefix(dsn, AMQP):
		return AMQP, nil
	case strings.HasPrefix(dsn, Redis):
		return Redis, nil
	default:
		return "", fmt.Errorf("could not parse valid scheme from dsn: %s", dsn)
	}
}
