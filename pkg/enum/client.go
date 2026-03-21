package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// ClientType is the type of client used for inference or integration.
type ClientType uint8

const (
	ClientTypeUnknown ClientType = iota
	ClientTypeMCP
	ClientTypeInference

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	clientTypeTerminator
)

var clientTypeNames = []string{"unknown", "mcp", "inference"}

func ParseClient(s any) (ClientType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return ClientTypeUnknown, nil
		}

		for i, name := range clientTypeNames {
			if name == s {
				return ClientType(i), nil
			}
		}

		return ClientTypeUnknown, fmt.Errorf("invalid client: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return ClientTypeUnknown, fmt.Errorf("cannot parse %v to ClientType", v)
		}
		return ClientType(uint8(v)), nil
	case uint8:
		return ClientType(v), nil
	case ClientType:
		return v, nil
	default:
		return ClientTypeUnknown, fmt.Errorf("cannot parse %T to ClientType", s)
	}
}

// String returns the string representation of the ClientType.
func (c ClientType) String() string {
	if c >= clientTypeTerminator {
		return clientTypeNames[0]
	}
	return clientTypeNames[c]
}

func (c ClientType) Uint8() uint8 {
	return uint8(c)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (c ClientType) MarshalJSON() ([]byte, error) {
	return json.Marshal(c.String())
}

func (c *ClientType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *c, err = ParseClient(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (c *ClientType) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*c, err = ParseClient(x)
		return err
	case []byte:
		*c, err = ParseClient(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into a client type", src)
}

func (c ClientType) Value() (driver.Value, error) {
	return c.String(), nil
}
