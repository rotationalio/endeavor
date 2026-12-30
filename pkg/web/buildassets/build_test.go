package buildassets

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestFindModuleRoot checks that FindModuleRoot returns an error when no go.mod exists
// above the given directory, and resolves to the repository root when run from this package.
func TestFindModuleRoot(t *testing.T) {
	t.Parallel()

	// Isolated temp dir must not contain go.mod in any parent used by the test.
	root, err := FindModuleRoot(t.TempDir())
	require.Error(t, err)
	require.Empty(t, root)

	// Test that FindModuleRoot returns the repository root when run from this package.
	here, err := os.Getwd()
	require.NoError(t, err)
	root, err = FindModuleRoot(here)
	require.NoError(t, err)
	require.FileExists(t, filepath.Join(root, "go.mod"))
	require.True(t, fileContainsString(filepath.Join(root, "go.mod"), "module go.rtnl.ai/endeavor"))
}

// TestBuildProducesManifestForEntries runs the full Build against the real static tree and
// asserts every EntrySourcePaths key appears in asset-manifest.json with a leading-slash value,
// and that a representative allowlisted file (scalar) exists on disk under dist/.
func TestBuildProducesManifestForEntries(t *testing.T) {
	root, err := FindModuleRoot(".")
	require.NoError(t, err)
	staticDir := filepath.Join(root, "pkg", "web", "static")
	if _, err := os.Stat(staticDir); err != nil {
		t.Skip("no static tree:", err)
	}

	require.NoError(t, Build(root))

	manifestPath := filepath.Join(root, "pkg", "web", "dist", AssetManifestFilename)
	b, err := os.ReadFile(manifestPath)
	require.NoError(t, err)
	m := make(map[string]string)
	require.NoError(t, json.Unmarshal(b, &m))
	require.NotEmpty(t, m)

	for _, rel := range EntrySourcePaths {
		key := "/" + filepath.ToSlash(rel)
		require.Contains(t, m, key, "manifest should map each bundled entry", key)
		require.True(t, strings.HasPrefix(m[key], "/"), "manifest values should be absolute-ish paths", m[key])
	}

	// scalar stays copy-only (not a bundled entry) but must appear in dist after copy.
	require.FileExists(t, filepath.Join(root, "pkg", "web", "dist", "js", "scalar", "standalone.js"))
}

// TestPathAllowlisted asserts the allowlist includes vendor/img/templates paths, excludes
// bundled entry sources, and excludes first-party JS that is only pulled into bundles (js/events/).
func TestPathAllowlisted(t *testing.T) {
	t.Parallel()
	skip := entrySkipSet()
	require.True(t, pathAllowlisted("img/foo.png", skip))
	require.True(t, pathAllowlisted("css/vendor/glightbox.min.css", skip), "vendor stylesheets should be copied to dist")
	require.True(t, pathAllowlisted("templates/test_case_csv_template.csv", skip))
	require.True(t, pathAllowlisted("js/htmx/form-json.js", skip))
	require.True(t, pathAllowlisted("js/appstack/app.js", skip))
	require.False(t, pathAllowlisted("js/main.js", skip))
	require.False(t, pathAllowlisted("js/events/agents.js", skip))
	require.False(t, pathAllowlisted("css/style.css", skip))
}

