package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// Supported message roles in a conversation.
type RoleType uint8

const (
	RoleTypeUnknown RoleType = iota
	RoleTypeSystem
	RoleTypeUser
	RoleTypeAssistant
	RoleTypeTool
)

var roleTypeStrings = map[string]RoleType{
	"unknown":   RoleTypeUnknown,
	"system":    RoleTypeSystem,
	"user":      RoleTypeUser,
	"assistant": RoleTypeAssistant,
	"tool":      RoleTypeTool,
}

// ParseRoleType parses the given value into a RoleType.
func ParseRoleType(s any) (RoleType, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return RoleTypeUnknown, nil
		}

		if rt, ok := roleTypeStrings[v]; ok {
			return rt, nil
		}
		return RoleTypeUnknown, fmt.Errorf("invalid role type: %q", s)
	case uint8:
		return RoleType(v), nil
	case RoleType:
		return v, nil
	default:
		return RoleTypeUnknown, fmt.Errorf("cannot parse %T to RoleType", s)
	}
}

// String returns the string representation of the RoleType.
func (r RoleType) String() string {
	switch r {
	case RoleTypeSystem:
		return "system"
	case RoleTypeUser:
		return "user"
	case RoleTypeAssistant:
		return "assistant"
	case RoleTypeTool:
		return "tool"
	default:
		return "unknown"
	}
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m RoleType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *RoleType) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err = json.Unmarshal(data, &s); err != nil {
		return err
	}

	if *m, err = ParseRoleType(s); err != nil {
		return err
	}
	return nil
}

//============================================================================
// Database Interactions
//============================================================================

func (d *RoleType) Scan(src any) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*d, err = ParseRoleType(x)
		return err
	case []byte:
		*d, err = ParseRoleType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into RoleType", src)
}

func (d RoleType) Value() (driver.Value, error) {
	return d.String(), nil
}
