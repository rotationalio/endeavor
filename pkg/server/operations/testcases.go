package operations

import (
	"context"
	"strings"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
	"go.rtnl.ai/x/validation"
)

// ListTestCases returns API test case DTOs, each with its latest version, for the
// query. At most one of the agent, task, or experiment selectors may be set; with
// none set every test case is listed. The query is validated and normalized in
// place, so callers can read the normalized paging from it afterwards.
func ListTestCases(ctx context.Context, st *store.Store, in *api.TestCaseListQuery) ([]*api.TestCase, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	query := in.Filter("-created")

	var testCases []*models.TestCase
	err := st.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		var cursor tidal.Cursor[*models.TestCase]
		if param, ok := in.AgentParam("agent_"); ok {
			cursor, err = tx.ListTestCasesForAgent(param, query)
		} else if param, ok := in.TaskParam("task_"); ok {
			cursor, err = tx.ListTestCasesForTask(param, query, in.ContextType, in.InputModality)
		} else if param, ok := in.ExperimentParam("experiment_"); ok {
			cursor, err = tx.ListTestCasesForExperiment(param, query)
		} else {
			cursor, err = tx.ListTestCases(query)
		}
		if err != nil {
			return errors.Fmt("list test cases: %w", err)
		}

		testCases, err = cursor.List()
		cursor.CloseRows()
		if err != nil {
			return errors.Fmt("list test cases: %w", err)
		}

		// List queries do not load versions, so attach the latest one to each.
		for _, testCase := range testCases {
			if testCase.Latest, err = latestVersion(tx, testCase.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	out := make([]*api.TestCase, 0, len(testCases))
	for _, testCase := range testCases {
		if testCase != nil {
			out = append(out, api.NewTestCase(testCase))
		}
	}
	return out, nil
}

// RetrieveTestCase returns the test case with its version list and latest
// version. Test cases are addressed by ULID only.
func RetrieveTestCase(ctx context.Context, st *store.Store, id string) (*api.TestCase, error) {
	testCaseID, err := ulid.Parse(strings.TrimSpace(id))
	if err != nil {
		return nil, errors.ValidationError(nil, validation.Incorrect("identifier", "must be a valid ULID"))
	}

	model, err := st.RetrieveTestCase(ctx, testCaseID)
	if err != nil {
		return nil, errors.Fmt("retrieve test case: %w", err)
	}
	return api.NewTestCase(model), nil
}

// latestVersion returns a test case's latest version, or nil if it has none.
func latestVersion(tx *store.Txn, testCaseID ulid.ULID) (*models.TestCaseVersion, error) {
	version, err := tx.RetrieveLatestTestCaseVersion(testCaseID)
	if err != nil {
		if errors.Is(err, tidal.ErrNotFound) {
			return nil, nil
		}
		return nil, errors.Fmt("retrieve latest test case version: %w", err)
	}
	return version, nil
}

// CreateTestCase validates and persists a test case from an API form. The initial
// version is optional: a form with only a title and description creates a test
// case with no versions. Attachments and task or experiment associations are
// verified to exist before anything is written.
func CreateTestCase(ctx context.Context, st *store.Store, in api.TestCaseForm) (*api.TestCase, error) {
	if err := in.ValidateCreate(); err != nil {
		return nil, err
	}

	var created *models.TestCase
	err := st.WithTx(ctx, nil, func(tx *store.Txn) error {
		testCase, version, err := in.Models()
		if err != nil {
			return err
		}
		withVersion := in.HasVersion()
		if withVersion {
			if err := validateAttachments(tx, &in); err != nil {
				return err
			}
		}

		// Associations must point at existing resources.
		if !in.TaskID.IsZero() {
			if _, err := tx.TaskExists(in.TaskID); err != nil {
				return errors.Fmt("retrieve task: %w", err)
			}
		}
		if !in.ExperimentID.IsZero() {
			if _, err := tx.ExperimentExists(in.ExperimentID); err != nil {
				return errors.Fmt("retrieve experiment: %w", err)
			}
		}

		if _, err := tx.CreateTestCase(testCase); err != nil {
			return errors.Fmt("create test case: %w", err)
		}

		if withVersion {
			version.TestCaseID = testCase.ID
			if _, err := tx.CreateTestCaseVersion(version); err != nil {
				return errors.Fmt("create test case version: %w", err)
			}
			for _, attachment := range in.Attachments {
				if _, err := tx.CreateTestCaseAttachment(&models.TestCaseAttachment{
					TestCaseVersionID: version.ID,
					MediaID:           attachment,
				}); err != nil {
					return errors.Fmt("create test case attachment: %w", err)
				}
			}
		}

		if !in.TaskID.IsZero() {
			if _, err := tx.CreateTaskTestCase(&models.TaskTestCase{TaskID: in.TaskID, TestCaseID: testCase.ID}); err != nil {
				return errors.Fmt("associate task: %w", err)
			}
		}
		// The experiment selects the version, not the whole test case.
		if !in.ExperimentID.IsZero() {
			if _, err := tx.CreateExperimentTestCase(&models.ExperimentTestCase{
				ExperimentID:      in.ExperimentID,
				TestCaseVersionID: version.ID,
			}); err != nil {
				return errors.Fmt("associate experiment: %w", err)
			}
		}

		if created, err = tx.RetrieveTestCase(testCase.ID); err != nil {
			return errors.Fmt("retrieve test case: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return api.NewTestCase(created), nil
}

// validateAttachments checks that every attachment exists and that the media
// types match the input modality, reporting problems as validation errors.
func validateAttachments(tx *store.Txn, in *api.TestCaseForm) error {
	allowed := in.InputModality
	missing := in.InputModality &^ modality.Text

	for _, attachment := range in.Attachments {
		media, err := tx.RetrieveMedia(attachment)
		if err != nil {
			return errors.Fmt("retrieve attachment: %w", err)
		}

		kind := DetectModality(media.ContentType)
		if allowed&kind == 0 {
			return errors.ValidationError(nil, validation.Incorrect("attachments",
				"attachment is not compatible with input modality: "+in.InputModality.String()))
		}
		missing &^= kind
	}

	if missing != 0 {
		return errors.ValidationError(nil, validation.Incorrect("attachments",
			"no attachments provided for modalities: "+missing.String()))
	}
	return nil
}

// DetectModality maps a media type to the input modality it satisfies.
func DetectModality(mimeType mime.Type) modality.Modality {
	switch {
	case mimeType.IsText():
		return modality.Text
	case mimeType.IsImage():
		return modality.Image
	case mimeType.IsVideo():
		return modality.Video
	case mimeType.IsAudio():
		return modality.Audio
	default:
		return modality.Document
	}
}
