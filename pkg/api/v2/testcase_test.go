package api_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
	"go.rtnl.ai/x/validation"
)

// TODO: impelement tests
func TestTestCase(t *testing.T) {
	t.Run("New", func(t *testing.T) {})

	t.Run("NewList", func(t *testing.T) {})

	t.Run("URL", func(t *testing.T) {})

}

// TestTestCaseVersion verifies conversion from store models.TestCaseVersion to the
// public API representation, including attachment download URL generation.
func TestTestCaseVersion(t *testing.T) {
	t.Run("New", func(t *testing.T) {
		// Configure the server origin so NewMedia resolves full download URLs, and
		// restore the previous value when the test finishes.
		prevOrigin := api.GetOrigin().String()
		require.NoError(t, api.SetOrigin("https://endeavor.example.com"))
		t.Cleanup(func() { require.NoError(t, api.SetOrigin(prevOrigin)) })

		// Nil store models should safely convert to nil without panicking.
		require.Nil(t, api.NewTestCaseVersion(nil))

		// Construct a store TestCaseVersion containing media attachments backed by
		// internal blobstore URIs (both s3:// and file://) as well as a nil entry
		// and a filename with spaces and reserved URL characters (# and ?) that
		// require path escaping.
		s3AttachmentID := ulid.MustParse("01KY7Q2SE0P71JDRHXVSN7XZ79")
		fileAttachmentID := ulid.MustParse("01KY7Q3V9112PT4TAKKWRCPVPN")
		created := fields.TimeNow()
		version := &models.TestCaseVersion{
			ID:            ulid.MustParse("01KY7Q2ZK7EEBBK94EYS3KHXAS"),
			Version:       1,
			Context:       fields.NullJSONB{JSONB: fields.JSONB(`{"color":"red"}`), Valid: true},
			ContextType:   mime.ApplicationJSON,
			InputModality: modality.Text | modality.Image,
			Created:       created,
			Attachments: []*models.Media{
				{
					// First attachment simulates an S3-backed media blob.
					BaseModel:   tidal.BaseModel{ID: s3AttachmentID, Created: created},
					Name:        "diagram.png",
					Description: sql.NullString{String: "Architecture diagram", Valid: true},
					URI:         "s3://endeavor-blobs/aa/bb/diagram.png",
					ContentType: mime.ImagePNG,
				},
				// Nil attachment entries in the slice should be skipped gracefully.
				nil,
				{
					// Second attachment simulates a local filesystem blob with a filename
					// containing spaces and special characters that must be URL-escaped.
					BaseModel:   tidal.BaseModel{ID: fileAttachmentID, Created: created},
					Name:        "my file #1?.txt",
					URI:         "file:///var/lib/endeavor/blobs/cc/dd/file.txt",
					ContentType: mime.TextPlain,
				},
			},
		}

		// Convert the store model to the API DTO.
		out := api.NewTestCaseVersion(version)
		require.NotNil(t, out)

		// Verify top-level test case version metadata is preserved.
		require.Equal(t, version.ID, out.ID)
		require.Equal(t, version.Version, out.Version)
		require.Equal(t, api.NestedJSON(`{"color":"red"}`), out.Context)
		require.Equal(t, mime.ApplicationJSON, out.ContextType)
		require.Equal(t, modality.Text|modality.Image, out.InputModality)
		require.Equal(t, created.Time(), out.Created)

		// Only the two non-nil attachments should be included in the output.
		require.Len(t, out.Attachments, 2)

		// Verify the S3-backed attachment is converted to an api.Media value using the
		// full authenticated media download URL and never leaks the internal s3:// URI.
		require.NotContains(t, out.Attachments[0].DownloadURL, "s3://")
		require.NotContains(t, out.Attachments[0].DownloadURL, "file://")

		zeroSize := int64(0)
		require.Equal(t, &api.Media{
			DTO:         api.DTO{ID: s3AttachmentID, Created: created.Time()},
			Name:        "diagram.png",
			Description: "Architecture diagram",
			ContentType: mime.ImagePNG,
			FileSize:    &zeroSize,
			DownloadURL: "https://endeavor.example.com/v2/media/" + s3AttachmentID.String() + "/download/diagram.png",
		}, out.Attachments[0])

		// Verify the filesystem-backed attachment URL-escapes the filename for the
		// full download URL and never leaks the internal file:// URI.
		require.NotContains(t, out.Attachments[1].DownloadURL, "s3://")
		require.NotContains(t, out.Attachments[1].DownloadURL, "file://")

		require.Equal(t, &api.Media{
			DTO:         api.DTO{ID: fileAttachmentID, Created: created.Time()},
			Name:        "my file #1?.txt",
			ContentType: mime.TextPlain,
			FileSize:    &zeroSize,
			DownloadURL: "https://endeavor.example.com/v2/media/" + fileAttachmentID.String() + "/download/my%20file%20%231%3F.txt",
		}, out.Attachments[1])
	})
}

