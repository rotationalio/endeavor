package api_test

// Unit tests for APIv2 schema types.

import (
	"net/http"
	"testing"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

//=============================================================================
// Schema Validation
//=============================================================================

// TestSchemaValidate verifies schema create/update validation rules.
func TestSchemaValidate(t *testing.T) {
	t.Run("validate calls dto read only checks", func(t *testing.T) {
		s := &api.Schema{
			DTO:      api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
			Name:     "Output Schema",
			MimeType: "application/schema+json",
			Version:  "v1.0.0",
			Data:     `{"type": "object"}`,
		}
		validation.RequireValidationFields(t, s.Validate(http.MethodPost), "id", "created", "modified")
	})

	t.Run("create requires core fields", func(t *testing.T) {
		err := (&api.Schema{}).Validate(http.MethodPost)
		validation.RequireValidationFields(t, err, "name", "mime_type", "version", "mime_type")
	})
}
