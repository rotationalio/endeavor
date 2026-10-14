package api

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/slugify"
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

// ValidateIdentifier validates that the string value is either a ULID or a slug.
func ValidateIdentifier(field, value string) *errors.FieldError {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.MissingField(field)
	}

	// Attempt to parse the value as a ULID.
	var err error
	if _, err = ulid.Parse(value); err != nil {
		// If we can't parse a ULID, validate if it is a slug.
		if err = slugify.Validate(value); err != nil {
			return errors.IncorrectField(field, "identifier must be a valid ulid or slug")
		}
	}

	// Was either a valid ULID or slug if we reach here.
	return nil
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

// ulidValue returns the ULID from a nullable DB field or zero if invalid.
func ulidValue(value ulid.NullULID) ulid.ULID {
	if !value.Valid {
		return ulid.ULID{}
	}
	return value.ULID
}

// jsonValue returns JSON data from a nullable DB field or nil if invalid.
func jsonValue(value fields.NullJSONB) NestedJSON {
	if !value.Valid {
		return nil
	}
	return NestedJSON(value.JSONB)
}

// modalityValue returns the modality bitmask from a nullable DB field or zero.
func modalityValue(value modality.NullModality) modality.Modality {
	m, ok := value.ToModality()
	if !ok {
		return 0
	}
	return m
}

// capabilityValue returns the capability bitmask from a nullable DB field or zero.
func capabilityValue(value capabilities.NullModelCapability) capabilities.ModelCapability {
	c, ok := value.ToCapability()
	if !ok {
		return 0
	}
	return c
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

// nullULID returns a nullable ULID from a value.
func nullULID(value ulid.ULID) ulid.NullULID {
	return ulid.NullULID{ULID: value, Valid: !value.IsZero()}
}

// nullJSON returns nullable JSON data from a raw JSON value.
func nullJSON(value NestedJSON) fields.NullJSONB {
	return fields.NullJSONB{JSONB: fields.JSONB(value), Valid: !value.IsZero()}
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
// Optional Value Helpers
//=============================================================================

// ptrTo returns a pointer to a copy of the value.
func ptrTo[T any](value T) *T {
	return &value
}

// valueOf returns the value pointed to by an optional field or the zero value if nil.
func valueOf[T any](value *T) T {
	if value == nil {
		var zero T
		return zero
	}
	return *value
}

//=============================================================================
// Pointer to Nullable Helpers
//=============================================================================

// nullBoolFromPtr returns a nullable bool from an optional pointer.
func nullBoolFromPtr(value *bool) sql.NullBool {
	if value == nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: *value, Valid: true}
}
