package web

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"log/slog"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/gin-gonic/gin/render"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/web/buildassets"
	"go.rtnl.ai/endeavor/pkg/web/markdown"
	"go.rtnl.ai/x/humanize"
	"go.rtnl.ai/x/mime"
	"go.rtnl.ai/x/rlog"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

//go:embed all:templates
var content embed.FS

var (
	includes = []string{"*.html", "components/*.html", "components/*/*.html"}
)

// Template returns a FileSystem that contains the HTML templates.
func Templates() fs.FS {
	var (
		templateFiles fs.FS
		err           error
	)
	if templateFiles, err = fs.Sub(content, "templates"); err != nil {
		panic(fmt.Errorf("failed to create template file system: %w", err))
	}
	return templateFiles
}

// Creates a new template renderer from the default templates.
// The required templates will be specified by its path relative to the templates directory.
func NewRender(fsys fs.FS) (render *Render, err error) {
	render = &Render{
		templates: make(map[string]*template.Template),
	}

	var entries []fs.DirEntry
	if entries, err = fs.ReadDir(fsys, "."); err != nil {
		return nil, err
	}

	for _, entry := range entries {
		name := entry.Name()

		// Create includes pattern for the layout.
		patterns := []string{
			fmt.Sprintf("%s/*.html", name),
			fmt.Sprintf("%s/*/*.html", name),
			fmt.Sprintf("%s/*/*/*.html", name),
			fmt.Sprintf("%s/*/*/*/*.html", name),
		}

		// Specify patterns to be included for component, partial, and form templates.
		resourcePatterns := []string{
			// Components
			"%s/components/*.html",
			"%s/components/*/*.html",
			"%s/*/components/*.html",
			"%s/*/components/*/*.html",
			// Forms
			"%s/forms/*.html",
			"%s/*/forms/*.html",
			"%s/*/forms/*/*.html",
			// Partials
			"%s/*/partials/*.html",
			"%s/*/partials/*/*.html",
		}

		patternInclude := make([]string, 0, len(includes)+len(resourcePatterns)+1)
		patternInclude = append(patternInclude, includes...)

		// Helper to conditionally append a pattern if it exists.
		appendGlob := func(pattern string) {
			if globExists(fsys, pattern) {
				patternInclude = append(patternInclude, pattern)
			}
		}

		for _, patternFormat := range resourcePatterns {
			appendGlob(fmt.Sprintf(patternFormat, name))
		}

		// Ensure current layout is last in the template list.
		patternInclude = append(patternInclude, fmt.Sprintf("%s/*.html", name))

		// Add templates to the renderer.
		for _, pattern := range patterns {
			if err = render.AddPattern(fsys, pattern, patternInclude...); err != nil {
				return nil, err
			}
		}
	}

	return render, nil
}

// Implements the render.HTMLRender interface for gin.
type Render struct {
	templates map[string]*template.Template
	funcs     template.FuncMap
}

var _ render.HTMLRender = &Render{}

func (r *Render) Instance(name string, data any) render.Render {
	return &render.HTML{
		Template: r.templates[name],
		Name:     filepath.Base(name),
		Data:     data,
	}
}

func (r *Render) AddPattern(fsys fs.FS, pattern string, includes ...string) (err error) {
	var names []string
	if names, err = fs.Glob(fsys, pattern); err != nil {
		return err
	}

	for _, name := range names {
		patterns := make([]string, 0, len(includes)+1)
		patterns = append(patterns, includes...)
		patterns = append(patterns, name)

		tmpl := template.New(name).Funcs(r.FuncMap())
		if r.templates[name], err = tmpl.ParseFS(fsys, patterns...); err != nil {
			return err
		}

		rlog.TraceAttrs(context.Background(), "parsed template",
			slog.String("template", name),
			slog.Any("patterns", patterns),
		)
	}
	return nil
}

// Create functions available to templates.
func (r *Render) FuncMap() template.FuncMap {

	if r.funcs == nil {
		r.funcs = template.FuncMap{
			"add":                  add,
			"agentcolor":           agentColor,
			"astype":               asType,
			"autoformat":           autoFormat,
			"commalist":            commalist,
			"compact":              compact,
			"compassOutputMime":    compassOutputMime,
			"compassScoring":       compassNormalizeScoring,
			"providerStatus":       providerStatusView,
			"datetime":             datetime,
			"dict":                 templateDict,
			"formatCostPerMillion": formatCostPerMillion,
			"formatFileSize":       formatFileSize,
			"formatLatency":        formatLatency,
			"hasCost":              hasCost,
			"hasSuffix":            strings.HasSuffix,
			"highlight":            highlight,
			"indentjson":           indentJSON,
			"initials":             getinitials,
			"isNil":                isNil,
			"join":                 join,
			"lowercase":            lowercase,
			"moment":               humanize.Time,
			"richtext":             markdown.RenderHTMLWithDefaults,
			"roundDecimals":        roundDecimals,
			"scoreEq":              scoreEq,
			"sub":                  sub,
			"static":               static(),
			"titlecase":            titlecase,
			"toJSON":               toJSON,
			"truncate":             truncate,
			"uppercase":            uppercase,
		}
	}
	return r.funcs
}

