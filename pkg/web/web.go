package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin/render"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/markdown"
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
			"titlecase":        titlecase,
			"lowercase":        lowercase,
			"uppercase":        uppercase,
			"statuscolor":      statuscolor,
			"initials":         getinitials,
			"moment":           humanize.Time,
			"richtext":         markdown.RenderHTMLWithDefaults,
			"indentjson":       indentJSON,
			"datetime":         datetime,
			"metricicon":       enum.Icon,
			"dict":             templateDict,
			"taskstatus":       enum.BadgeColor,
			"taskicon":         enum.TaskTypeIcon,
			"experimentstatus": enum.ExperimentBadgeColor,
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

func datetime(t time.Time) string {
	return t.Format("January 2, 2006 3:04 PM")
}

func indentJSON(input json.RawMessage) (s string, err error) {
	var buf bytes.Buffer
	if err = json.Indent(&buf, input, "", "  "); err != nil {
		return "", err
	}

	// Better display for empty values
	switch s = buf.String(); s {
	case "null", "{}", "[]":
		return "None", nil
	}

	return s, nil
}

// ===========================================================================
// Status Helpers
// ===========================================================================

type EvaluationStatus uint8

const (
	EvaluationStatusUnknown EvaluationStatus = iota
	EvaluationStatusDraft
	EvaluationStatusReady
	EvaluationStatusRunning
	EvaluationStatusAwaiting
	EvaluationStatusPartial
	EvaluationStatusCompleted
	EvaluationStatusArchived
)

var evaluationStatusStrings = map[string]EvaluationStatus{
	"unknown":             EvaluationStatusUnknown,
	"draft":               EvaluationStatusDraft,
	"ready":               EvaluationStatusReady,
	"running":             EvaluationStatusRunning,
	"awaiting evaluation": EvaluationStatusAwaiting,
	"partially evaluated": EvaluationStatusPartial,
	"completed":           EvaluationStatusCompleted,
	"archived":            EvaluationStatusArchived,
}

func ParseEvaluationStatus(s any) (EvaluationStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return EvaluationStatusUnknown, nil
		}

		if e, ok := evaluationStatusStrings[v]; ok {
			return e, nil
		}
		return EvaluationStatusUnknown, fmt.Errorf("invalid status format: %q", s)

	case uint8:
		return EvaluationStatus(v), nil
	case EvaluationStatus:
		return v, nil
	default:
		return EvaluationStatusUnknown, fmt.Errorf("cannot parse %T to EvaluationStatus", s)
	}
}

type BadgeColor string

const (
	BadgeColorDraft     BadgeColor = "secondary"
	BadgeColorReady     BadgeColor = "warning"
	BadgeColorRunning   BadgeColor = "primary"
	BadgeColorAwaiting  BadgeColor = "danger"
	BadgeColorPartial   BadgeColor = "info"
	BadgeColorCompleted BadgeColor = "success"
	BadgeColorArchived  BadgeColor = "dark-subtle"
	BadgeColorUnknown   BadgeColor = "secondary"
)

var badgeColorStrings = map[EvaluationStatus]BadgeColor{
	EvaluationStatusDraft:     BadgeColorDraft,
	EvaluationStatusReady:     BadgeColorReady,
	EvaluationStatusRunning:   BadgeColorRunning,
	EvaluationStatusAwaiting:  BadgeColorAwaiting,
	EvaluationStatusPartial:   BadgeColorPartial,
	EvaluationStatusCompleted: BadgeColorCompleted,
	EvaluationStatusArchived:  BadgeColorArchived,
	EvaluationStatusUnknown:   BadgeColorUnknown,
}

func statuscolor(text string) (BadgeColor, error) {
	var status EvaluationStatus
	var err error
	if status, err = ParseEvaluationStatus(text); err != nil {
		return BadgeColorUnknown, err
	}

	if color, ok := badgeColorStrings[status]; ok {
		return color, nil
	}
	return BadgeColorUnknown, nil
}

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
