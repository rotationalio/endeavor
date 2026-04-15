package enum

// MimeType tests in this file replace enumify-generated mime_gen_test.go. Codegen uses -no-tests
// because several MIME type literals returned by [MimeType.String] are longer than
// [enumify.DBCharLimit], so the generated TestDatabase path would fail. We still run the parts of
// [enumify.TestSuite] that do not assume a short VARCHAR-style column (Interface, Stringer,
// StringBounds, Parse). Other tests here cover helpers and JSON that generated tests would not
// include anyway.

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/enumify"
)

// TestMimeType_enumifyHarness reuses enumify's suite for parse/string behavior without
// TestDatabase or suite.Run, which encode the DBCharLimit assumption described in the file comment.
func TestMimeType_enumifyHarness(t *testing.T) {
	suite := enumify.TestSuite[MimeType, []string]{
		Values: []MimeType{
			MimeTypeUnknown,
			MimeTypeTextPlain,
			MimeTypeTextMarkdown,
			MimeTypeTextHTML,
			MimeTypeTextCSV,
			MimeTypeTextYAML,
			MimeTypeApplicationJSON,
			MimeTypeApplicationXML,
			MimeTypeApplicationPDF,
			MimeTypeApplicationMSWord,
			MimeTypeApplicationMSExcel,
			MimeTypeAudioMP4,
		},
		Names:  mimeTypeNames,
		ICase:  true,
		ISpace: true,
	}

	t.Run("Interface", suite.TestInterface)
	t.Run("Stringer", suite.TestStringer)
	t.Run("StringBounds", suite.TestStringBounds)
	t.Run("Parse", suite.TestParse)
}

// TestMimeType_mimeStringLengthExceedsEnumifyDBCharLimit keeps the -no-tests decision honest:
// if every MIME string were short enough for enumify's generated DB tests, we could drop -no-tests
// and rely on codegen again.
func TestMimeType_mimeStringLengthExceedsEnumifyDBCharLimit(t *testing.T) {
	long := MimeTypeApplicationMSWord
	require.Greater(t, len(long.String()), enumify.DBCharLimit, "sanity: MS Word MIME should exceed DBCharLimit so -no-tests stays justified")
}

// TestParseFileExt covers [ParseFileExt], which maps file paths to MIME by extension; enumify does
// not generate tests for that helper.
func TestParseFileExt(t *testing.T) {
	tests := []struct {
		path string
		want MimeType
	}{
		{"readme.txt", MimeTypeTextPlain},
		{"doc.md", MimeTypeTextMarkdown},
		{"x.html", MimeTypeTextHTML},
		{"x.htm", MimeTypeTextHTML},
		{"data.csv", MimeTypeTextCSV},
		{"cfg.yaml", MimeTypeTextYAML},
		{"cfg.yml", MimeTypeTextYAML},
		{"api.json", MimeTypeApplicationJSON},
		{"data.xml", MimeTypeApplicationXML},
		{"paper.pdf", MimeTypeApplicationPDF},
		{"a.doc", MimeTypeApplicationMSWord},
		{"a.docx", MimeTypeApplicationMSWord},
		{"b.xls", MimeTypeApplicationMSExcel},
		{"b.xlsx", MimeTypeApplicationMSExcel},
		{"clip.mp4", MimeTypeAudioMP4},
		{"noext", MimeTypeUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			require.Equal(t, tt.want, ParseFileExt(tt.path))
		})
	}
}

// TestMimeType_JSONRoundTrip checks MarshalJSON/UnmarshalJSON for one representative value.
// UnmarshalJSON is generated with a pointer receiver, so the test uses (&back).UnmarshalJSON.
func TestMimeType_JSONRoundTrip(t *testing.T) {
	orig := MimeTypeApplicationJSON
	data, err := orig.MarshalJSON()
	require.NoError(t, err)

	var back MimeType
	require.NoError(t, (&back).UnmarshalJSON(data))
	require.Equal(t, orig, back)
}
