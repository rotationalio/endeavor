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
	// RoleTypeDeveloper is the "developer" role used by some chat APIs (distinct from system).
	RoleTypeDeveloper

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	roleTypeTerminator
)

var roleTypeNames = [...]string{"unknown", "system", "user", "assistant", "tool", "developer"}

// ParseRoleType parses the given value into a RoleType.
func ParseRoleType(s any) (RoleType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return RoleTypeUnknown, nil
		}

		for i, name := range roleTypeNames {
			if name == s {
				return RoleType(i), nil
			}
		}

		return RoleTypeUnknown, fmt.Errorf("invalid role type: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return RoleTypeUnknown, fmt.Errorf("cannot parse %v to RoleType", v)
		}
		return RoleType(uint8(v)), nil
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
	if r >= roleTypeTerminator {
		return roleTypeNames[0]
	}
	return roleTypeNames[r]
}

func (r RoleType) Uint8() uint8 {
	return uint8(r)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m RoleType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *RoleType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *m, err = ParseRoleType(v); err != nil {
		return err
	}
	return nil
}

func (m RoleType) MarshalYAML() (any, error) {
	return m.String(), nil
}

func (m *RoleType) UnmarshalYAML(unmarshal func(any) error) (err error) {
	var s string
	if err = unmarshal(&s); err != nil {
		return err
	}

	if *m, err = ParseRoleType(s); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *RoleType) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseRoleType(x)
		return err
	case []byte:
		*s, err = ParseRoleType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into a role type", src)
}

func (s RoleType) Value() (driver.Value, error) {
	return s.String(), nil
}