// compassOutputMime maps Compass task output hints to API mime types (e.g. text/plain, application/json).
func compassOutputMime(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "text", "plain", "text/plain":
		return string(mime.TextPlain)
	case "json", "application/json":
		return string(mime.ApplicationJSON)
	case "markdown", "text/markdown":
		return string(mime.TextMarkdown)
	default:
		return string(mime.UnknownMimeType)
	}
}

// compassNormalizeScoring normalizes a metric Scoring string for display in the UI.
func compassNormalizeScoring(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return ""
	}
	if strings.Contains(s, "likert") {
		s = strings.ReplaceAll(s, "_", "-")
		s = strings.ReplaceAll(s, " ", "-")
		for strings.Contains(s, "--") {
			s = strings.ReplaceAll(s, "--", "-")
		}
		return strings.Trim(s, "-")
	}
	s = strings.ReplaceAll(s, "_", "")
	s = strings.ReplaceAll(s, " ", "")
	return s
}

func globExists(fsys fs.FS, pattern string) (exists bool) {
	names, _ := fs.Glob(fsys, pattern)
	return len(names) > 0
}

// ===========================================================================
// String Helpers
// ===========================================================================

func titlecase(s string) string {
	title := cases.Title(language.English)
	return title.String(s)
}

func lowercase(s string) string {
	return strings.ToLower(s)
}

func uppercase(s string) string {
	return strings.ToUpper(s)
}

func getinitials(name string) string {
	words := strings.Fields(name)
	if len(words) == 0 {
		return ""
	}

	initials := strings.Builder{}

	for _, word := range words {
		if len(word) > 0 {
			initials.WriteString(string(word[0]))
		}
	}
	return strings.ToUpper(initials.String())
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func datetime(t time.Time) string {
	return t.Format("January 2, 2006 3:04 PM")
}

func indentJSON(input json.RawMessage) (s string, err error) {
	buf := bytes.Buffer{}

	if err = json.Indent(&buf, input, "", "  "); err != nil {
		return s, err
	}

	// Better display for empty values
	switch s = buf.String(); s {
	case "null", "{}", "[]":
		return "None", nil
	}

	return s, nil
}

func toJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func isNil(v any) bool {
	return v == nil
}

func scoreEq(val *float64, cmp float64) bool {
	if val == nil {
		return false
	}
	return *val == cmp
}

func asType(s string, mimeType mime.Type) any {
	switch mimeType {
	case mime.TextMarkdown:
		if md, err := markdown.RenderHTMLWithDefaults(s); err == nil {
			return md
		}
	case mime.ApplicationJSON:
		if data, err := indentJSON(json.RawMessage(s)); err == nil {
			return data
		}
	}

	return s
}

func autoFormat(s string) any {
	if strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
		if data, err := indentJSON(json.RawMessage(s)); err == nil {
			return data
		}
	}

	if html, err := markdown.RenderHTMLWithDefaults(s); err == nil {
		return html
	}

	return s
}

// Join a slice of strings with a separator.
func join(s []string, separator string) string {
	switch len(s) {
	case 0:
		return ""
	case 1:
		return s[0]
	default:
		return strings.Join(s, separator)
	}
}

// Join a slice of strings with a comma and a space.
func commalist(s []string) string {
	return join(s, ", ")
}

// ===========================================================================
// Math and Number Formatting Helpers
// ===========================================================================

func add(a, b int) int {
	return a + b
}

func sub(a, b int) int {
	return a - b
}

// formatFileSize formats a byte count using familiar file-size labels.
func formatFileSize(size *int64) string {
	if size == nil {
		return ""
	}

	const unit = float64(1024)
	value := float64(*size)
	// We love future-proofing.
	// Units use 1024-based scaling: byte (B), kilobyte (KB), megabyte (MB),
	// gigabyte (GB), terabyte (TB), petabyte (PB), exabyte (EB), zettabyte (ZB),
	// yottabyte (YB), ronnabyte (RB), quettabyte (QB)
	units := []string{
		"B", "KB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB", "RB", "QB",
	}
	index := 0

	for value >= unit && index < len(units)-1 {
		value /= unit
		index++
	}

	if index == 0 {
		return fmt.Sprintf("%d %s", *size, units[index])
	}
	return fmt.Sprintf("%.1f %s", value, units[index])
}

