package requisition

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"

	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/x/randstr"
	"go.yaml.in/yaml/v3"
)

const testcaseYAML = "testcase.yaml"

//=============================================================================
// Crate
//=============================================================================

// TestCaseCrate is a portable set of complete test cases ready for ZIP export.
type TestCaseCrate struct {
	Cases []CrateTestCase
}

// CrateTestCase is one test case with its YAML metadata and attachment bytes.
type CrateTestCase struct {
	Slug  string
	Case  TestCaseComplete
	Files map[string][]byte
}

// Len returns the number of test cases in the crate.
func (c *TestCaseCrate) Len() int {
	if c == nil {
		return 0
	}
	return len(c.Cases)
}

//=============================================================================
// Serialization
//=============================================================================

// MarshalCrate writes the crate to a ZIP archive on w.
func (c *TestCaseCrate) MarshalCrate(w io.Writer) error {
	if c == nil {
		return fmt.Errorf("requisition: nil crate")
	}

	zw := zip.NewWriter(w)
	multi := len(c.Cases) > 1

	for _, tc := range c.Cases {
		prefix := ""
		if multi {
			prefix = tc.Slug + "/"
		}

		yamlBytes, err := yaml.Marshal(tc.Case)
		if err != nil {
			_ = zw.Close()
			return err
		}
		if err := writeZipFile(zw, prefix+testcaseYAML, yamlBytes); err != nil {
			_ = zw.Close()
			return err
		}

		names := sortedKeys(tc.Files)
		for _, name := range names {
			if err := writeZipFile(zw, prefix+name, tc.Files[name]); err != nil {
				_ = zw.Close()
				return err
			}
		}
	}

	return zw.Close()
}

// UnmarshalCrate reads a crate from a ZIP archive.
func UnmarshalCrate(r io.ReaderAt, size int64) (*TestCaseCrate, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, err
	}

	type caseDraft struct {
		slug  string
		case_ *TestCaseComplete
		files map[string][]byte
	}

	byDir := make(map[string]*caseDraft)

	for _, file := range zr.File {
		if file.FileInfo().IsDir() {
			continue
		}

		if skipCrateZipEntry(file.Name) {
			continue
		}

		dir, name := path.Split(file.Name)
		dir = strings.Trim(dir, "/")
		name = path.Base(name)
		if name == "" {
			continue
		}

		draft := byDir[dir]
		if draft == nil {
			draft = &caseDraft{slug: dir, files: make(map[string][]byte)}
			byDir[dir] = draft
		}

		data, err := readZipFile(file)
		if err != nil {
			return nil, err
		}

		switch name {
		case testcaseYAML:
			var complete TestCaseComplete
			if err := yaml.Unmarshal(data, &complete); err != nil {
				return nil, err
			}
			draft.case_ = &complete
		default:
			draft.files[name] = data
		}
	}

	if len(byDir) == 0 {
		return nil, fmt.Errorf("requisition: zip contains no test cases")
	}

	out := &TestCaseCrate{Cases: make([]CrateTestCase, 0, len(byDir))}
	dirs := sortedKeys(byDir)
	for _, dir := range dirs {
		draft := byDir[dir]
		if draft.case_ == nil {
			return nil, fmt.Errorf("requisition: missing %s in %q", testcaseYAML, dir)
		}
		slug := draft.slug
		if slug == "" {
			slug = slugifyTitle(draft.case_.Title)
		}
		out.Cases = append(out.Cases, CrateTestCase{
			Slug:  slug,
			Case:  *draft.case_,
			Files: draft.files,
		})
	}

	sort.Slice(out.Cases, func(i, j int) bool { return out.Cases[i].Slug < out.Cases[j].Slug })
	return out, nil
}

//=============================================================================
// Comparison and Copy
//=============================================================================

