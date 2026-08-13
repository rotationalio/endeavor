package requisition_test

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/requisition"
	rsuite "go.rtnl.ai/endeavor/pkg/requisition/suite"
)

//go:embed testdata/requisition_testcases.zip
var requisitionTestcasesZIP []byte

//=============================================================================
// Serialization
//=============================================================================

// TestCrateToZIPRoundTrip verifies crate ZIP serialization for flat and multi-case layouts.
func TestCrateToZIPRoundTrip(t *testing.T) {
	tests := []struct {
		name    string
		fixture func() *requisition.TestCaseCrate
	}{
		{
			name:    "single flat case",
			fixture: rsuite.SampleTestCaseCrate,
		},
		{
			name:    "multi case with naming edge cases",
			fixture: rsuite.MultiTestCaseCrate,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			roundTripCrate(t, tc.fixture())
		})
	}
}

// TestMarshalCrateSingleCaseUsesFlatLayout verifies one test case is written at the zip root.
func TestMarshalCrateSingleCaseUsesFlatLayout(t *testing.T) {
	fixture := rsuite.SampleTestCaseCrate()

	var buf bytes.Buffer
	require.NoError(t, fixture.MarshalCrate(&buf))

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)

	var names []string
	for _, file := range zr.File {
		if !file.FileInfo().IsDir() {
			names = append(names, file.Name)
		}
	}
	require.Contains(t, names, "testcase.yaml")
	require.Contains(t, names, "sample-a.txt")
	for _, name := range names {
		require.NotContains(t, name, "/")
	}

	got, err := requisition.UnmarshalCrate(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)
	require.Len(t, got.Cases, 1)
	require.Equal(t, "sample-a", got.Cases[0].Slug)
	require.Contains(t, got.Cases[0].Files, "sample-a.txt")
}

// TestMarshalCrateMultiCaseUsesFolderLayout verifies each multi-case entry is written under its slug.
func TestMarshalCrateMultiCaseUsesFolderLayout(t *testing.T) {
	fixture := rsuite.MultiTestCaseCrate()

	var buf bytes.Buffer
	require.NoError(t, fixture.MarshalCrate(&buf))

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)

	var names []string
	for _, file := range zr.File {
		if !file.FileInfo().IsDir() {
			names = append(names, file.Name)
		}
	}
	require.Contains(t, names, "alpha-case/testcase.yaml")
	require.Contains(t, names, "testcase-fallback/testcase.yaml")
	require.Contains(t, names, "duplicate-files/clip.mp4")
	require.Contains(t, names, "duplicate-files/clip-1.mp4")

	got := roundTripCrate(t, fixture)
	require.Len(t, got.Cases, len(fixture.Cases))
}

// TestUnmarshalCrateFlatUnslugifyableTitleFallback assigns a generated slug when the title cannot be slugified.
func TestUnmarshalCrateFlatUnslugifyableTitleFallback(t *testing.T) {
	crate := &requisition.TestCaseCrate{
		Cases: []requisition.CrateTestCase{
			{
				Case: requisition.TestCaseComplete{
					Title:       "!!!",
					Version:     1,
					Context:     map[string]any{"prompt": "symbols"},
					ContextType: "application/json",
				},
				Files: map[string][]byte{},
			},
		},
	}

	var buf bytes.Buffer
	require.NoError(t, crate.MarshalCrate(&buf))

	got, err := requisition.UnmarshalCrate(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)
	require.Len(t, got.Cases, 1)
	require.True(t, strings.HasPrefix(got.Cases[0].Slug, "testcase-"),
		"expected generated slug fallback, got %q", got.Cases[0].Slug)
	require.Equal(t, crate.Cases[0].Case.Title, got.Cases[0].Case.Title)
	require.Equal(t, crate.Cases[0].Case.Context, got.Cases[0].Case.Context)
}

// TestRequisitionZipToCrateRoundTrip verifies the committed testdata zip round-trips
// through unmarshal and marshal without losing testcase metadata or attachment bytes.
func TestRequisitionZipToCrateRoundTrip(t *testing.T) {
	crateA, err := requisition.UnmarshalCrate(bytes.NewReader(requisitionTestcasesZIP), int64(len(requisitionTestcasesZIP)))
	require.NoError(t, err)
	require.True(t, rsuite.SampleTestCaseCrate().Equal(crateA))

	var buf bytes.Buffer
	require.NoError(t, crateA.MarshalCrate(&buf))

	crateB, err := requisition.UnmarshalCrate(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)
	require.True(t, crateA.Equal(crateB))
}

// TestUnmarshalCrateSkipsOSMetadata verifies Finder-style ZIP metadata does not break import.
func TestUnmarshalCrateSkipsOSMetadata(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name string, data []byte) {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, err = w.Write(data)
		require.NoError(t, err)
	}

	write("billing-text/testcase.yaml", []byte("title: Billing Text\ncontext: hello\ncontext_type: text/plain\n"))
	write("bug-report-json/testcase.yaml", []byte("title: Bug Report\ncontext: {}\ncontext_type: application/json\n"))
	write("__MACOSX/._billing-text", []byte("junk"))
	write("__MACOSX/billing-text/._testcase.yaml", []byte("junk"))
	write("billing-text/.DS_Store", []byte("junk"))
	write("README.md", []byte("# instructions"))
	require.NoError(t, zw.Close())

	got, err := requisition.UnmarshalCrate(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)
	require.Len(t, got.Cases, 2)
	require.NotContains(t, got.Cases[0].Files, ".DS_Store")
}

//=============================================================================
// Helpers
//=============================================================================

// roundTripCrate marshals and unmarshals a crate to verify it round-trips to a
// zip file and back.
func roundTripCrate(t *testing.T, fixture *requisition.TestCaseCrate) *requisition.TestCaseCrate {
	t.Helper()

	expected := fixture.Clone()

	var buf bytes.Buffer
	require.NoError(t, fixture.MarshalCrate(&buf))

	got, err := requisition.UnmarshalCrate(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)
	require.True(t, expected.Equal(got), "crate metadata and attachment bytes should round-trip")
	return got
}
