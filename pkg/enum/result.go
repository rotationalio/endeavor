package enum

import (
	"encoding/json"
	"fmt"
	"strings"
)

type ResultType uint8

const (
	ResultUnknown ResultType = iota
	ResultUnexecuted
	ResultCancelled
	ResultFailure
	ResultSuccess
)

var resultTypeStrings = map[string]ResultType{
	"unknown":    ResultUnknown,
	"unexecuted": ResultUnexecuted,
	"cancelled":  ResultCancelled,
	"failure":    ResultFailure,
	"success":    ResultSuccess,
}

func ParseResultType(s any) (ResultType, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return ResultUnknown, nil
		}

		if rt, ok := resultTypeStrings[v]; ok {
			return rt, nil
		}
		return ResultUnknown, fmt.Errorf("invalid result type: %q", s)
	case uint8:
		return ResultType(v), nil
	case ResultType:
		return v, nil
	default:
		return ResultUnknown, fmt.Errorf("cannot parse %T to ResultType", s)
	}
}

// String returns the string representation of the ResultType.
func (t ResultType) String() string {
	switch t {
	case ResultUnexecuted:
		return "unexecuted"
	case ResultCancelled:
		return "cancelled"
	case ResultFailure:
		return "failure"
	case ResultSuccess:
		return "success"
	default:
		return "unknown"
	}
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m ResultType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *ResultType) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err = json.Unmarshal(data, &s); err != nil {
		return err
	}

	if *m, err = ParseResultType(s); err != nil {
		return err
	}
	return nil
}
