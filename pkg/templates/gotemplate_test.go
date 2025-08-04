package templates_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/templates"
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