func TestTestCaseCreate(t *testing.T) {
	t.Run("Models", func(t *testing.T) {
		input := &api.TestCaseCreate{
			Title:         "First version",
			Context:       "Example input",
			ContextType:   mime.TextPlain,
			InputModality: modality.Text,
		}
		_, version, err := input.Models()
		require.NoError(t, err, "a text test case should produce a version")
		require.NotNil(t, version, "the initial version must be available for storage")
		require.Equal(t, 1, version.Version, "new test cases should start at version one like imports")
	})

	t.Run("Normalize", func(t *testing.T) {
		input := &api.TestCaseCreate{
			Title:       "  Red Line Drawing  ",
			Description: "\t \t \n  This is a test description for a red line drawing  \t\n\r",
			Context:     `{"color": "red", "style": "line drawing"}`,
			ContextType: mime.ApplicationJSON,
			Attachments: []ulid.ULID{
				ulid.MustParse("01KY7Q2SE0P71JDRHXVSN7XZ79"),
				{},
				{},
				ulid.MustParse("01KY7Q3V9112PT4TAKKWRCPVPN"),
				{},
			},
			TaskID:       ulid.MustParse("01KY7Q2ZK7EEBBK94EYS3KHXAS"),
			ExperimentID: ulid.MustParse("01KY7Q34DV6SVNHRH538KAH2Q3"),
		}

		expected := &api.TestCaseCreate{
			Title:       "Red Line Drawing",
			Description: "This is a test description for a red line drawing",
			Context:     `{"color": "red", "style": "line drawing"}`,
			ContextType: mime.ApplicationJSON,
			Attachments: []ulid.ULID{
				ulid.MustParse("01KY7Q2SE0P71JDRHXVSN7XZ79"),
				ulid.MustParse("01KY7Q3V9112PT4TAKKWRCPVPN"),
			},
			TaskID:       ulid.MustParse("01KY7Q2ZK7EEBBK94EYS3KHXAS"),
			ExperimentID: ulid.MustParse("01KY7Q34DV6SVNHRH538KAH2Q3"),
		}

		input.Normalize()
		require.Equal(t, expected, input, "normalization should cause input to match expected")
	})

	t.Run("Validate", func(t *testing.T) {
		t.Run("Valid", func(t *testing.T) {
			testCases := []*api.TestCaseCreate{
				{
					Title:         "Red Line Drawing",
					Description:   "This is a test description for a red line drawing",
					Context:       `{"color": "red", "style": "line drawing"}`,
					ContextType:   mime.ApplicationJSON,
					InputModality: modality.Text | modality.Image,
					Attachments: []ulid.ULID{
						ulid.MustParse("01KY7Q2SE0P71JDRHXVSN7XZ79"),
					},
				},
				{
					Title:         "Red Line Drawing",
					Context:       `{"color": "red", "style": "line drawing"}`,
					ContextType:   mime.ApplicationJSON,
					InputModality: modality.Text,
				},
				{
					Title:         "Red Line Drawing",
					Description:   "This is a test description for a red line drawing",
					Context:       `{"context": "create a red line drawing"}`,
					ContextType:   mime.TextPlain,
					InputModality: modality.Text,
				},
			}

			t.Run("MethodPut", func(t *testing.T) {
				for i, tc := range testCases {
					err := tc.Validate(http.MethodPut)
					require.NoError(t, err, "expected test case %d to be valid", i)
				}
			})

			t.Run("MethodPost", func(t *testing.T) {
				additionTestCases := []*api.TestCaseCreate{
					{
						Title:         "Red Line Drawing",
						Description:   "This is a test description for a red line drawing",
						Context:       `{"context": "create a red line drawing"}`,
						ContextType:   mime.TextPlain,
						InputModality: modality.Text,
						TaskID:        ulid.MustParse("01KY7Q2ZK7EEBBK94EYS3KHXAS"),
					},
					{
						Title:         "Red Line Drawing",
						Description:   "This is a test description for a red line drawing",
						Context:       `{"context": "create a red line drawing"}`,
						ContextType:   mime.TextPlain,
						InputModality: modality.Text,
						ExperimentID:  ulid.MustParse("01KY7Q34DV6SVNHRH538KAH2Q3"),
					},
					{
						Title:         "Red Line Drawing",
						Description:   "This is a test description for a red line drawing",
						Context:       `{"color": "red", "style": "line drawing"}`,
						ContextType:   mime.ApplicationJSON,
						InputModality: modality.Text | modality.Image,
						Attachments: []ulid.ULID{
							ulid.MustParse("01KY7Q2SE0P71JDRHXVSN7XZ79"),
						},
						TaskID:       ulid.MustParse("01KY7Q2ZK7EEBBK94EYS3KHXAS"),
						ExperimentID: ulid.MustParse("01KY7Q34DV6SVNHRH538KAH2Q3"),
					},
				}

				for i, tc := range testCases {
					err := tc.Validate(http.MethodPost)
					require.NoError(t, err, "expected test case %d to be valid", i)
				}

				for i, tc := range additionTestCases {
					err := tc.Validate(http.MethodPost)
					require.NoError(t, err, "expected additional test case %d to be valid", i)
				}
			})
		})

		t.Run("Invalid", func(t *testing.T) {
			testCases := []struct {
				input *api.TestCaseCreate
				err   *validation.FieldError
			}{
				{
					input: &api.TestCaseCreate{
						Description: "This is a test description for a red line drawing",
						Context:     `{"color": "red", "style": "line drawing"}`,
						ContextType: mime.ApplicationJSON,
					},
					err: validation.Missing("title"),
				},
				{
					input: &api.TestCaseCreate{
						Title:       "Red Line Drawing",
						ContextType: mime.TextPlain,
					},
					err: validation.Missing("context"),
				},
				{
					input: &api.TestCaseCreate{
						Title:   "Red Line Drawing",
						Context: `{"context": "create a red line drawing"}`,
					},
					err: validation.OneOfMissing("context_type", "input_modality"),
				},
				{
					input: &api.TestCaseCreate{
						Title:       "Red Line Drawing",
						Context:     `{"context": "create a red line drawing"}`,
						ContextType: mime.ImagePNG,
					},
					err: validation.Incorrect("context_type", "context type must be text or application"),
				},
				{
					input: &api.TestCaseCreate{
						Title: "Red Line Drawing",
					},
					err: validation.OneOfMissing("context_type", "input_modality"),
				},
				{
					input: &api.TestCaseCreate{
						Title:       "Red Line Drawing",
						Context:     `{"color": "red", "style": "line drawing"}`,
						ContextType: mime.ApplicationJSON,
					},
					err: validation.Incorrect("input_modality", "input modality must contain text if context is present"),
				},
			}

			t.Run("MethodPut", func(t *testing.T) {
				additionalTestCases := []struct {
					input *api.TestCaseCreate
					err   *validation.FieldError
				}{
					{
						input: &api.TestCaseCreate{
							Title:         "Minimal",
							Context:       `{"color": "red", "style": "line drawing"}`,
							ContextType:   mime.ApplicationJSON,
							InputModality: modality.Text,
							TaskID:        ulid.MustParse("01KY7Q2ZK7EEBBK94EYS3KHXAS"),
						},
						err: validation.Incorrect("task_id", "task associations are only allowed on create"),
					},
					{
						input: &api.TestCaseCreate{
							Title:         "Minimal",
							Context:       `{"color": "red", "style": "line drawing"}`,
							ContextType:   mime.ApplicationJSON,
							InputModality: modality.Text,
							ExperimentID:  ulid.MustParse("01KY7Q2ZK7EEBBK94EYS3KHXAS"),
						},
						err: validation.Incorrect("experiment_id", "experiment associations are only allowed on create"),
					},
				}

				for i, tc := range testCases {
					err := tc.input.Validate(http.MethodPut)
					validation.RequireValidation(t, err, tc.err, "expected validation error for test case %d", i)
				}

				for i, tc := range additionalTestCases {
					err := tc.input.Validate(http.MethodPut)
					validation.RequireValidation(t, err, tc.err, "expected validation error for additional test case %d", i)
				}
			})

			t.Run("MethodPost", func(t *testing.T) {
				for i, tc := range testCases {
					err := tc.input.Validate(http.MethodPost)
					validation.RequireValidation(t, err, tc.err, "expected validation error for test case %d", i)
				}
			})
		})
	})
}

