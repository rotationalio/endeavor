package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// CredentialsType represents the kind of credentials used to authenticate a client.
type CredentialsType uint8

const (
	CredentialsTypeUnknown CredentialsType = iota
	CredentialsTypeAPIKey
	CredentialsTypeToken
	CredentialsTypeBasic
	CredentialsTypeOAuth2Client
	CredentialsTypeOAuth2Refresh

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	credentialsTypeTerminator
)

var credentialsTypeNames = [6]string{
	"unknown", "api_key", "token", "basic", "oauth2_client", "oauth2_refresh",
}

// ParseCredentialsType parses a value (string, number, or CredentialsType) into a CredentialsType.
func ParseCredentialsType(s any) (CredentialsType, error) {
	switch v := s.(type) {
	case string:
		s := strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return CredentialsTypeUnknown, nil
		}

		for i, name := range credentialsTypeNames {
			if name == s {
				return CredentialsType(i), nil
			}
		}

		return CredentialsTypeUnknown, fmt.Errorf("invalid credentials type: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return CredentialsTypeUnknown, fmt.Errorf("cannot parse %v to CredentialsType", v)
		}
		return CredentialsType(uint8(v)), nil
	case uint8:
		return CredentialsType(v), nil
	case CredentialsType:
		return v, nil
	default:
		return CredentialsTypeUnknown, fmt.Errorf("cannot parse %T to CredentialsType", s)
	}
}

func (d CredentialsType) String() string {
	if d >= credentialsTypeTerminator {
		return credentialsTypeNames[0]
	}
	return credentialsTypeNames[d]
}

func (d CredentialsType) Uint8() uint8 {
	return uint8(d)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (d CredentialsType) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

func (d *CredentialsType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *d, err = ParseCredentialsType(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *CredentialsType) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseCredentialsType(x)
		return err
	case []byte:
		*s, err = ParseCredentialsType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into CredentialsType", src)
}

func (s CredentialsType) Value() (driver.Value, error) {
	return s.String(), nil
}
