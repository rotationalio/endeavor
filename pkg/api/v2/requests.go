package api

import (
	"strings"

	"go.rtnl.ai/ulid"
)

// ParseULID parses a required ULID request value and returns a field-aware error.
func ParseULID(field, value string) (id ulid.ULID, err error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return ulid.ULID{}, MissingField(field)
	}

	if id, err = ulid.Parse(raw); err != nil {
		return ulid.ULID{}, IncorrectField(field, "must be a valid ULID")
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
		return ulid.ULID{}, false, IncorrectField(field, "must be a valid ULID")
	}

	return id, true, nil
}
