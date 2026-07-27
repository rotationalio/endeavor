package suite

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"

	"go.rtnl.ai/endeavor/pkg/requisition"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/suite/fixtures"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Application Helpers
//=============================================================================

// ApplyRequisitionFixture loads requisition-specific testcase rows.
func ApplyRequisitionFixture(ctx context.Context, db conn.Beginner, provider string) error {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return fmt.Errorf("requisition/suite: could not resolve testdata directory")
	}

	path := filepath.Join(filepath.Dir(file), "testdata", provider, "requisition_testcases.sql")
	return fixtures.Fixture(path).Apply(ctx, db, "test")

}

//=============================================================================
// Row IDs
//=============================================================================

// Row IDs from requisition/suite/testdata/*/requisition_testcases.sql.
var (
	RequisitionTestCaseAID          ulid.ULID
	RequisitionTestCaseBID          ulid.ULID
	RequisitionExperimentTestCaseID ulid.ULID
	RequisitionTestCaseVersionAID   ulid.ULID
	RequisitionTestCaseVersionB1ID  ulid.ULID
	RequisitionTestCaseVersionB2ID  ulid.ULID
	RequisitionExperimentVersionID  ulid.ULID
	RequisitionTestCaseCID          ulid.ULID
	RequisitionMediaAID             ulid.ULID
	RequisitionMediaBID             ulid.ULID
	RequisitionMediaCID             ulid.ULID
)

func init() {
	RequisitionTestCaseAID, _ = ulid.UUID("00000000-0000-4000-8000-000000000060")
	RequisitionTestCaseBID, _ = ulid.UUID("00000000-0000-4000-8000-000000000061")
	RequisitionExperimentTestCaseID, _ = ulid.UUID("00000000-0000-4000-8000-000000000062")
	RequisitionTestCaseCID, _ = ulid.UUID("00000000-0000-4000-8000-000000000069")
	RequisitionTestCaseVersionAID, _ = ulid.UUID("00000000-0000-4000-8000-000000000063")
	RequisitionTestCaseVersionB1ID, _ = ulid.UUID("00000000-0000-4000-8000-000000000064")
	RequisitionTestCaseVersionB2ID, _ = ulid.UUID("00000000-0000-4000-8000-000000000065")
	RequisitionExperimentVersionID, _ = ulid.UUID("00000000-0000-4000-8000-000000000066")
	RequisitionMediaAID, _ = ulid.UUID("00000000-0000-4000-8000-000000000067")
	RequisitionMediaBID, _ = ulid.UUID("00000000-0000-4000-8000-000000000068")
	RequisitionMediaCID, _ = ulid.UUID("00000000-0000-4000-8000-00000000006c")
}

// AttachmentBlobA is stored for RequisitionMediaA.
const AttachmentBlobA = "hello-attachment"

// AttachmentBlobB is stored for RequisitionMediaB.
const AttachmentBlobB = "second-file-data"

// AttachmentHashA is the SHA-256 hex digest of AttachmentBlobA.
const AttachmentHashA = "dfd8da63971a54c9bca75d5bb241849e7737b575d247b168d28c47d62697dca4"

// AttachmentHashB is the SHA-256 hex digest of AttachmentBlobB.
const AttachmentHashB = "15de2aca2a3e8eae25cc9656aefad957536ee1d51a0e5122fb597c95d5af64ab"

// AttachmentBlobC is stored for RequisitionMediaC (duplicate filename on case A).
const AttachmentBlobC = "another-a-file!!"

// AttachmentHashC is the SHA-256 hex digest of AttachmentBlobC.
const AttachmentHashC = "06d88c711cd1cc207883b9d506fb8c82a6eae4e3ca99d928d455072bb93f645c"

//=============================================================================
// Crate Fixtures
//=============================================================================

// SampleTestCaseCrate returns a [requisition.TestCaseCrate] for round-trip tests.
func SampleTestCaseCrate() *requisition.TestCaseCrate {
	return &requisition.TestCaseCrate{
		Cases: []requisition.CrateTestCase{
			{
				Slug: "sample-a",
				Case: requisition.TestCaseComplete{
					Title:       "Sample A",
					Version:     1,
					Context:     map[string]any{"prompt": "sample"},
					ContextType: "application/json",
					Attachments: []requisition.Attachment{
						{
							Name:        "sample-a.txt",
							ContentType: "text/plain",
							FileSize:    int64(len(AttachmentBlobA)),
							Checksum:    AttachmentHashA,
						},
					},
				},
				Files: map[string][]byte{
					"sample-a.txt": []byte(AttachmentBlobA),
				},
			},
		},
	}
}

// MultiTestCaseCrate returns a multi-case crate covering slug, attachment naming, and context edge cases.
func MultiTestCaseCrate() *requisition.TestCaseCrate {
	richContext := map[string]any{
		"prompt":  "nested",
		"enabled": true,
		"meta": map[string]any{
			"tags":  []any{"a", "b"},
			"count": float64(3),
		},
	}
	return &requisition.TestCaseCrate{
		Cases: []requisition.CrateTestCase{
			{
				Slug: "alpha-case",
				Case: requisition.TestCaseComplete{
					Title:       "Alpha Case",
					Version:     1,
					Context:     richContext,
					ContextType: "application/json",
					Attachments: []requisition.Attachment{
						{
							Name:        "alpha.txt",
							ContentType: "text/plain",
							FileSize:    10,
							Checksum:    "9f7c1debd8eb3c90746cc106b848758aee5cc743c822332989f73a59240c8c61",
						},
					},
				},
				Files: map[string][]byte{
					"alpha.txt": []byte("alpha-data"),
				},
			},
			{
				Slug: "testcase-fallback",
				Case: requisition.TestCaseComplete{
					Title:       "!!!",
					Version:     1,
					Context:     map[string]any{"prompt": "symbols"},
					ContextType: "application/json",
				},
				Files: map[string][]byte{},
			},
			{
				Slug: "same-title",
				Case: requisition.TestCaseComplete{
					Title:   "Same Title",
					Version: 1,
				},
				Files: map[string][]byte{},
			},
			{
				Slug: "same-title-1",
				Case: requisition.TestCaseComplete{
					Title:   "Same Title",
					Version: 1,
				},
				Files: map[string][]byte{},
			},
			{
				Slug: "duplicate-files",
				Case: requisition.TestCaseComplete{
					Title:   "Duplicate Files",
					Version: 1,
					Attachments: []requisition.Attachment{
						{
							Name:        "clip.mp4",
							ContentType: "video/mp4",
							FileSize:    3,
							Checksum:    "9834876dcfb05cb167a5c24953eba58c4ac89b1adf57f28f2f9d09af107ee8f0",
						},
						{
							Name:        "clip-1.mp4",
							ContentType: "video/mp4",
							FileSize:    3,
							Checksum:    "3e744b9dc39389baf0c5a0660589b8402f3dbb49b89b3e75f2c9355852a3c677",
						},
					},
				},
				Files: map[string][]byte{
					"clip.mp4":   []byte("aaa"),
					"clip-1.mp4": []byte("bbb"),
				},
			},
		},
	}
}
