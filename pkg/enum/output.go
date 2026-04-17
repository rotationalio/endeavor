package enum

//go:generate enumify -names outputTypeNames

// Supported output types for evaluating prompts.
type OutputType uint8

const (
	OutputTypeUnknown OutputType = iota
	OutputTypeText
	OutputTypeMarkdown
	OutputTypeJSON
	OutputTypeXML
	OutputTypeCSV
	OutputTypeHTML
	OutputTypeYAML
)

var outputTypeNames = []string{
	"unknown",
	"text",
	"markdown",
	"json",
	"xml",
	"csv",
	"html",
	"yaml",
}
