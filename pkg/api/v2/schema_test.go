package api_test

// Unit tests for APIv2 schema types.

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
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

//=============================================================================
// Schema File Upload
//=============================================================================

func TestSchemaReadFile(t *testing.T) {
	const filename = "test-output-schema.json"
	const data = `{"type":"object"}`

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", filename)
	require.NoError(t, err)
	_, err = part.Write([]byte(data))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	form, err := multipart.NewReader(body, writer.Boundary()).ReadForm(1024 * 1024)
	require.NoError(t, err)
	defer form.RemoveAll()

	file := form.File["file"][0]
	t.Run("defaults omitted MIME type", func(t *testing.T) {
		s := &api.Schema{File: file}
		require.NoError(t, s.ReadFile())
		require.Equal(t, filename, s.Name)
		require.Equal(t, data, s.Data)
		require.Equal(t, mime.ApplicationSchemaJSON.String(), s.MimeType)
	})

	t.Run("preserves explicit MIME type", func(t *testing.T) {
		s := &api.Schema{File: file, MimeType: mime.ApplicationJSON.String()}
		require.NoError(t, s.ReadFile())
		require.Equal(t, mime.ApplicationJSON.String(), s.MimeType)
	})
}
