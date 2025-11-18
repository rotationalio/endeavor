package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type MCPServerType uint8

const (
	MCPServerTypeUnknown MCPServerType = iota
	MCPServerTypeStdio
	MCPServerTypeRemote
	mcpServerTypeTerminator
)

var mcpServerTypeNames = [3]string{
	"unknown", "stdio", "remote",
}

func ParseMCPServerType(s any) (MCPServerType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return MCPServerTypeUnknown, nil
		}

		for i, name := range mcpServerTypeNames {
			if name == s {
				return MCPServerType(i), nil
			}
		}

		return MCPServerTypeUnknown, fmt.Errorf("invalid mcp type: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return MCPServerTypeUnknown, fmt.Errorf("cannot parse %v to MCPType", v)
		}
		return MCPServerType(uint8(v)), nil
	case uint8:
		return MCPServerType(v), nil
	case MCPServerType:
		return v, nil
	default:
		return MCPServerTypeUnknown, fmt.Errorf("cannot parse %T to MCPType", s)
	}
}

func (m MCPServerType) String() string {
	if m >= mcpServerTypeTerminator {
		return mcpServerTypeNames[0]
	}
	return mcpServerTypeNames[m]
}

func (m MCPServerType) Uint8() uint8 {
	return uint8(m)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m MCPServerType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *MCPServerType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *m, err = ParseMCPServerType(v); err != nil {
		return err
	}

	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *MCPServerType) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseMCPServerType(x)
		return err
	case []byte:
		*s, err = ParseMCPServerType(string(x))
		return err
	}
	return fmt.Errorf("cannot scan %T into an mcp server type", src)
}

func (s MCPServerType) Value() (driver.Value, error) {
	return s.String(), nil
}
