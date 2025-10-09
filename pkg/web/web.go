package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin/render"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/web/markdown"
	"go.rtnl.ai/x/humanize"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

//go:embed all:static
//go:embed all:templates
var content embed.FS

const (
	partials           = "partials/**/*.html"
	partialsComponents = "partials/components/**/*.html"
	subComponents      = "components/**/*.html"
)

var (
	includes = []string{"*.html", "components/*.html", "components/**/*.html"}
	// partialsIncludes = []string{} // TODO: include partialsComponents if needed

	excludes = map[string]struct{}{
		"partials":   {},
		"components": {},
	}
)

// Static creates the StaticFS that contains our static assets.
// For use in gin, call router.StaticFS("/static", web.Static()).
func Static() http.FileSystem {
	staticFiles, err := fs.Sub(content, "static")
	if err != nil {
		panic(fmt.Errorf("failed to create static file system: %w", err))
	}
	return http.FS(staticFiles)
}

// Template returns a FileSystem that contains the HTML templates.
func Templates() fs.FS {
	templateFiles, err := fs.Sub(content, "templates")
	if err != nil {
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
		// Skip excluded directories
		name := entry.Name()
		if _, ok := excludes[name]; ok || !entry.IsDir() {
			continue
		}

		// Create includes pattern for the layout.
		pattern := fmt.Sprintf("%s/**/*.html", name)
		patternInclude := make([]string, 0, len(includes)+2)
		patternInclude = append(patternInclude, includes...)

		if components := fmt.Sprintf("%s/components/*.html", name); globExists(fsys, components) {
			patternInclude = append(patternInclude, components)
		}

		if components := fmt.Sprintf("%s/components/**/*.html", name); globExists(fsys, components) {
			patternInclude = append(patternInclude, components)
		}

		// Ensure current layout is last in the template list.
		patternInclude = append(patternInclude, fmt.Sprintf("%s/*.html", name))

		// Add templates to the renderer.
		if err = render.AddPattern(fsys, pattern, patternInclude...); err != nil {
			return nil, err
		}
	}

	// Add partials to the templates.
	// Partials are rendered independently with other templates included.
	if err = render.AddPattern(fsys, partials, subComponents, partialsComponents); err != nil {
		return nil, err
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

		log.Trace().Str("template", name).Strs("patterns", patterns).Msg("parsed template")
	}
	return nil
}

// Create functions available to templates.
func (r *Render) FuncMap() template.FuncMap {

	if r.funcs == nil {
		r.funcs = template.FuncMap{
			"agentcolor":    agentColor,
			"astype":        asType,
			"autoformat":    autoFormat,
			"datetime":      datetime,
			"dict":          templateDict,
			"indentjson":    indentJSON,
			"initials":      getinitials,
			"isNil":         isNil,
			"lowercase":     lowercase,
			"moment":        humanize.Time,
			"richtext":      markdown.RenderHTMLWithDefaults,
			"roundDecimals": roundDecimals,
			"scoreEq":       scoreEq,
			"titlecase":     titlecase,
			"truncate":      truncate,
			"uppercase":     uppercase,
		}
	}
	return r.funcs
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

	initials := ""

	for _, word := range words {
		if len(word) > 0 {
			initials += string(word[0])
		}
	}
	return strings.ToUpper(initials)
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
	var buf bytes.Buffer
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

func isNil(v any) bool {
	return v == nil
}

func scoreEq(val *float64, cmp float64) bool {
	if val == nil {
		return false
	}
	return *val == cmp
}

func asType(s, mime string) any {
	switch mime {
	case enum.MimeTypeTextMarkdown.String():
		if md, err := markdown.RenderHTMLWithDefaults(s); err == nil {
			return md
		}
	case enum.MimeTypeApplicationJSON.String():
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

// Rounds a floating point number (can be a string) to a specified number of
// decimals.
func roundDecimals(num any, decimals int) (float64, error) {
	factor := math.Pow(10, float64(decimals))
	switch t := num.(type) {
	case float32:
		return math.Round(float64(t)*factor) / factor, nil
	case float64:
		return math.Round(t*factor) / factor, nil
	case *float32:
		return math.Round(float64(*t)*factor) / factor, nil
	case *float64:
		return math.Round((*t)*factor) / factor, nil
	case string:
		f, err := strconv.ParseFloat(t, 64)
		return math.Round(f*factor) / factor, err
	default:
		return 0.0, fmt.Errorf("number type '%T' not supported", num)
	}
}

// ===========================================================================
// Template Helpers
// ===========================================================================

func templateDict(values ...interface{}) map[string]interface{} {
	if len(values)%2 != 0 {
		return nil
	}

	dict := make(map[string]interface{})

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
