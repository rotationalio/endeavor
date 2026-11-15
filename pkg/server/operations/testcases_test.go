package operations_test

import (
	"context"
	"database/sql"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
)

// Checks that metadata-only updates preserve the latest version and content
// changes create a new one.
func TestUpdateTestCase(t *testing.T) {
	description := "Updated description"
	contextJSON := `{"customer":"new"}`
	putTitle := "Replacement title"
	putContext := `{"customer":"put"}`
	putContextType := mime.ApplicationJSON
	emptyContext := map[string]any{}
	putModality := modality.Text
	attachmentID := ulid.Make()
	attachmentIDs := []ulid.ULID{attachmentID}
	attachmentModality := modality.Text | modality.Image
	tests := []struct {
		name            string
		method          string
		update          api.TestCaseUpdate
		wantTitle       string
		wantDescription string
		wantContext     string
		wantAttachment  ulid.ULID
		wantNewVersion  bool
	}{
		{
			name:            "empty object context update",
			method:          http.MethodPatch,
			update:          api.TestCaseUpdate{ContextJSON: &emptyContext},
			wantTitle:       "Original title",
			wantDescription: "Original description",
			wantContext:     `{}`,
			wantNewVersion:  true,
		},
		{
			name:            "metadata update",
			method:          http.MethodPatch,
			update:          api.TestCaseUpdate{Description: &description},
			wantTitle:       "Original title",
			wantDescription: description,
			wantContext:     `{"customer":"old"}`,
		},
		{
			name:   "attachment update",
			method: http.MethodPatch,
			update: api.TestCaseUpdate{
				InputModality: &attachmentModality,
				Attachments:   &attachmentIDs,
			},
			wantTitle:       "Original title",
			wantDescription: "Original description",
			wantContext:     `{"customer":"old"}`,
			wantAttachment:  attachmentID,
			wantNewVersion:  true,
		},
		{
			name:   "version update",
			method: http.MethodPatch,
			update: api.TestCaseUpdate{
				Context: &contextJSON,
			},
			wantTitle:       "Original title",
			wantDescription: "Original description",
			wantContext:     contextJSON,
			wantNewVersion:  true,
		},
		{
			name:   "replacement update",
			method: http.MethodPut,
			update: api.TestCaseUpdate{
				Title:         &putTitle,
				Context:       &putContext,
				ContextType:   &putContextType,
				InputModality: &putModality,
			},
			wantTitle:      putTitle,
			wantContext:    putContext,
			wantNewVersion: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			st, backend, err := store.OpenMock("mock:///")
			require.NoError(t, err)
			defer st.Close()

			id, versionID, generationID := ulid.Make(), ulid.Make(), ulid.Make()
			created := fields.TimeNow()
			current := &models.TestCase{
				BaseModel:     tidal.BaseModel{ID: id, Created: created, Modified: created},
				Title:         "Original title",
				Description:   sql.NullString{String: "Original description", Valid: true},
				GoldenExample: ulid.NullULID{ULID: generationID, Valid: true},
				Prompt:        fields.NullJSONB{JSONB: fields.JSONB(`{"prompt":"kept"}`), Valid: true},
				GeneratedBy:   fields.NullJSONB{JSONB: fields.JSONB(`{"source":"kept"}`), Valid: true},
				Latest: &models.TestCaseVersion{
					ID:            versionID,
					Version:       3,
					TestCaseID:    id,
					Context:       fields.NullJSONB{JSONB: fields.JSONB(`{"customer":"old"}`), Valid: true},
					ContextType:   mime.ApplicationJSON,
					InputModality: modality.Text,
					GenerationID:  ulid.NullULID{ULID: generationID, Valid: true},
				},
			}
			backend.OnRetrieveTestCase = func(ulid.ULID) (*models.TestCase, error) { return current, nil }
			backend.OnRetrieveMedia = func(id ulid.ULID) (*models.Media, error) {
				require.Equal(t, test.wantAttachment, id)
				return &models.Media{ContentType: mime.ImagePNG}, nil
			}
			backend.OnCreateTestCaseAttachment = func(attachment *models.TestCaseAttachment) (sql.Result, error) {
				require.Equal(t, test.wantAttachment, attachment.MediaID)
				require.Equal(t, current.Latest.ID, attachment.TestCaseVersionID)
				return nil, nil
			}
			backend.OnUpdateTestCase = func(updated *models.TestCase) error {
				require.Equal(t, id, updated.ID)
				require.Equal(t, test.wantTitle, updated.Title)
				require.Equal(t, test.wantDescription, updated.Description.String)
				require.Equal(t, current.GoldenExample, updated.GoldenExample)
				require.Equal(t, current.Prompt, updated.Prompt)
				require.Equal(t, current.GeneratedBy, updated.GeneratedBy)
				require.Equal(t, current.Created, updated.Created)
				require.Equal(t, current.Modified, updated.Modified)
				*current = *updated
				return nil
			}
			backend.OnCreateTestCaseVersion = func(version *models.TestCaseVersion) (sql.Result, error) {
				require.True(t, test.wantNewVersion)
				require.Equal(t, 4, version.Version)
				require.Equal(t, ulid.NullULID{ULID: generationID, Valid: true}, version.GenerationID)
				require.True(t, version.Context.Valid)
				require.JSONEq(t, test.wantContext, string(version.Context.JSONB))
				version.ID = ulid.Make()
				current.Latest = version
				return nil, nil
			}

			// Apply the request through the operation and observe the store writes.
			out, err := operations.UpdateTestCase(context.Background(), st, id, test.method, test.update)

			// Check the returned record, server-owned metadata, and version behavior.
			require.NoError(t, err)
			require.Equal(t, id, out.ID)
			require.Equal(t, created.Time(), out.Created)
			require.Equal(t, generationID, out.GoldenExample)
			require.Equal(t, test.wantTitle, out.Title)
			require.Equal(t, test.wantDescription, out.Description)
			if test.wantNewVersion {
				require.Equal(t, 4, out.Latest.Version)
				require.NotEqual(t, versionID, out.Latest.ID)
			} else {
				require.Equal(t, 3, out.Latest.Version)
				require.Equal(t, versionID, out.Latest.ID)
			}
			require.JSONEq(t, test.wantContext, string(out.Latest.Context))
			backend.AssertCalls(t, mock.UpdateTestCase, 1)
			if test.wantNewVersion {
				backend.AssertCalls(t, mock.CreateTestCaseVersion, 1)
			} else {
				backend.AssertNotCalled(t, mock.CreateTestCaseVersion)
			}
			if test.wantAttachment.IsZero() {
				backend.AssertNotCalled(t, mock.CreateTestCaseAttachment)
			} else {
				backend.AssertCalls(t, mock.RetrieveMedia, 1)
				backend.AssertCalls(t, mock.CreateTestCaseAttachment, 1)
			}
		})
	}
}
