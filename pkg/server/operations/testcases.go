package operations

import (
	"context"
	"net/http"
	"strings"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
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

// Validates and persists a test case, optionally with an initial version. Attachments
// and associations are checked before anything is written.
func CreateTestCase(ctx context.Context, st *store.Store, in api.TestCaseCreate) (*api.TestCase, error) {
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
			if err := validateAttachments(tx, version); err != nil {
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

// Applies writable changes and creates a version only when context, modality, or
// attachments differ from the latest stored version.
func UpdateTestCase(ctx context.Context, st *store.Store, id ulid.ULID, method string, update api.TestCaseUpdate) (*api.TestCase, error) {
	if method != http.MethodPut && method != http.MethodPatch {
		return nil, errors.Fmt("unsupported test case update method %q", method)
	}

	var updated *models.TestCase
	err := st.WithTx(ctx, nil, func(tx *store.Txn) error {
		current, err := tx.RetrieveTestCase(id)
		if err != nil {
			return errors.Fmt("retrieve test case: %w", err)
		}
		testCase, version, err := update.Model(current, method)
		if err != nil {
			return err
		}
		if version != nil {
			if err := validateAttachments(tx, version); err != nil {
				return err
			}
		}
		if err := tx.UpdateTestCase(testCase); err != nil {
			return errors.Fmt("update test case: %w", err)
		}

		if version != nil {
			latest := current.Latest
			changed := latest == nil
			if latest == nil {
				version.Version = models.InitialTestCaseVersion
			} else if latest.Changed(version) {
				version.Version = latest.Version + 1
				changed = true
			}
			if changed {
				if _, err := tx.CreateTestCaseVersion(version); err != nil {
					return errors.Fmt("create test case version: %w", err)
				}
				for _, attachment := range version.Attachments {
					if _, err := tx.CreateTestCaseAttachment(&models.TestCaseAttachment{
						TestCaseVersionID: version.ID,
						MediaID:           attachment.ID,
					}); err != nil {
						return errors.Fmt("create test case attachment: %w", err)
					}
				}
			}
		}

		if updated, err = tx.RetrieveTestCase(id); err != nil {
			return errors.Fmt("retrieve test case: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return api.NewTestCase(updated), nil
}

// Checks that every attachment exists and that its media type matches the
// version modality, reporting problems as validation errors.
func validateAttachments(tx *store.Txn, version *models.TestCaseVersion) error {
	if version == nil {
		return nil
	}
	allowed := version.InputModality
	missing := version.InputModality &^ modality.Text

	for _, attachment := range version.Attachments {
		if attachment == nil {
			continue
		}
		media, err := tx.RetrieveMedia(attachment.ID)
		if err != nil {
			return errors.Fmt("retrieve attachment: %w", err)
		}

		kind := modality.FromMimeType(media.ContentType)
		if allowed&kind == 0 {
			return errors.ValidationError(nil, validation.Incorrect("attachments",
				"attachment is not compatible with input modality: "+version.InputModality.String()))
		}
		missing &^= kind
	}

	if missing != 0 {
		return errors.ValidationError(nil, validation.Incorrect("attachments",
			"no attachments provided for modalities: "+missing.String()))
	}
	return nil
}
