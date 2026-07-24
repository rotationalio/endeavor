package compass

import (
	"fmt"
	"net/http"
)

// Reply contains standard fields for JSON error bodies from the Compass HTTP API.
type Reply struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// StatusError is returned when the Compass service responds with a non-2xx status.
type StatusError struct {
	StatusCode int
	Reply      Reply
}

func (e *StatusError) Error() string {
	msg := e.Reply.Error
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	return fmt.Sprintf("[%d] %s", e.StatusCode, msg)
}
