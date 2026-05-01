package api_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/ulid"
)

// TestMedia_NormalizeFilename tests the NormalizeFilename method.
func TestMedia_NormalizeFilename(t *testing.T) {
	testcases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Empty name",
			input:    "",
			expected: "",
		},
		{
			name:     "Unix path",
			input:    "x/y/z.pdf",
			expected: "z.pdf",
		},
		{
			name:     "Unix relative path",
			input:    "./x/y/../abc.bin",
			expected: "abc.bin",
		},
		{
			name:     "Windows path",
			input:    `C:\Users\x\pic.PNG`,
			expected: "pic.PNG",
		},
		{
			name:     "Double dot",
			input:    "..",
			expected: "",
		},
		{
			name:     "Single dot",
			input:    ".",
			expected: "",
		},
		{
			name:     "Trailing slash",
			input:    "folder/subfolder/",
			expected: "",
		},
		{
			name:     "Only slashes",
			input:    "////",
			expected: "",
		},
		{
			name:     "Name with leading and trailing spaces",
			input:    "   weird file.txt   ",
			expected: "weird file.txt",
		},
		{
			name:     "Mixed slashes",
			input:    `folder\sub/strange\thing.doc`,
			expected: "thing.doc",
		},
		{
			name:     "Dotfile",
			input:    ".env",
			expected: ".env",
		},
		{
			name:     "Hidden Unix file in path",
			input:    "/.hidden/file.txt",
			expected: "file.txt",
		},
		{
			name:     "Name with multiple dots",
			input:    "foo.bar.baz.txt",
			expected: "foo.bar.baz.txt",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			m := &api.Media{Name: tc.input}
			name := m.NormalizeFilename()
			require.Equal(t, name, m.Name, "must set the normalized name on the model")
			require.Equal(t, tc.expected, name, "value must match expected")
		})
	}
}

// TestMedia_NormalizeFilename_fallback tests the NormalizeFilename method with a fallback.
func TestMedia_NormalizeFilename_fallback(t *testing.T) {
	id := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	m := &api.Media{ID: id}
	name := m.NormalizeFilename()
	require.Equal(t, name, m.Name, "must set the normalized name on the model")
	require.Equal(t, "01arz3ndektsv4rrffq69g5fav.bin", name, "fallback filename should be the ULID with .bin extension")
}

// TestMedia_NormalizeFilename_fallbackDegeneratePathWithID tests the
// NormalizeFilename method with a fallback when the path is degenerate.
func TestMedia_NormalizeFilename_fallbackDegeneratePathWithID(t *testing.T) {
	id := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	m := &api.Media{ID: id, Name: ".."}
	name := m.NormalizeFilename()
	require.Equal(t, "01arz3ndektsv4rrffq69g5fav.bin", name, "degenerate path with known ID uses ID-based fallback")
	require.Equal(t, name, m.Name)
}