// formatLatency formats a latency in milliseconds as ms under 1s and s at 1s+.
func formatLatency(ms float64) string {
	rounded := math.Round(ms)
	switch {
	case ms < 1:
		return "<1ms"
	case rounded < 1000:
		return fmt.Sprintf("%.0fms", rounded)
	default:
		return fmt.Sprintf("%.2fs", rounded/1000)
	}
}

// Rounds a floating point number (can be a string) to a specified number of
// decimals.
func roundDecimals(num any, decimals int) string {
	fmtSpec := "%." + fmt.Sprintf("%d", decimals) + "f"
	switch num := num.(type) {
	case float32, float64:
		return fmt.Sprintf(fmtSpec, num)
	case *float32:
		if num != nil {
			return fmt.Sprintf(fmtSpec, *(*float32)(num))
		}
	case *float64:
		if num != nil {
			return fmt.Sprintf(fmtSpec, *(*float64)(num))
		}
	}

	return ""
}

// Compact a number such that 2000 becomes 2K, 2000000 becomes 2M, etc.
// An optional precision argument controls decimal places (default 1). Use 0 for
// rounded whole units (e.g. 131072 → "131K").
func compact(n any, precision ...int) string {
	var t int64
	switch v := n.(type) {
	case int:
		t = int64(v)
	case *int:
		if v == nil {
			return ""
		}
		t = int64(*v)
	case int32:
		t = int64(v)
	case *int32:
		if v == nil {
			return ""
		}
		t = int64(*v)
	case int64:
		t = v
	case *int64:
		if v == nil {
			return ""
		}
		t = *v
	default:
		return ""
	}

	decimals := 1
	if len(precision) > 0 {
		decimals = precision[0]
	}

	type unit struct {
		divisor int64
		suffix  string
	}

	units := []unit{
		{1_000_000_000, "B"},
		{1_000_000, "M"},
		{1_000, "K"},
	}

	for _, u := range units {
		if t >= u.divisor {
			v := float64(t) / float64(u.divisor)
			if decimals <= 0 {
				return fmt.Sprintf("%.0f%s", math.Round(v), u.suffix)
			}
			if v == float64(int64(v)) {
				return fmt.Sprintf("%.0f%s", v, u.suffix)
			}
			return fmt.Sprintf("%.*f%s", decimals, v, u.suffix)
		}
	}
	return strconv.FormatInt(t, 10)
}

// hasCost reports whether a per-token cost pointer is set (including zero for free models).
func hasCost(v *float64) bool {
	return v != nil
}

// formatCostPerMillion formats a per-token USD cost as the equivalent per 1M tokens.
// Nil pointers return an empty string; templates should use hasCost to show &mdash; for unknown costs.
// Negative per-token values (e.g. OpenRouter's -1 free sentinel) are treated as zero.
func formatCostPerMillion(f any) string {
	scale := func(v float64) string {
		if v < 0 {
			v = 0
		}
		return strconv.FormatFloat(v*1_000_000, 'f', 2, 64)
	}

	switch n := f.(type) {
	case float64:
		return scale(n)
	case *float64:
		if n != nil {
			return scale(*n)
		}
		return ""
	case float32:
		return scale(float64(n))
	case *float32:
		if n != nil {
			return scale(float64(*n))
		}
		return ""
	}
	return fmt.Sprintf("%v", f)
}

// ===========================================================================
// Template Helpers
// ===========================================================================

func templateDict(values ...any) map[string]any {
	if len(values)%2 != 0 {
		return nil
	}

	dict := make(map[string]any)

	for i := range values {
		if i%2 == 0 {
			key, ok := values[i].(string)
			if !ok {
				return nil
			}
			dict[key] = values[i+1]
		}
	}
	return dict
}

// TODO: Replace by giving users ability to set agent color in the UI.
func agentColor(name string) string {
	switch strings.ToLower(name) {
	case "quill":
		return "border-quill"
	case "triage assistant":
		return "border-warning"
	case "compliance monitor":
		return "border-success"
	case "grant matcher":
		return "border-secondary"
	case "maintenance forecaster":
		return "border-forecaster"
	case "prior auth assistant":
		return "border-prior-auth"
	case "voice of the customer":
		return "border-primary"
	case "brandguard":
		return "border-info"
	default:
		return "border-default"
	}
}