// Equal reports whether two crates carry the same metadata and attachment bytes.
func (c *TestCaseCrate) Equal(other *TestCaseCrate) bool {
	if c == nil || other == nil {
		return c == other
	}
	if len(c.Cases) != len(other.Cases) {
		return false
	}

	left := append([]CrateTestCase(nil), c.Cases...)
	right := append([]CrateTestCase(nil), other.Cases...)
	sort.Slice(left, func(i, j int) bool { return left[i].Slug < left[j].Slug })
	sort.Slice(right, func(i, j int) bool { return right[i].Slug < right[j].Slug })

	for i := range left {
		if left[i].Slug != right[i].Slug {
			return false
		}
		if !left[i].Case.equal(right[i].Case) {
			return false
		}
		if !equalFileMaps(left[i].Files, right[i].Files) {
			return false
		}
	}
	return true
}

// Clone returns a deep copy of the crate.
func (c *TestCaseCrate) Clone() *TestCaseCrate {
	if c == nil {
		return nil
	}
	out := &TestCaseCrate{Cases: make([]CrateTestCase, len(c.Cases))}
	for i, tc := range c.Cases {
		files := make(map[string][]byte, len(tc.Files))
		for name, data := range tc.Files {
			files[name] = bytes.Clone(data)
		}
		out.Cases[i] = CrateTestCase{
			Slug:  tc.Slug,
			Case:  tc.Case,
			Files: files,
		}
	}
	return out
}

func (c TestCaseComplete) equal(other TestCaseComplete) bool {
	left, err := yaml.Marshal(c)
	if err != nil {
		return false
	}
	right, err := yaml.Marshal(other)
	if err != nil {
		return false
	}
	return bytes.Equal(left, right)
}

//=============================================================================
// Naming Helpers
//=============================================================================

func uniqueNames(names []string) []string {
	counts := make(map[string]int, len(names))
	out := make([]string, len(names))
	for i, name := range names {
		counts[name]++
		if counts[name] == 1 {
			out[i] = name
			continue
		}
		base, ext := splitNameExt(name)
		out[i] = fmt.Sprintf("%s-%d%s", base, counts[name]-1, ext)
	}
	return out
}

func uniqueSlugs(titles []string) []string {
	counts := make(map[string]int, len(titles))
	out := make([]string, len(titles))
	for i, title := range titles {
		base := slugifyTitle(title)
		counts[base]++
		if counts[base] == 1 {
			out[i] = base
			continue
		}
		out[i] = fmt.Sprintf("%s-%d", base, counts[base]-1)
	}
	return out
}

func splitNameExt(name string) (base, ext string) {
	i := strings.LastIndex(name, ".")
	if i <= 0 {
		return name, ""
	}
	return name[:i], name[i:]
}

func equalFileMaps(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for name, left := range a {
		right, ok := b[name]
		if !ok {
			return false
		}
		if !bytes.Equal(left, right) {
			return false
		}
	}
	return true
}

func slugifyTitle(title string) string {
	slug := slugify.Slugify(title)
	if slug == "" {
		return slugify.Slugify("testcase " + randstr.Alpha(4))
	}
	return slug
}

func sortedKeys[K ~string, V any](m map[K]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, string(k))
	}
	sort.Strings(keys)
	return keys
}

//=============================================================================
// Archive I/O
//=============================================================================

func writeZipFile(zw *zip.Writer, name string, data []byte) error {
	fw, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = fw.Write(data)
	return err
}

func readZipFile(file *zip.File) ([]byte, error) {
	rc, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// skipCrateZipEntry reports whether a ZIP member should be ignored during import.
// OS tools and archive utilities often add metadata files that are not part of the
// test case crate layout.
func skipCrateZipEntry(name string) bool {
	dir, base := path.Split(name)
	dir = strings.Trim(dir, "/")
	base = path.Base(base)
	if base == "" {
		return true
	}
	if dir == "__MACOSX" || strings.HasPrefix(dir, "__MACOSX/") {
		return true
	}

	switch base {
	case ".DS_Store", "Thumbs.db", "desktop.ini", "README.md":
		return true
	}
	return strings.HasPrefix(base, "._")
}
