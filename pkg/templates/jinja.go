package templates

// Jinja implements a template formatter for Jinja-style templates.
// TOOD: Implement validation and rendering logic.
type Jinja struct{}

func NewJinja() *Jinja {
	return &Jinja{}
}

func (j *Jinja) Validate(template string) error {
	return nil
}

func (j *Jinja) Render(template string, data map[string]any) (string, error) {
	return template, nil
}
