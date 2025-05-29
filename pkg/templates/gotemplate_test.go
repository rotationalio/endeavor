package templates_test

import (
	"testing"

	"github.com/rotationalio/endeavor/pkg/templates"
	"github.com/stretchr/testify/require"
)

func TestGoTemplate(t *testing.T) {
	t.Run("RenderSimple", func(t *testing.T) {
		template := &templates.GoTemplate{}
		data := map[string]any{
			"name": "World",
		}
		result, err := template.Render("Hello, {{.name}}!", data)
		require.NoError(t, err)
		require.Equal(t, "Hello, World!", result)
	})

	t.Run("BadTemplate", func(t *testing.T) {
		template := &templates.GoTemplate{}
		data := map[string]any{
			"name": "World",
		}
		_, err := template.Render("Hello, {{.name", data)
		require.Error(t, err)
	})
}
