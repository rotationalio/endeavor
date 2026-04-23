package buildassets

import (
	"path/filepath"
	"strings"
)

// CopyAllowlistExactFiles are paths relative to pkg/web/static that are copied verbatim
// into dist as single files (not directory trees). Keep sorted or grouped for readability.
var CopyAllowlistExactFiles = []string{
	"css/appstack.css",
	"favicon.ico",
	"robots.txt",
	"js/workspace/compass/floatProcessor.js",
}

// CopyAllowlistPrefixes are directory prefixes (always use a trailing slash). Any file
// under pkg/web/static whose relative path starts with one of these is copied to dist.
// Bundled first-party JS (e.g. js/events/) must NOT be listed here—it ships inside hashed bundles.
var CopyAllowlistPrefixes = []string{
	"css/vendor/",
	"img/",
	"js/appstack/",
	"js/htmx/",
	"js/rapidoc/",
	"js/vendor/",
	"templates/",
	"fonts/",
}

// pathAllowlisted reports whether rel (relative to static/, slash-separated) should be
// copied to dist. Files in skip are never copied even if they matched a prefix by mistake.
func pathAllowlisted(rel string, skip map[string]struct{}) bool {
	rel = filepath.ToSlash(rel)

	// Bundled sources are satisfied by hashed outputs, never by a verbatim copy.
	if _, isEntry := skip[rel]; isEntry {
		return false
	}

	// Single-file allowlist (e.g. favicon at static root).
	for _, exact := range CopyAllowlistExactFiles {
		if rel == filepath.ToSlash(exact) {
			return true
		}
	}

	// Directory trees: rel must start with the prefix (normalized to end with /).
	for _, prefix := range CopyAllowlistPrefixes {
		p := filepath.ToSlash(prefix)
		if !strings.HasSuffix(p, "/") {
			p += "/"
		}
		if strings.HasPrefix(rel, p) {
			return true
		}
	}

	return false
}
