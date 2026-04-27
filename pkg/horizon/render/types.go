package render

//go:generate enumify -names typeNames
type Type uint8

const (
	Unknown Type = iota
	Sprintf
	Jinja
	Go
)

var typeNames = []string{
	"unknown",
	"sprintf",
	"jinja",
	"go",
}
