package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type LLMToolStatus uint8
type LLMToolType uint8

const (
	LLMToolStatusUnknown LLMToolStatus = iota
	LLMToolStatusDisabled
	LLMToolStatusDisconnected
	LLMToolStatusInitializing
	LLMToolStatusConnected
	LLMToolStatusError
	llmToolStatusTerminator
)

const (
	LLMToolTypeUnknown LLMToolType = iota
	LLMToolTypeMCP
	llmToolTypeTerminator
)

var llmToolStatusNames = [6]string{
	"unknown", "disabled", "disconnected", "initializing", "connected", "error",
}

var llmToolTypeNames = [2]string{
	"unknown", "mcp",
}

func ParseLLMToolStatus(s any) (LLMToolStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return LLMToolStatusUnknown, nil
		}

		for i, name := range llmToolStatusNames {
			if name == s {
				return LLMToolStatus(i), nil
			}
		}

		return LLMToolStatusUnknown, fmt.Errorf("invalid llm tool status: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return LLMToolStatusUnknown, fmt.Errorf("cannot parse %v to llm tool status", v)
		}
		return LLMToolStatus(uint8(v)), nil
	case uint8:
		return LLMToolStatus(v), nil
	case LLMToolStatus:
		return v, nil
	default:
		return LLMToolStatusUnknown, fmt.Errorf("cannot parse %T to llm tool status", s)
	}
}

func ParseLLMToolType(s any) (LLMToolType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return LLMToolTypeUnknown, nil
		}

		for i, name := range llmToolTypeNames {
			if name == s {
				return LLMToolType(i), nil
			}
		}
		return LLMToolTypeUnknown, fmt.Errorf("invalid llm tool type: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return LLMToolTypeUnknown, fmt.Errorf("cannot parse %v to llm tool type", v)
		}
		return LLMToolType(uint8(v)), nil
	case uint8:
		return LLMToolType(v), nil
	case LLMToolType:
		return v, nil
	default:
		return LLMToolTypeUnknown, fmt.Errorf("cannot parse %T to llm tool type", s)
	}
}

// Return string representation of the LLMToolStatus.
func (s LLMToolStatus) String() string {
	if s >= llmToolStatusTerminator {
		return llmToolStatusNames[0]
	}
	return llmToolStatusNames[s]
}

func (t LLMToolStatus) Uint8() uint8 {
	return uint8(t)
}

func (t LLMToolType) String() string {
	if t >= llmToolTypeTerminator {
		return llmToolTypeNames[0]
	}
	return llmToolTypeNames[t]
}

func (t LLMToolType) Uint8() uint8 {
	return uint8(t)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (t LLMToolStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

func (t *LLMToolStatus) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *t, err = ParseLLMToolStatus(v); err != nil {
		return err
	}
	return nil
}

func (t LLMToolType) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

func (t *LLMToolType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *t, err = ParseLLMToolType(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *LLMToolStatus) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseLLMToolStatus(x)
		return err
	case []byte:
		*s, err = ParseLLMToolStatus(string(x))
		return err
	}
	return fmt.Errorf("cannot scan %T into a llm tool status", src)
}

func (s LLMToolStatus) Value() (driver.Value, error) {
	return s.String(), nil
}

func (t *LLMToolType) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*t, err = ParseLLMToolType(x)
		return err
	case []byte:
		*t, err = ParseLLMToolType(string(x))
		return err
	}
	return fmt.Errorf("cannot scan %T into a llm tool type", src)
}

func (t LLMToolType) Value() (driver.Value, error) {
	return t.String(), nil
}
