package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type ReviewStatus uint8

const (
	ReviewStatusUnknown ReviewStatus = iota
	ReviewStatusInvited
	ReviewStatusStarted
	ReviewStatusInProgress
	ReviewStatusCompleted
	ReviewStatusArchived

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	reviewStatusTerminator
)

var reviewStatusNames = [6][2]string{
	{"unknown", "muted"},
	{"invited", "info"},
	{"started", "info"},
	{"in progress", "primary"},
	{"completed", "success"},
	{"archived", "secondary"},
}

func ParseReviewStatus(s any) (ReviewStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return ReviewStatusUnknown, nil
		}

		for i, name := range reviewStatusNames {
			if name[0] == s {
				return ReviewStatus(i), nil
			}
		}

		return ReviewStatusUnknown, fmt.Errorf("invalid review status: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return ReviewStatusUnknown, fmt.Errorf("cannot parse %v to ReviewStatus", v)
		}
		return ReviewStatus(uint8(v)), nil
	case uint8:
		return ReviewStatus(v), nil
	case ReviewStatus:
		return v, nil
	default:
		return ReviewStatusUnknown, fmt.Errorf("cannot parse %T to ReviewStatus", s)
	}
}

func (s ReviewStatus) String() string {
	if s >= reviewStatusTerminator {
		return reviewStatusNames[0][0]
	}
	return reviewStatusNames[s][0]
}

func (s ReviewStatus) BadgeColor() string {
	return reviewStatusNames[s][1]
}

func (s ReviewStatus) Uint8() uint8 {
	return uint8(s)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m ReviewStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *ReviewStatus) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *m, err = ParseReviewStatus(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *ReviewStatus) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseReviewStatus(x)
		return err
	case []byte:
		*s, err = ParseReviewStatus(string(x))
		return err
	}
	return fmt.Errorf("cannot scan %T into a review status", src)
}

func (s ReviewStatus) Value() (driver.Value, error) {
	return s.String(), nil
}
