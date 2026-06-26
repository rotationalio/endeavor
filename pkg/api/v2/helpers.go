package api

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Parsing Helpers
//=============================================================================

// ParseULID parses a required ULID request value and returns a field-aware error.
func ParseULID(field, value string) (id ulid.ULID, err error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return ulid.ULID{}, errors.MissingField(field)
	}

	if id, err = ulid.Parse(raw); err != nil {
		return ulid.ULID{}, errors.IncorrectField(field, "must be a valid ULID")
	}

	return id, nil
}

// ParseOptionalULID parses an optional ULID request value when present.
func ParseOptionalULID(field, value string) (id ulid.ULID, ok bool, err error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return ulid.ULID{}, false, nil
	}

	if id, err = ulid.Parse(raw); err != nil {
		return ulid.ULID{}, false, errors.IncorrectField(field, "must be a valid ULID")
	}

	return id, true, nil
}

//=============================================================================
// Nullable to Value Helpers
//=============================================================================

// stringValue returns the string from a nullable DB field or empty if invalid.
func stringValue(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

// stringArrayValue returns the string array from a nullable DB field or nil if invalid.
func stringArrayValue(value fields.NullStringArray) []string {
	if !value.Valid {
		return nil
	}

	return []string(value.StringArray)
}

// timeValue returns the time from a nullable DB field or zero if invalid.
func timeValue(value sql.NullTime) time.Time {
	if !value.Valid {
		return time.Time{}
	}
	return value.Time
}

// ulidValue returns the ULID from a nullable DB field or zero if invalid.
func ulidValue(value ulid.NullULID) ulid.ULID {
	if !value.Valid {
		return ulid.ULID{}
	}
	return value.ULID
}

// jsonValue returns JSON data from a nullable DB field or nil if invalid.
func jsonValue(value fields.NullJSONB) json.RawMessage {
	if !value.Valid {
		return nil
	}
	return json.RawMessage(value.JSONB)
}

// modalityValue returns the modality bitmask from a nullable DB field or zero.
func modalityValue(value modality.NullModality) modality.Modality {
	m, ok := value.ToModality()
	if !ok {
		return 0
	}
	return m
}

//=============================================================================
// Value to Nullable Helpers
//=============================================================================

// nullString returns a nullable string from a value.
func nullString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

// nullStringArray returns a nullable string array from a value.
func nullStringArray(value []string) fields.NullStringArray {
	return fields.NullStringArray{StringArray: fields.StringArray(value), Valid: len(value) > 0}
}

// nullTime returns a nullable timestamp from a value.
func nullTime(value time.Time) sql.NullTime {
	return sql.NullTime{Time: value, Valid: !value.IsZero()}
}

// nullULID returns a nullable ULID from a value.
func nullULID(value ulid.ULID) ulid.NullULID {
	return ulid.NullULID{ULID: value, Valid: !value.IsZero()}
}

// nullJSON returns nullable JSON data from a raw JSON value.
func nullJSON(value json.RawMessage) fields.NullJSONB {
	return fields.NullJSONB{JSONB: fields.JSONB(value), Valid: len(value) > 0}
}

//=============================================================================
// Nullable to Pointer Helpers
//=============================================================================

// int32Ptr returns a pointer to a nullable int32, or nil if invalid.
func int32Ptr(value sql.NullInt32) *int32 {
	if !value.Valid {
		return nil
	}
	v := value.Int32
	return &v
}

// int64Ptr returns a pointer to a nullable int64, or nil if invalid.
func int64Ptr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	v := value.Int64
	return &v
}

// float64Ptr returns a pointer to a nullable float64, or nil if invalid.
func float64Ptr(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	v := value.Float64
	return &v
}

// boolPtr returns a pointer to a nullable bool, or nil if invalid.
func boolPtr(value sql.NullBool) *bool {
	if !value.Valid {
		return nil
	}
	v := value.Bool
	return &v
}

//=============================================================================
// Pointer to Nullable Helpers
//=============================================================================

// nullInt32FromPtr returns a nullable int32 from an optional pointer.
func nullInt32FromPtr(value *int32) sql.NullInt32 {
	if value == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: *value, Valid: true}
}

// nullInt64FromPtr returns a nullable int64 from an optional pointer.
func nullInt64FromPtr(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}

// nullFloat64FromPtr returns a nullable float64 from an optional pointer.
func nullFloat64FromPtr(value *float64) sql.NullFloat64 {
	if value == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *value, Valid: true}
}

// nullBoolFromPtr returns a nullable bool from an optional pointer.
func nullBoolFromPtr(value *bool) sql.NullBool {
	if value == nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: *value, Valid: true}
}
