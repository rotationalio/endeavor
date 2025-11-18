package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type ToolStatus uint8
type ToolType uint8

const (
	ToolStatusUnknown ToolStatus = iota
	ToolStatusDisabled
	ToolStatusDisconnected
	ToolStatusInitializing
	ToolStatusConnected
	ToolStatusError
	toolStatusTerminator
)

const (
	ToolTypeUnknown ToolType = iota
	ToolTypeMCP
	toolTypeTerminator
)

var toolStatusNames = [5]string{
	"unknown", "disabled", "disconnected", "initializing", "connected", "error",
}

var toolTypeNames = [2]string{
	"unknown", "mcp",
}

func ParseToolStatus(s any) (ToolStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return ToolStatusUnknown, nil
		}

		for i, name := range toolStatusNames {
			if name == s {
				return ToolStatus(i), nil
			}
		}

		return ToolStatusUnknown, fmt.Errorf("invalid tool status: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return ToolStatusUnknown, fmt.Errorf("cannot parse %v to ToolStatus", v)
		}
		return ToolStatus(uint8(v)), nil
	case uint8:
		return ToolStatus(v), nil
	case ToolStatus:
		return v, nil
	default:
		return ToolStatusUnknown, fmt.Errorf("cannot parse %T to ToolStatus", s)
	}
}

func ParseToolType(s any) (ToolType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return ToolTypeUnknown, nil
		}

		for i, name := range toolTypeNames {
			if name == s {
				return ToolType(i), nil
			}
		}
		return ToolTypeUnknown, fmt.Errorf("invalid tool type: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return ToolTypeUnknown, fmt.Errorf("cannot parse %v to ToolType", v)
		}
		return ToolType(uint8(v)), nil
	case uint8:
		return ToolType(v), nil
	case ToolType:
		return v, nil
	default:
		return ToolTypeUnknown, fmt.Errorf("cannot parse %T to ToolType", s)
	}
}

// Return string representation of the ToolStatus.
func (s ToolStatus) String() string {
	if s >= toolStatusTerminator {
		return toolStatusNames[0]
	}
	return toolStatusNames[s]
}

func (t ToolStatus) Uint8() uint8 {
	return uint8(t)
}

func (t ToolType) String() string {
	if t >= toolTypeTerminator {
		return toolTypeNames[0]
	}
	return toolTypeNames[t]
}

func (t ToolType) Uint8() uint8 {
	return uint8(t)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (t ToolStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

func (t *ToolStatus) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *t, err = ParseToolStatus(v); err != nil {
		return err
	}
	return nil
}

func (t ToolType) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

func (t *ToolType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *t, err = ParseToolType(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *ToolStatus) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseToolStatus(x)
		return err
	case []byte:
		*s, err = ParseToolStatus(string(x))
		return err
	}
	return fmt.Errorf("cannot scan %T into a tool status", src)
}

func (s ToolStatus) Value() (driver.Value, error) {
	return s.String(), nil
}

func (t *ToolType) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*t, err = ParseToolType(x)
		return err
	case []byte:
		*t, err = ParseToolType(string(x))
		return err
	}
	return fmt.Errorf("cannot scan %T into a tool type", src)
}

func (t ToolType) Value() (driver.Value, error) {
	return t.String(), nil
}
