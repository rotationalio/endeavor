package operations

import (
	"strings"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

func parseULIDOrSlug(value string) (any, error) {
	value = strings.TrimSpace(value)
	if id, err := ulid.Parse(value); err == nil {
		return id, nil
	}
	if validationErr := api.ValidateIdentifier("identifier", value); validationErr != nil {
		return nil, errors.ValidationError(nil, validationErr)
	}
	return value, nil
}