// TestTemplateStaticPathsAppearInDistOrManifest collects every {{ static "…" }} path from
// HTML templates, runs BuildInto into a temp dir, and requires each path to resolve either
// via the manifest (bundled) or as a file under dist (allowlisted copy). It also asserts the
// /js/main.js bundle on disk is non-empty. This guards against missing allowlist or
// EntrySourcePaths updates when templates gain new asset references, and broken esbuild output.
func TestTemplateStaticPathsAppearInDistOrManifest(t *testing.T) {
	// Find the module root directory
	root, err := FindModuleRoot(".")
	require.NoError(t, err)

	// Define paths for the static assets and templates directories
	staticDir := filepath.Join(root, "pkg", "web", "static")
	templatesDir := filepath.Join(root, "pkg", "web", "templates")

	// Skip test if the static assets directory does not exist
	if _, err := os.Stat(staticDir); err != nil {
		t.Skip("no static tree:", err)
	}

	// Collect all referenced static asset paths (e.g. {{ static "..." }}) from HTML templates
	paths, err := collectStaticRefsFromTemplates(t, templatesDir)
	require.NoError(t, err)
	require.NotEmpty(t, paths, "expected {{ static }} references under templates")

	// Create a temporary directory for distributing the built files
	distDir := t.TempDir()

	// Run the asset build process with the static and dist directories
	require.NoError(t, BuildInto(staticDir, distDir))

	// Read and parse the generated asset manifest from the dist directory
	manifestPath := filepath.Join(distDir, AssetManifestFilename)
	b, err := os.ReadFile(manifestPath)
	require.NoError(t, err)

	m := make(map[string]string)
	require.NoError(t, json.Unmarshal(b, &m))

	// For each static asset reference found in the templates,
	// confirm it resolves either via the manifest or exists on disk under dist
	for _, p := range paths {
		require.True(
			t,
			staticPathResolvable(t, distDir, m, p),
			"template references %q but after BuildInto it is missing from dist and asset-manifest.json",
			p,
		)
	}

	// Primary app bundle must be non-empty (Stat alone does not catch a zero-byte output).
	mainOut := strings.TrimPrefix(strings.TrimSpace(m["/js/main.js"]), "/")
	require.NotEmpty(t, mainOut, "manifest should map /js/main.js")
	fi, err := os.Stat(filepath.Join(distDir, filepath.FromSlash(mainOut)))
	require.NoError(t, err)
	require.Greater(t, fi.Size(), int64(0), "bundled /js/main.js output should not be empty")
}

//=============================================================================
// Helper functions
//=============================================================================

// staticRefRE matches {{ static "/path" }} or {{ static '/path' }} in HTML templates.
var staticRefRE = regexp.MustCompile(`\{\{\s*static\s+["']([^"']+)["']\s*\}\}`)

// collectStaticRefsFromTemplates walks templatesDir for *.html files and returns sorted,
// deduplicated logical URL paths (each begins with '/').
func collectStaticRefsFromTemplates(t *testing.T, templatesDir string) (out []string, err error) {
	t.Helper()

	seen := make(map[string]struct{})
	if err = filepath.WalkDir(templatesDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if d.IsDir() {
			return nil
		}

		if filepath.Ext(path) != ".html" {
			return nil
		}

		var b []byte
		if b, err = os.ReadFile(path); err != nil {
			return err
		}

		for _, m := range staticRefRE.FindAllSubmatch(b, -1) {
			p := filepath.ToSlash(strings.TrimSpace(string(m[1])))
			if p == "" {
				continue
			}
			if !strings.HasPrefix(p, "/") {
				p = "/" + p
			}
			seen[p] = struct{}{}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)

	return out, nil
}

// staticPathResolvable reports whether logicalPath (e.g. "/js/main.js") is served after a
// build: either present in manifest mapping to an on-disk file under distDir, or present
// as a file at the same relative path under distDir (allowlisted copy).
func staticPathResolvable(t *testing.T, distDir string, manifest map[string]string, logicalPath string) bool {
	t.Helper()

	logicalPath = filepath.ToSlash(strings.TrimSpace(logicalPath))
	if logicalPath == "" {
		return false
	}

	if !strings.HasPrefix(logicalPath, "/") {
		logicalPath = "/" + logicalPath
	}

	var rel string
	if hashed, ok := manifest[logicalPath]; ok {
		// Bundled entries: manifest maps logical URL to hashed filename; file must exist on disk.
		rel = strings.TrimPrefix(strings.TrimSpace(hashed), "/")
	} else {
		// Copy-only assets: served at the same path under dist as under static (allowlisted).
		rel = strings.TrimPrefix(logicalPath, "/")
	}

	if rel == "" {
		return false
	}
	if _, statErr := os.Stat(filepath.Join(distDir, filepath.FromSlash(rel))); statErr != nil {
		return false
	}
	return true
}

// fileContainsString opens a file at the given path and returns true if the
// file contains the specified search string.
func fileContainsString(path, search string) bool {
	var (
		f   *os.File
		err error
	)

	if f, err = os.Open(path); err != nil {
		return false
	}
	defer f.Close()

	buf := make([]byte, 4096)
	for {
		var n int
		if n, err = f.Read(buf); err != nil {
			if n > 0 {
				if strings.Contains(string(buf[:n]), search) {
					return true
				}
			}
			break
		}
		if strings.Contains(string(buf[:n]), search) {
			return true
		}
	}
	return false
}
