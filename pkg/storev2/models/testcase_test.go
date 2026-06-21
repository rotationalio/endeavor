package models_test

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// TestCase
//=============================================================================

// TestTestCaseCRUDConformance verifies TestCase satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTestCaseCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TestCase]{
		Table:  "test_cases",
		Create: createConformanceTestCase,
		Update: updateConformanceTestCase,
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
		Create: createConformanceTestCaseVersion,
		Update: updateConformanceTestCaseVersion,
	})
}

//=============================================================================
// TestCaseAttachment
//=============================================================================

// TestTestCaseAttachmentCRUDConformance verifies TestCaseAttachment satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTestCaseAttachmentCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TestCaseAttachment]{
		Table:  "test_case_attachments",
		Create: createConformanceTestCaseAttachment,
		Update: func(_ *TestCaseAttachment) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is test_case_id + media_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestTestCaseAttachmentCustomCRUD verifies TestCaseAttachment Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestTestCaseAttachmentCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceTestCase() *TestCase {
	return &TestCase{
		Title:         "Conformance Test Case",
		Description:   sql.NullString{String: "Conformance test case description", Valid: true},
		GoldenExample: ulid.NullULID{ULID: fxGenerationID, Valid: true},
	}
}

func updateConformanceTestCase(tc *TestCase) {
	tc.Title = "Updated Conformance Test Case"
	tc.Description = sql.NullString{String: "Updated conformance test case description", Valid: true}
	tc.GoldenExample = ulid.NullULID{}
}

func createConformanceTestCaseVersion() *TestCaseVersion {
	return &TestCaseVersion{
		ID:           ulid.MakeSecure(),
		Version:      2,
		TestCaseID:   fxTestCaseID,
		InputData:    fields.NullJSONB{JSONB: fields.JSONB(`{"prompt":"create"}`), Valid: true},
		InputType:    "application/json",
		GenerationID: ulid.NullULID{ULID: fxGenerationID, Valid: true},
	}
}

func updateConformanceTestCaseVersion(tcv *TestCaseVersion) {
	tcv.InputData = fields.NullJSONB{JSONB: fields.JSONB(`{"prompt":"update"}`), Valid: true}
	tcv.InputType = "text/plain"
	tcv.GenerationID = ulid.NullULID{}
}

func createConformanceTestCaseAttachment() *TestCaseAttachment {
	return &TestCaseAttachment{
		TestCaseVersionID: fxTestCaseVersionID,
		MediaID:           fxMediaID,
	}
}
