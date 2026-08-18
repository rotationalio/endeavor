package api_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/ulid"
)

// TODO: impelement tests
func TestTestCase(t *testing.T) {
	t.Run("New", func(t *testing.T) {})

	t.Run("NewList", func(t *testing.T) {})

	t.Run("URL", func(t *testing.T) {})

}

// TODO: impelement tests
func TestTestCaseVersion(t *testing.T) {
	t.Run("New", func(t *testing.T) {})
}

func TestTestCaseForm(t *testing.T) {
	// TODO: impelement tests
	t.Run("Models", func(t *testing.T) {})

	t.Run("Normalize", func(t *testing.T) {
		input := &api.TestCaseForm{
			Title:       "  Red Line Drawing  ",
			Description: "\t \t \n  This is a test description for a red line drawing  \t\n\r",
			Context:     `{"color": "red", "style": "line drawing"}`,
			ContextType: media.ApplicationJSON,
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

		expected := &api.TestCaseForm{
			Title:       "Red Line Drawing",
			Description: "This is a test description for a red line drawing",
			Context:     `{"color": "red", "style": "line drawing"}`,
			ContextType: media.ApplicationJSON,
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
			testCases := []*api.TestCaseForm{
				{
					Title:         "Red Line Drawing",
					Description:   "This is a test description for a red line drawing",
					Context:       `{"color": "red", "style": "line drawing"}`,
					ContextType:   media.ApplicationJSON,
					InputModality: modality.Text | modality.Image,
					Attachments: []ulid.ULID{
						ulid.MustParse("01KY7Q2SE0P71JDRHXVSN7XZ79"),
					},
				},
				{
					Title:         "Red Line Drawing",
					Context:       `{"color": "red", "style": "line drawing"}`,
					ContextType:   media.ApplicationJSON,
					InputModality: modality.Text,
				},
				{
					Title:         "Red Line Drawing",
					Description:   "This is a test description for a red line drawing",
					Context:       `{"context": "create a red line drawing"}`,
					ContextType:   media.TextPlain,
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
				additionTestCases := []*api.TestCaseForm{
					{
						Title:         "Red Line Drawing",
						Description:   "This is a test description for a red line drawing",
						Context:       `{"context": "create a red line drawing"}`,
						ContextType:   media.TextPlain,
						InputModality: modality.Text,
						TaskID:        ulid.MustParse("01KY7Q2ZK7EEBBK94EYS3KHXAS"),
					},
					{
						Title:         "Red Line Drawing",
						Description:   "This is a test description for a red line drawing",
						Context:       `{"context": "create a red line drawing"}`,
						ContextType:   media.TextPlain,
						InputModality: modality.Text,
						ExperimentID:  ulid.MustParse("01KY7Q34DV6SVNHRH538KAH2Q3"),
					},
					{
						Title:         "Red Line Drawing",
						Description:   "This is a test description for a red line drawing",
						Context:       `{"color": "red", "style": "line drawing"}`,
						ContextType:   media.ApplicationJSON,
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
				input *api.TestCaseForm
				err   *errors.FieldError
			}{
				{
					input: &api.TestCaseForm{
						Description: "This is a test description for a red line drawing",
						Context:     `{"color": "red", "style": "line drawing"}`,
						ContextType: media.ApplicationJSON,
					},
					err: errors.MissingField("title"),
				},
				{
					input: &api.TestCaseForm{
						Title:       "Red Line Drawing",
						ContextType: media.TextPlain,
					},
					err: errors.MissingField("context"),
				},
				{
					input: &api.TestCaseForm{
						Title:   "Red Line Drawing",
						Context: `{"context": "create a red line drawing"}`,
					},
					err: errors.OneOfMissing("context_type", "input_modality"),
				},
				{
					input: &api.TestCaseForm{
						Title:       "Red Line Drawing",
						Context:     `{"context": "create a red line drawing"}`,
						ContextType: media.ImagePNG,
					},
					err: errors.IncorrectField("context_type", "context type must be text or application"),
				},
				{
					input: &api.TestCaseForm{
						Title: "Red Line Drawing",
					},
					err: errors.OneOfMissing("context_type", "input_modality"),
				},
				{
					input: &api.TestCaseForm{
						Title:       "Red Line Drawing",
						Context:     `{"color": "red", "style": "line drawing"}`,
						ContextType: media.ApplicationJSON,
					},
					err: errors.IncorrectField("input_modality", "input modality must contain text if context is present"),
				},
			}

			t.Run("MethodPut", func(t *testing.T) {
				additionalTestCases := []struct {
					input *api.TestCaseForm
					err   *errors.FieldError
				}{
					{
						input: &api.TestCaseForm{
							Title:         "Minimal",
							Context:       `{"color": "red", "style": "line drawing"}`,
							ContextType:   media.ApplicationJSON,
							InputModality: modality.Text,
							TaskID:        ulid.MustParse("01KY7Q2ZK7EEBBK94EYS3KHXAS"),
						},
						err: errors.IncorrectField("task_id", "task associations are only allowed on create"),
					},
					{
						input: &api.TestCaseForm{
							Title:         "Minimal",
							Context:       `{"color": "red", "style": "line drawing"}`,
							ContextType:   media.ApplicationJSON,
							InputModality: modality.Text,
							ExperimentID:  ulid.MustParse("01KY7Q2ZK7EEBBK94EYS3KHXAS"),
						},
						err: errors.IncorrectField("experiment_id", "experiment associations are only allowed on create"),
					},
				}

				for i, tc := range testCases {
					err := tc.input.Validate(http.MethodPut)
					errtest.RequireValidation(t, err, tc.err, "expected validation error for test case %d", i)
				}

				for i, tc := range additionalTestCases {
					err := tc.input.Validate(http.MethodPut)
					errtest.RequireValidation(t, err, tc.err, "expected validation error for additional test case %d", i)
				}
			})

			t.Run("MethodPost", func(t *testing.T) {
				for i, tc := range testCases {
					err := tc.input.Validate(http.MethodPost)
					errtest.RequireValidation(t, err, tc.err, "expected validation error for test case %d", i)
				}
			})
		})
	})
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
