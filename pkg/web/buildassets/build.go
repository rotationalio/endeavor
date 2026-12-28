// Package buildassets turns pkg/web/static into pkg/web/dist: bundled scripts and styles,
// a fingerprint map for URLs, and an allowlisted copy of other assets (images, vendor files, …).
package buildassets

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// AssetManifestFilename is written into dist/ and read at runtime from Static.Root.
const AssetManifestFilename = "asset-manifest.json"

// EntrySourcePaths are paths under pkg/web/static that the build replaces with hashed bundles.
// Do not copy these verbatim from static/ into dist/ (the bundle replaces them).
// scalar and other vendor-only scripts stay copy-only.
//
// Vendor JS (htmx, jQuery, Notyf, …) is loaded as classic scripts from templates, not bundled here.
var EntrySourcePaths = []string{
	"css/style.css",
	"js/auth.js",
	"js/htmx/config.js",
	"js/main.js",
	"js/studio/dashboard/detail.js",
	"js/studio/dashboard/index.js",
	"js/studio/evaluations/index.js",
	"js/studio/experiments/experimentDetail.js",
	"js/studio/experiments/experimentForm.js",
	"js/studio/experiments/index.js",
	"js/studio/generations/detail.js",
	"js/studio/generations/index.js",
	"js/studio/releases/generationDetail.js",
	"js/studio/sidebar.js",
	"js/studio/tasks/detail.js",
	"js/studio/tasks/index.js",
	"js/studio/tasks/tasksForm.js",
	"js/studio/testCases/addTextTestCaseForm.js",
	"js/studio/testCases/testCaseManagement.js",
	"js/workspace/compass/context.js",
	"js/workspace/compass/index.js",
	"js/workspace/compass/tasks.js",
	"js/workspace/compass/testCases.js",
	"js/workspace/compass/validation.js",
	"js/workspace/dashboard/usage.js",
	"js/workspace/governance/index.js",
	"js/workspace/media/index.js",
	"js/workspace/providers/detail.js",
	"js/workspace/registry/index.js",
	"js/workspace/team/createUserForm.js",
	"js/workspace/team/index.js",
	"js/workspace/tools/connectServer.js",
	"js/workspace/tools/detail.js",
	"js/workspace/tools/index.js",
}

// FindModuleRoot walks dir and parents until a directory containing go.mod is found.
// This supports `go generate` running with cwd set to pkg/web/.
func FindModuleRoot(dir string) (root string, err error) {
	var abs string
	if abs, err = filepath.Abs(dir); err != nil {
		return "", err
	}

	// Walk upward until we hit the filesystem root (Dir(cur)==cur) or find go.mod.
	for cur := abs; cur != filepath.Dir(cur); cur = filepath.Dir(cur) {
		if _, err = os.Stat(filepath.Join(cur, "go.mod")); err == nil {
			return cur, nil
		}
	}

	return "", fmt.Errorf("go.mod not found above %q", dir)
}

// Build runs the full asset pipeline into pkg/web/dist for a checked-out module tree.
// moduleRoot must be the directory that contains go.mod (not necessarily the process cwd).
func Build(moduleRoot string) (err error) {
	staticDir := filepath.Join(moduleRoot, "pkg", "web", "static")
	distDir := filepath.Join(moduleRoot, "pkg", "web", "dist")
	return BuildInto(staticDir, distDir)
}

// BuildInto runs the build pipeline into the given static and dist directories.
func BuildInto(staticDir, distDir string) (err error) {
	// Wipe dist so dropped entries and stale hashed filenames cannot linger.
	if err = os.RemoveAll(distDir); err != nil {
		return fmt.Errorf("could not remove dist directory: %w", err)
	}

	if err = os.MkdirAll(distDir, 0o755); err != nil {
		return fmt.Errorf("mkdir dist: %w", err)
	}

	// One esbuild pass for ESM entries (first-party JS/CSS). Vendor scripts are plain files
	// under static/ and are copied via the allowlist; templates load them without type="module"
	// so they attach globals (htmx, Notyf, …) for module app code.
	manifest := make(map[string]string)

	if err = runesbuild(staticDir, distDir, EntrySourcePaths, api.FormatESModule, manifest); err != nil {
		return fmt.Errorf("application script bundle: %w", err)
	}

	// Non-bundled assets (allowlist only); see allowlist.go.
	if err = copyAllowlistedStatic(staticDir, distDir); err != nil {
		return fmt.Errorf("copy static: %w", err)
	}

	// Persist logical URL → emitted path for the server’s static() helper.
	if err = writeManifest(distDir, manifest); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	return nil
}

