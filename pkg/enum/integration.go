package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type IntegrationStatus uint8

const (
	IntegrationStatusUnknown IntegrationStatus = iota
	IntegrationStatusPending
	IntegrationStatusDisabled
	IntegrationStatusDisconnected
	IntegrationStatusInitializing
	IntegrationStatusConnected
	IntegrationStatusError
	integrationStatusTerminator
)

var integrationStatusNames = [7]string{
	"unknown", "pending", "disabled", "disconnected", "initializing", "connected", "error",
}

func ParseIntegrationStatus(s any) (IntegrationStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return IntegrationStatusUnknown, nil
		}

		for i, name := range integrationStatusNames {
			if name == s {
				return IntegrationStatus(i), nil
			}
		}

		return IntegrationStatusUnknown, fmt.Errorf("invalid integration status: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return IntegrationStatusUnknown, fmt.Errorf("cannot parse %v to integration status", v)
		}
		return IntegrationStatus(uint8(v)), nil
	case uint8:
		return IntegrationStatus(v), nil
	case IntegrationStatus:
		return v, nil
	default:
		return IntegrationStatusUnknown, fmt.Errorf("cannot parse %T to integration status", s)
	}
}

// Return string representation of the IntegrationStatus.
func (s IntegrationStatus) String() string {
	if s >= integrationStatusTerminator {
		return integrationStatusNames[0]
	}
	return integrationStatusNames[s]
}

func (t IntegrationStatus) Uint8() uint8 {
	return uint8(t)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (t IntegrationStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

func (t *IntegrationStatus) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *t, err = ParseIntegrationStatus(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *IntegrationStatus) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseIntegrationStatus(x)
		return err
	case []byte:
		*s, err = ParseIntegrationStatus(string(x))
		return err
	}
	return fmt.Errorf("cannot scan %T into a integration status", src)
}

func (s IntegrationStatus) Value() (driver.Value, error) {
	return s.String(), nil
}
