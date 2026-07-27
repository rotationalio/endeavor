package requisition_test

import (
	"bytes"
	"encoding/hex"
	"io"
	"sort"
	"strings"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/requisition"
	rsuite "go.rtnl.ai/endeavor/pkg/requisition/suite"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Collect
//=============================================================================

// TestRequisitionByTaskLatestVersions verifies task filter returns latest versions
// with attachment metadata and file payloads for each referenced blob.
func (s *requisitionSuite) TestRequisitionByTaskLatestVersions() {
	ctx := s.Context()
	crate, err := s.Service().RequisitionTestCases(ctx, requisition.TestCaseRequisition{
		Task: "fixture-task",
	})
	require.NoError(s.T(), err)
	require.Len(s.T(), crate.Cases, 3)

	byTitle := indexCrateCasesByTitle(crate)
	caseA := byTitle["Requisition Task Test Case A"]
	caseB := byTitle["Requisition Task Test Case B"]
	caseC := byTitle["!!!"]

	require.Equal(s.T(), "requisition-task-test-case-a", caseA.Slug)
	require.Equal(s.T(), "requisition-task-test-case-b", caseB.Slug)
	require.True(s.T(), strings.HasPrefix(caseC.Slug, "testcase-"))
	require.Equal(s.T(), 2, caseB.Case.Version)
	require.Len(s.T(), caseA.Case.Attachments, 2)
	require.Contains(s.T(), caseA.Files, "requisition-a.txt")
	require.Contains(s.T(), caseA.Files, "requisition-a-1.txt")
	require.Equal(s.T(), []byte(rsuite.AttachmentBlobA), caseA.Files["requisition-a.txt"])
	require.Equal(s.T(), []byte(rsuite.AttachmentBlobC), caseA.Files["requisition-a-1.txt"])
	require.ElementsMatch(s.T(), []string{rsuite.AttachmentHashA, rsuite.AttachmentHashC}, attachmentChecksums(caseA.Case.Attachments))
}

// TestRequisitionByAgent verifies agent filter returns latest versions for each test case.
func (s *requisitionSuite) TestRequisitionByAgent() {
	ctx := s.Context()
	crate, err := s.Service().RequisitionTestCases(ctx, requisition.TestCaseRequisition{
		Agent: storesuite.AgentID.String(),
	})
	require.NoError(s.T(), err)

	require.Len(s.T(), crate.Cases, 3)

	byTitle := indexCrateCasesByTitle(crate)
	caseA := byTitle["Requisition Task Test Case A"]
	caseB := byTitle["Requisition Task Test Case B"]

	require.Len(s.T(), caseA.Case.Attachments, 2)
	require.Empty(s.T(), caseB.Case.Attachments)
}

// TestRequisitionByExperiment verifies experiment filter returns only test cases
// linked to that experiment and omits unrelated attachments.
func (s *requisitionSuite) TestRequisitionByExperiment() {
	ctx := s.Context()
	crate, err := s.Service().RequisitionTestCases(ctx, requisition.TestCaseRequisition{
		Experiment: "fixture-experiment",
	})
	require.NoError(s.T(), err)

	require.Len(s.T(), crate.Cases, 1)
	require.Equal(s.T(), "Requisition Experiment Test Case", crate.Cases[0].Case.Title)
	require.Empty(s.T(), crate.Cases[0].Case.Attachments)
}

// TestCollectCrateZIPRoundTrip verifies collect → marshal → unmarshal preserves crate content.
func (s *requisitionSuite) TestCollectCrateZIPRoundTrip() {
	ctx := s.Context()
	crate, err := s.Service().RequisitionTestCases(ctx, requisition.TestCaseRequisition{
		Task: "fixture-task",
	})
	require.NoError(s.T(), err)

	expected := crate.Clone()
	var buf bytes.Buffer
	require.NoError(s.T(), crate.MarshalCrate(&buf))

	got, err := requisition.UnmarshalCrate(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(s.T(), err)
	require.True(s.T(), expected.Equal(got))
}

//=============================================================================
// Import
//=============================================================================

// TestImportCreatesFullTestCase verifies import from a complete crate creates a new
// test case, version, attachment, media row, and readable blob-store payload.
func (s *requisitionSuite) TestImportCreatesFullTestCase() {
	ctx := s.Context()
	crate, err := s.Service().RequisitionTestCases(ctx, requisition.TestCaseRequisition{
		TestCases: []ulid.ULID{rsuite.RequisitionTestCaseAID},
	})
	require.NoError(s.T(), err)
	require.Len(s.T(), crate.Cases, 1)

	importedTitle := "Imported Requisition Task Test Case A"
	crate.Cases[0].Case.Title = importedTitle
	require.NoError(s.T(), s.Service().ImportTestCases(ctx, crate))

	testCases, err := s.Store.ListTestCases(ctx, filter.Where("title", filter.Eq, importedTitle))
	require.NoError(s.T(), err)
	require.Len(s.T(), testCases, 1)

	imported := testCases[0]
	require.NotEqual(s.T(), rsuite.RequisitionTestCaseAID, imported.ID)

	versions, err := s.Store.ListTestCaseVersions(ctx, filter.Where("test_case_id", filter.Eq, imported.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), versions, 1)
	require.Equal(s.T(), crate.Cases[0].Case.Version, versions[0].Version)
	require.Equal(s.T(), imported.ID, versions[0].TestCaseID)

	attachments, err := s.Store.ListTestCaseAttachments(ctx, filter.Where("test_case_version_id", filter.Eq, versions[0].ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), attachments, 2)

	media, err := s.Store.RetrieveMedia(ctx, attachments[0].MediaID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), "requisition-a.txt", media.Name)
	require.Equal(s.T(), "text/plain", media.ContentType.String())
	require.Equal(s.T(), rsuite.AttachmentHashA, hex.EncodeToString(media.Checksum))

	rc, err := s.Blobs.GetByHash(ctx, rsuite.AttachmentHashA)
	require.NoError(s.T(), err)
	defer rc.Close()
	blob, err := io.ReadAll(rc)
	require.NoError(s.T(), err)
	require.Equal(s.T(), []byte(rsuite.AttachmentBlobA), blob)
}

// TestExportImportRoundTrip verifies export → import → re-export preserves testcase content.
func (s *requisitionSuite) TestExportImportRoundTrip() {
	ctx := s.Context()
	exported, err := s.Service().RequisitionTestCases(ctx, requisition.TestCaseRequisition{
		TestCases: []ulid.ULID{
			rsuite.RequisitionTestCaseAID,
			rsuite.RequisitionTestCaseCID,
		},
	})
	require.NoError(s.T(), err)
	require.Len(s.T(), exported.Cases, 2)

	expected := exported.Clone()
	importedIDs := make([]ulid.ULID, len(exported.Cases))
	for i := range exported.Cases {
		importedTitle := "Round Trip " + exported.Cases[i].Case.Title
		exported.Cases[i].Case.Title = importedTitle
		expected.Cases[i].Case.Title = importedTitle
	}

	require.NoError(s.T(), s.Service().ImportTestCases(ctx, exported))

	for i, want := range expected.Cases {
		testCases, err := s.Store.ListTestCases(ctx, filter.Where("title", filter.Eq, want.Case.Title))
		require.NoError(s.T(), err)
		require.Len(s.T(), testCases, 1)
		importedIDs[i] = testCases[0].ID
	}

	sort.Slice(importedIDs, func(i, j int) bool { return importedIDs[i].Compare(importedIDs[j]) < 0 })

	reExported, err := s.Service().RequisitionTestCases(ctx, requisition.TestCaseRequisition{
		TestCases: importedIDs,
	})
	require.NoError(s.T(), err)
	requireCrateCasesMatch(s.T(), expected, reExported)
}

//=============================================================================
// Helpers
//=============================================================================

func indexCrateCasesByTitle(crate *requisition.TestCaseCrate) map[string]requisition.CrateTestCase {
	out := make(map[string]requisition.CrateTestCase, len(crate.Cases))
	for _, tc := range crate.Cases {
		out[tc.Case.Title] = tc
	}
	return out
}

func attachmentChecksums(attachments []requisition.Attachment) []string {
	out := make([]string, len(attachments))
	for i, att := range attachments {
		out[i] = att.Checksum
	}
	return out
}

func requireCrateCasesMatch(t require.TestingT, want, got *requisition.TestCaseCrate) {
	wantByTitle := indexCrateCasesByTitle(want)
	gotByTitle := indexCrateCasesByTitle(got)
	require.Len(t, wantByTitle, len(gotByTitle))

	for title, wantCase := range wantByTitle {
		gotCase, ok := gotByTitle[title]
		require.True(t, ok, "missing re-exported case %q", title)

		require.Equal(t, wantCase.Case.Title, gotCase.Case.Title)
		require.Equal(t, wantCase.Case.Description, gotCase.Case.Description)
		require.Equal(t, wantCase.Case.Version, gotCase.Case.Version)
		require.Equal(t, wantCase.Case.ContextType, gotCase.Case.ContextType)
		require.Equal(t, wantCase.Case.Context, gotCase.Case.Context)
		require.Equal(t, wantCase.Case.Attachments, gotCase.Case.Attachments)
		require.Equal(t, wantCase.Files, gotCase.Files)
	}
}