// Confirms object context input normalizes into structured JSON and rejects
// conflicting representations.
func TestTestCaseCreateContextJSON(t *testing.T) {
	for _, context := range []map[string]any{{}, {"customer_name": "Avery"}} {
		input := &api.TestCaseCreate{
			Title:         "Structured context",
			InputModality: modality.Text,
			ContextJSON:   &context,
		}

		err := input.ValidateCreate()
		require.NoError(t, err)
		_, version, err := input.Models()
		require.NoError(t, err)
		require.Equal(t, mime.ApplicationJSON, version.ContextType)
		require.True(t, version.Context.Valid)
		require.JSONEq(t, mustJSON(t, context), string(version.Context.JSONB))

		response, err := json.Marshal(api.NewTestCaseVersion(version))
		require.NoError(t, err)
		var responseFields map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(response, &responseFields))
		require.JSONEq(t, mustJSON(t, context), string(responseFields["context"]))
		require.NotContains(t, string(response), "context_json")
	}

	context := map[string]any{"customer_name": "Avery"}
	conflicting := &api.TestCaseCreate{
		Title:         "Conflict",
		Context:       `{"customer_name":"Jordan"}`,
		ContextType:   mime.ApplicationJSON,
		InputModality: modality.Text,
		ContextJSON:   &context,
	}
	require.ErrorContains(t, conflicting.ValidateCreate(), "cannot be combined with context or context_type")
}