// runesbuild bundles the given entry files (paths relative to staticDir) into distDir,
// merges output path metadata into manifest, and writes bundle files to disk.
func runesbuild(staticDir, distDir string, relEntries []string, format api.Format, manifest map[string]string) (err error) {
	// esbuild needs stable absolute roots for Outbase/Outdir and metafile path resolution.
	var (
		absStatic string
		absDist   string
	)
	if absStatic, err = filepath.Abs(staticDir); err != nil {
		return err
	}
	if absDist, err = filepath.Abs(distDir); err != nil {
		return err
	}

	// Resolve each entry to an absolute path under staticDir and ensure it exists before invoking the bundler.
	entryPaths := make([]string, len(relEntries))
	for i, rel := range relEntries {
		entryPaths[i] = filepath.Join(absStatic, filepath.FromSlash(rel))
		if _, err = os.Stat(entryPaths[i]); err != nil {
			return fmt.Errorf("entry missing %s: %w", rel, err)
		}
	}

	// Outbase and Outdir settings ensure that when the entry files (e.g., js/main.js) are bundled,
	// their output paths in distDir mirror their directory structure under staticDir. For example,
	// js/main.js in staticDir will be emitted as distDir/js/main-<hash>.js. The hashed filenames
	// help with browser cache-busting, so users always get the latest versions.
	// We enable esbuild's "Metafile" output (with AbsPaths) so we can later parse the build
	// results and generate a manifest mapping the original logical asset paths (like /js/main.js)
	// to their emitted, versioned filenames. This manifest is critical for production serving.
	result := api.Build(api.BuildOptions{
		EntryPoints:       entryPaths,
		Bundle:            true,
		Write:             true,
		AbsPaths:          api.MetafileAbsPath,
		Outdir:            absDist,
		Outbase:           absStatic,
		Format:            format,
		Platform:          api.PlatformBrowser,
		Target:            api.ES2022,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		MinifySyntax:      true,
		Metafile:          true,
		EntryNames:        "[dir]/[name]-[hash]",
		ChunkNames:        "chunks/[name]-[hash]",
		AssetNames:        "assets/[name]-[hash]",
		LogLevel:          api.LogLevelWarning,
		Sourcemap:         api.SourceMapNone,
		LegalComments:     api.LegalCommentsNone,
		AbsWorkingDir:     absStatic,
	})

	// Return every esbuild diagnostic so one failed build run surfaces all issues (not only the first).
	if len(result.Errors) > 0 {
		errList := make([]error, 0, len(result.Errors))
		for i := range result.Errors {
			errList = append(errList, errors.New(result.Errors[i].Text))
		}
		return errors.Join(errList...)
	}

	// Metafile is required to map logical entry paths to hashed output filenames.
	if result.Metafile == "" {
		return errors.New("asset build returned empty metadata (cannot write asset-manifest.json)")
	}
	return mergeMetafile(result.Metafile, absStatic, absDist, manifest)
}

