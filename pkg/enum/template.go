package enum

//go:generate enumify -names templateFormatNames

// Supported template formats for rendering prompts.
type TemplateFormat uint8

const (
	TemplateFormatUnknown TemplateFormat = iota
	TemplateFormatSprintf
	TemplateFormatJinja
	TemplateFormatGo
)

var templateFormatNames = []string{
	"unknown",
	"sprintf",
	"jinja",
	"go",
}
