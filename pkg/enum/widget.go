package enum

//go:generate enumify -names widgetNames

// Widget identifies UI controls for metric feedback. Extend when product defines variants.
type Widget uint8

const (
	WidgetUnknown Widget = iota
	WidgetText
	WidgetTextArea
	WidgetNumber
	WidgetSelect
	WidgetCheckbox
)

var widgetNames = []string{
	"unknown",
	"text",
	"text-area",
	"number",
	"select",
	"checkbox",
}