// assetManifestCache stores the last load outcome for a given static root.
// When Static.Root is pkg/web/dist (after build-assets), data holds the map for URL rewriting.
// loaded is true once we have attempted a read for root (including “file missing” in dev);
// data may be nil in that case so callers must not treat nil alone as “uncached.”
var assetManifestCache = struct {
	mu     sync.Mutex
	root   string
	data   map[string]string
	loaded bool
}{}

// loadAssetManifest reads asset-manifest.json from the filesystem static root, if present.
// Returns nil when serving from pkg/web/static during normal development (no manifest file),
// or when staticRoot is empty (e.g. CDN-only config with no local tree for manifest reads).
// Results are cached per root (including “no manifest”); change Static.Root to force a re-read.
func loadAssetManifest(staticRoot string) map[string]string {
	var (
		b   []byte
		err error
	)

	staticRoot = strings.TrimSpace(staticRoot)
	if staticRoot == "" {
		return nil
	}

	assetManifestCache.mu.Lock()
	defer assetManifestCache.mu.Unlock()

	// Return cached data if the root and loaded state match.
	if assetManifestCache.root == staticRoot && assetManifestCache.loaded {
		return assetManifestCache.data
	}

	// Read the asset manifest file from the static root.
	p := filepath.Join(staticRoot, buildassets.AssetManifestFilename)
	if b, err = os.ReadFile(p); err != nil {
		assetManifestCache.root = staticRoot
		assetManifestCache.data = nil
		assetManifestCache.loaded = true
		return nil
	}

	// Parse the JSON manifest into a map.
	m := make(map[string]string)

	if err = json.Unmarshal(b, &m); err != nil {
		assetManifestCache.root = staticRoot
		assetManifestCache.data = nil
		assetManifestCache.loaded = true
		return nil
	}

	// Cache the manifest data.
	assetManifestCache.root = staticRoot
	assetManifestCache.data = m
	assetManifestCache.loaded = true

	return m
}

// joinStaticURL joins a URL path prefix (e.g. /static) with an asset path (e.g. js/x.js).
func joinStaticURL(prefix, assetPath string) string {
	assetPath = strings.TrimPrefix(strings.TrimSpace(assetPath), "/")
	prefix = strings.TrimRight(strings.TrimSpace(prefix), "/")
	if prefix == "" {
		return "/" + assetPath
	}
	return prefix + "/" + assetPath
}

// staticAssetPathFromManifest turns a template asset path into the path segment used in
// the final URL (no leading slash), for joining with Static.URL or a CDN base.
func staticAssetPathFromManifest(root, path string) string {
	// Normalize the path to a leading slash; asset-manifest.json keys are
	// always prefixed with a slash.
	p := strings.TrimSpace(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}

	// If the root contains an asset-manifest.json file, use it to map the path
	// to a hashed filename.
	if m := loadAssetManifest(root); m != nil {
		if mapped, ok := m[p]; ok {
			return strings.TrimPrefix(strings.TrimSpace(mapped), "/")
		}
	}

	return strings.TrimPrefix(p, "/")
}

// static returns a function that resolves template asset paths into static URLs.
func static() func(path string) string {
	// Serve from a CDN.
	conf := config.MustGet()
	if !conf.Static.Serve {
		var (
			baseURL *url.URL
			err     error
		)
		if baseURL, err = url.Parse(conf.Static.URL); err != nil {
			rlog.FatalAttrs(context.Background(), "failed to parse static URL as a remote URL",
				slog.String("url", conf.Static.URL),
				slog.Any("err", err),
			)
			return nil
		}

		root := conf.Static.Root
		return func(path string) string {
			rel := staticAssetPathFromManifest(root, path)
			return baseURL.JoinPath(rel).String()
		}
	}

	// Serve from the filesystem.
	prefix := conf.Static.URL
	root := conf.Static.Root
	return func(path string) string {
		rel := staticAssetPathFromManifest(root, path)
		return joinStaticURL(prefix, rel)
	}
}

// highlight adds syntax highlighting.
func highlight(s string) template.HTML {
	md := goldmark.New(
		goldmark.WithExtensions(highlighting.NewHighlighting(
			highlighting.WithStyle("github-dark"),
			highlighting.WithFormatOptions(
				chromahtml.WithLineNumbers(false),
				chromahtml.WrapLongLines(true),
			),
		)),
	)
	buf := bytes.Buffer{}
	if err := md.Convert([]byte(s), &buf); err != nil {
		return template.HTML(html.EscapeString(s))
	}
	return template.HTML(buf.String())
}
