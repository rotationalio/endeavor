package enum

//go:generate enumify -names widgetNames

// Widget identifies UI controls for metric feedback. Extend when product defines variants.
type Widget uint8

const (
	WidgetUnknown Widget = iota
)

var widgetNames = []string{
	"unknown",
}

// init sets up the widget parser to handle legacy "0" values.
func init() {
	defaultParser := widgetParser
	widgetParser = func(w any) (Widget, error) {
		if s, ok := w.(string); ok {
			if s == "0" {
				return WidgetUnknown, nil
			}
		}
		return defaultParser(w)
	}
}
