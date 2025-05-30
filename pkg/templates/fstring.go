package templates

// F-string is a simple string template formatter similar to Python's f-strings.
// TOOD: Implement validation and rendering logic.
type FString struct{}

func NewFString() *FString {
	return &FString{}
}

func (f *FString) Validate(template string) error {
	return nil
}

func (f *FString) Render(template string, data map[string]any) (string, error) {
	return template, nil
}
