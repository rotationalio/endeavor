package models_test

import (
	"database/sql"
	"testing"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// TestCase
//=============================================================================

// TestTestCaseCRUDConformance verifies TestCase satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTestCaseCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TestCase]{
		Table:  "test_cases",
		Create: suite.NewTestCase,
		Update: suite.UpdateTestCase,
	})
}

func TestTestCase_ValidateInvalid(t *testing.T) {
	t.Run("MissingTitle", func(t *testing.T) {
		tc := &TestCase{}
		require.ErrorIs(t, tc.Validate(0), errors.ErrNotNull)
	})
}

//=============================================================================
// TestCaseVersion
//=============================================================================

// TestTestCaseVersionCRUDConformance verifies TestCaseVersion satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTestCaseVersionCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TestCaseVersion]{
		Table:  "test_case_versions",
		Create: suite.NewTestCaseVersion,
		Update: suite.UpdateTestCaseVersion,
	})
}

//=============================================================================
// TestCaseAttachment
//=============================================================================

// TestTestCaseAttachmentCRUDConformance verifies TestCaseAttachment satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTestCaseAttachmentCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TestCaseAttachment]{
		Table:  "test_case_attachments",
		Create: suite.NewTestCaseAttachment,
		Update: func(_ *TestCaseAttachment) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is test_case_id + media_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestTestCaseAttachmentCustomCRUD verifies TestCaseAttachment Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestTestCaseAttachmentCustomCRUD() {
	testCompositeRoundTrip(s, "test_case_attachments", []string{"test_case_version_id", "media_id"},
		func() *TestCaseAttachment { return suite.NewTestCaseAttachment() },
		func(row *TestCaseAttachment) []sql.NamedArg {
			return []sql.NamedArg{
				sql.Named("test_case_version_id", row.TestCaseVersionID),
				sql.Named("media_id", row.MediaID),
			}
		},
	)
}
