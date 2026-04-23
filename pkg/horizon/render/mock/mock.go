package mock

import "go.rtnl.ai/endeavor/pkg/horizon/render"

// ============================================================================
// Mock Helper
// ============================================================================

type Mock struct {
	Err   error // If no callback function is specified, this error will be returned
	calls int   // The number of times the mock has been called
}

func (m *Mock) Calls() int {
	return m.calls
}

func (r *Mock) Called(expected int) bool {
	return r.calls == expected
}

func (m *Mock) Reset() {
	m.calls = 0
}

// ============================================================================
// Mock Renderer
// ============================================================================

type Renderer struct {
	Mock
	OnRender func(template string, data map[string]any) (string, error)
}

var _ render.Renderer = (*Renderer)(nil)

func (r *Renderer) Render(template string, data map[string]any) (string, error) {
	r.calls++
	if r.OnRender != nil {
		return r.OnRender(template, data)
	}
	return "", r.Err
}

func RenderErr(err error) *Renderer {
	return &Renderer{Mock: Mock{Err: err}}
}

// ============================================================================
// Mock Validator
// ============================================================================

type Validator struct {
	Mock
	OnValidate func(template string, data map[string]any) error
}

var _ render.Validator = (*Validator)(nil)

func (v *Validator) Validate(template string, data map[string]any) error {
	v.calls++
	if v.OnValidate != nil {
		return v.OnValidate(template, data)
	}
	return v.Err
}

func ValidateErr(err error) *Validator {
	return &Validator{Mock: Mock{Err: err}}
}