// Confirms updates preserve read-only metadata while applying PATCH and PUT semantics.
func TestTestCaseUpdateConversions(t *testing.T) {
	created := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	caseID, versionID, attachmentID := ulid.Make(), ulid.Make(), ulid.Make()
	current := &api.TestCase{
		DTO:         api.DTO{ID: caseID, Created: created},
		Title:       "Current title",
		Description: "Current description",
		Latest: &api.TestCaseVersion{
			ID:            versionID,
			Version:       3,
			Context:       api.NestedJSON(`{"context":"before"}`),
			ContextType:   mime.TextPlain,
			InputModality: modality.Text,
			Created:       created,
			Attachments:   []*api.Media{{DTO: api.DTO{ID: attachmentID}}},
		},
	}

	// PATCH changes only supplied fields and preserves identity and version metadata.
	description := "Patched description"
	patched, err := (api.TestCaseUpdate{Description: &description}).Patch(current)
	require.NoError(t, err)
	require.Equal(t, caseID, patched.ID)
	require.Equal(t, created, patched.Created)
	require.Equal(t, "Current title", patched.Title)
	require.Equal(t, description, patched.Description)
	require.Equal(t, versionID, patched.Latest.ID)
	require.Equal(t, created, patched.Latest.Created)
	require.Equal(t, current.Latest.Context, patched.Latest.Context)
	require.Equal(t, attachmentID, patched.Latest.Attachments[0].ID)

	// PUT clears omitted writable fields but retains read-only metadata from current.
	title := "Replacement title"
	text := `{"customer_name":"Avery"}`
	contextType := mime.ApplicationJSON
	modalityValue := modality.Text
	put, err := (api.TestCaseUpdate{
		Title:         &title,
		Context:       &text,
		ContextType:   &contextType,
		InputModality: &modalityValue,
	}).Put(current)
	require.NoError(t, err)
	require.Equal(t, caseID, put.ID)
	require.Equal(t, created, put.Created)
	require.Equal(t, title, put.Title)
	require.Empty(t, put.Description)
	require.Equal(t, versionID, put.Latest.ID)
	require.Equal(t, created, put.Latest.Created)
	require.JSONEq(t, text, string(put.Latest.Context))
	require.Empty(t, put.Latest.Attachments)

	// An empty PUT zeros every writable field without erasing identity or version metadata.
	emptyPut, err := (api.TestCaseUpdate{}).Put(current)
	require.NoError(t, err)
	require.Equal(t, caseID, emptyPut.ID)
	require.Equal(t, created, emptyPut.Created)
	require.Empty(t, emptyPut.Title)
	require.Empty(t, emptyPut.Description)
	require.Equal(t, versionID, emptyPut.Latest.ID)
	require.Equal(t, 3, emptyPut.Latest.Version)
	require.Equal(t, created, emptyPut.Latest.Created)
	require.Empty(t, emptyPut.Latest.Context)
	require.True(t, emptyPut.Latest.ContextType.IsUnknown())
	require.Zero(t, emptyPut.Latest.InputModality)
	require.Empty(t, emptyPut.Latest.Attachments)

	// The object convenience field replaces both context values when used alone.
	contextJSON := map[string]any{}
	fromObject, err := (api.TestCaseUpdate{ContextJSON: &contextJSON}).Patch(current)
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(fromObject.Latest.Context))
	require.Equal(t, mime.ApplicationJSON, fromObject.Latest.ContextType)
}

// TODO: impelement tests
func TestTestCaseListQuery(t *testing.T) {
	t.Run("Normalize", func(t *testing.T) {})

	t.Run("Validate", func(t *testing.T) {
		t.Run("Valid", func(t *testing.T) {})
		t.Run("Invalid", func(t *testing.T) {})
	})

	t.Run("Filter", func(t *testing.T) {})

	t.Run("AgentParam", func(t *testing.T) {})
	t.Run("TaskParam", func(t *testing.T) {})
	t.Run("ExperimentParam", func(t *testing.T) {})
}

// Serializes a value for JSON equality assertions.
func mustJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	require.NoError(t, err)
	return string(data)
}
