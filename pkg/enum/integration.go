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
	IntegrationStatusAuthRequired
	integrationStatusTerminator
)

var integrationStatusNames = [integrationStatusTerminator][3]string{
	{"unknown", "badge rounded-pill badge-subtle-secondary", "far fa-question-circle"},
	{"pending", "badge rounded-pill badge-subtle-info", "far fa-clock"},
	{"disabled", "badge rounded-pill badge-subtle-secondary", "far fa-ban"},
	{"disconnected", "badge rounded-pill badge-subtle-secondary", "far fa-plug"},
	{"initializing", "badge rounded-pill badge-subtle-warning", "far fa-spinner"},
	{"connected", "badge rounded-pill badge-subtle-success", "far fa-check-circle"},
	{"error", "badge rounded-pill badge-subtle-danger", "far fa-circle-xmark"},
	{"auth_required", "badge rounded-pill badge-subtle-warning", "far fa-key"},
}

func ParseIntegrationStatus(s any) (IntegrationStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return IntegrationStatusUnknown, nil
		}

		for i, name := range integrationStatusNames {
			if name[0] == s {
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

func (s IntegrationStatus) names() [3]string {
	switch {
	case s < integrationStatusTerminator:
		return integrationStatusNames[s]
	default:
		return integrationStatusNames[0]
	}
}

// Return string representation of the IntegrationStatus.
func (s IntegrationStatus) String() string {
	return s.names()[0]
}

// BadgeColor returns the CSS class for the badge display of this IntegrationStatus.
func (s IntegrationStatus) BadgeColor() string {
	return s.names()[1]
}

// Icon returns the Font Awesome icon class for this IntegrationStatus.
func (s IntegrationStatus) Icon() string {
	return s.names()[2]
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
