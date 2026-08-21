package compass_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/ulid"
)

func TestTestCaseUnmarshalJSON(t *testing.T) {
	t.Run("CompassModalities", func(t *testing.T) {
		var tc compass.TestCase
		err := json.Unmarshal([]byte(`{
			"name": "RFP with image",
			"testCase": "context",
			"modalities": ["text", "image"],
			"media": ["picture.png"]
		}`), &tc)
		require.NoError(t, err)
		require.Equal(t, "RFP with image", tc.Name)
		require.True(t, tc.InputModality.IsText())
		require.True(t, tc.InputModality.IsImage())
		require.Equal(t, []string{"picture.png"}, tc.Media)
	})

	t.Run("StudioInputModality", func(t *testing.T) {
		id := ulid.Make()
		payload, err := json.Marshal(map[string]any{
			"name":           "Saved case",
			"testCase":       `{"q":"hello"}`,
			"input_modality": []string{"text", "document"},
			"attachments":    []string{id.String()},
		})
		require.NoError(t, err)

		var tc compass.TestCase
		require.NoError(t, json.Unmarshal(payload, &tc))
		require.True(t, tc.InputModality.IsText())
		require.True(t, tc.InputModality.IsDocument())
		require.Equal(t, []ulid.ULID{id}, tc.Attachments)
	})
}

func TestTestCaseForm(t *testing.T) {
	id := ulid.Make()
	tc := &compass.TestCase{
		Name:          "Case",
		TestCase:      `{"question":"what?"}`,
		InputModality: modality.Image,
		Attachments:   []ulid.ULID{id},
	}

	form := tc.TestCaseForm()
	require.Equal(t, "Case", form.Title)
	require.Equal(t, media.ApplicationJSON, form.ContextType)
	require.True(t, form.InputModality.IsText(), "context requires text modality")
	require.False(t, form.InputModality.IsImage())
	require.Equal(t, []ulid.ULID{id}, form.Attachments)
}

func TestHasAttachment(t *testing.T) {
	id := ulid.Make()
	tc := compass.TestCase{Attachments: []ulid.ULID{id}}
	require.True(t, tc.HasAttachment(id))
	require.False(t, tc.HasAttachment(ulid.Make()))
}
