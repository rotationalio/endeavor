package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// NewTestCase returns a test case row for conformance tests.
func NewTestCase() *models.TestCase {
	return &models.TestCase{
		Title:         "Conformance Test Case",
		Description:   sql.NullString{String: "Conformance test case description", Valid: true},
		GoldenExample: ulid.NullULID{ULID: GenerationID, Valid: true},
	}
}

// UpdateTestCase mutates a test case row for update roundtrip tests.
func UpdateTestCase(tc *models.TestCase) {
	tc.Title = "Updated Conformance Test Case"
	tc.Description = sql.NullString{String: "Updated conformance test case description", Valid: true}
	tc.GoldenExample = ulid.NullULID{}
}

// NewTestCaseVersion returns a test case version row for conformance tests.
func NewTestCaseVersion() *models.TestCaseVersion {
	return &models.TestCaseVersion{
		ID:           ulid.MakeSecure(),
		Version:      2,
		TestCaseID:   TestCaseID,
		InputData:    fields.NullJSONB{JSONB: fields.JSONB(`{"prompt":"create"}`), Valid: true},
		InputType:    "application/json",
		GenerationID: ulid.NullULID{ULID: GenerationID, Valid: true},
		Created:      fields.Time(MockCreated),
	}
}

// UpdateTestCaseVersion mutates a test case version row for update roundtrip tests.
func UpdateTestCaseVersion(tcv *models.TestCaseVersion) {
	tcv.InputData = fields.NullJSONB{JSONB: fields.JSONB(`{"prompt":"update"}`), Valid: true}
	tcv.InputType = "text/plain"
	tcv.GenerationID = ulid.NullULID{}
}

// NewTestCaseAttachment returns a test case attachment association for conformance tests.
func NewTestCaseAttachment() *models.TestCaseAttachment {
	return &models.TestCaseAttachment{
		TestCaseVersionID: TestCaseVersionID,
		MediaID:           MediaID,
	}
}