// mergeMetafile maps logical template paths (e.g. /js/main.js) to emitted paths (/js/main-abc.js).
// It parses the bundler metadata JSON loosely so extra fields do not break decoding.
func mergeMetafile(metaJSON string, absStatic, absDist string, manifest map[string]string) (err error) {
	// Parse the esbuild metafile JSON which describes all files output by the build.
	var root map[string]json.RawMessage
	if err = json.Unmarshal([]byte(metaJSON), &root); err != nil {
		return fmt.Errorf("parse metafile: %w", err)
	}

	// Extract the "outputs" field from the metafile, which is itself a JSON object
	// mapping emitted output file paths to metadata about each output.
	var (
		rawOut json.RawMessage
		ok     bool
	)
	rawOut, ok = root["outputs"]
	if !ok {
		return errors.New("metafile: missing outputs")
	}

	// Parse the outputs object into a map: output path -> JSON metadata blob.
	var outputs map[string]json.RawMessage
	if err = json.Unmarshal(rawOut, &outputs); err != nil {
		return fmt.Errorf("metafile outputs: %w", err)
	}

	// Iterate through all outputs in the build.
	// The output list includes entry bundles, code chunks, and static assets.
	for outPath, detail := range outputs {
		var out struct {
			EntryPoint string `json:"entryPoint"`
		}
		// We only care about entry points, so skip chunks and assets.
		if err = json.Unmarshal(detail, &out); err != nil || out.EntryPoint == "" {
			continue
		}

		// The entryPoint path might be relative, so resolve it to absolute using absStatic as the base.
		ep := out.EntryPoint
		if !filepath.IsAbs(ep) {
			ep = filepath.Join(absStatic, ep)
		}

		// Compute the absolute path for the entrypoint file on disk.
		var epAbs string
		if epAbs, err = filepath.Abs(ep); err != nil {
			return err
		}

		// Compute the path of the entry file relative to the static/ directory.
		// If we failed to compute the relative path or it's not under static/ (e.g. "../js/main.js"), skip.
		var relEntry string
		if relEntry, err = filepath.Rel(absStatic, epAbs); err != nil {
			continue
		}
		if strings.HasPrefix(relEntry, "..") {
			continue
		}

		// logicalKey is the logical path that templates would use:
		// always with a leading slash and using forward slashes as separators.
		logicalKey := "/" + filepath.ToSlash(relEntry)

		// Now, map the emitted output file (outPath, as written by esbuild)
		// to a public path relative to the dist/ dir, always with a leading slash.
		// This becomes the URL segment exposed in the asset manifest for template resolution.
		var outAbs string
		if outAbs, err = filepath.Abs(outPath); err != nil {
			return err
		}
		var relOut string
		if relOut, err = filepath.Rel(absDist, outAbs); err != nil {
			// Output file not under distDir? Should never happen, but if it does, skip.
			continue
		}
		if strings.HasPrefix(relOut, "..") {
			continue
		}

		// publicPath is what will actually appear as the URL segment in templates, e.g. "/js/main-xxxx.js"
		publicPath := "/" + filepath.ToSlash(relOut)
		manifest[logicalKey] = publicPath
	}

	return nil
}

// entrySkipSet returns the set of static-relative paths that must not be copied verbatim to dist,
// because bundled outputs already replace them.
func entrySkipSet() map[string]struct{} {
	m := make(map[string]struct{}, len(EntrySourcePaths))
	for _, e := range EntrySourcePaths {
		m[filepath.ToSlash(e)] = struct{}{}
	}
	return m
}

// copyAllowlistedStatic copies only paths matched by [pathAllowlisted] from static/ into dist/.
func copyAllowlistedStatic(staticDir, distDir string) (err error) {
	// Prepare the set of paths to skip—bundled entries already replaced by the build.
	skip := entrySkipSet()
	return filepath.WalkDir(staticDir, func(path string, d fs.DirEntry, walkErr error) error {
		var (
			rel   string
			opErr error
		)

		if walkErr != nil {
			// If there is an error traversing directories or reading files, propagate it.
			return walkErr
		}

		// Skip directories; only process regular files.
		if d.IsDir() {
			return nil
		}

		if rel, opErr = filepath.Rel(staticDir, path); opErr != nil {
			return opErr
		}
		key := filepath.ToSlash(rel)

		// Only copy files that are allowlisted and not skipped due to being a bundled entry.
		if !pathAllowlisted(key, skip) {
			return nil
		}

		// Replicate the directory structure from staticDir under distDir.
		dst := filepath.Join(distDir, rel)
		if opErr = os.MkdirAll(filepath.Dir(dst), 0o755); opErr != nil {
			return opErr
		}

		// Copy the file from static/ -> dist/, overwriting the destination if it exists.
		return copyFile(path, dst)
	})
}

// copyFile copies one regular file from src to dst, overwriting dst if it exists.
func copyFile(src, dst string) (err error) {
	var (
		in  *os.File
		out *os.File
	)

	// Open the source file for reading.
	if in, err = os.Open(src); err != nil {
		return err
	}
	defer in.Close()

	// Create the destination file for writing.
	if out, err = os.Create(dst); err != nil {
		return err
	}
	defer out.Close()

	// Stream bytes; fsync happens on final Close().
	if _, err = io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

// writeManifest writes asset-manifest.json under distDir as pretty-printed JSON.
func writeManifest(distDir string, manifest map[string]string) (err error) {
	var b []byte
	if b, err = json.MarshalIndent(manifest, "", "  "); err != nil {
		return err
	}
	outPath := filepath.Join(distDir, AssetManifestFilename)
	if err = os.WriteFile(outPath, b, 0o644); err != nil {
		return err
	}
	return nil
}
