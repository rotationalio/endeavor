package models_test

import "testing"

func TestPromptTemplate(t *testing.T) {
	t.Run("TestRenderTemplate", func(t *testing.T) {
		// Test rendering a prompt template that has a system and user message
	})

	t.Run("TestRenderError", func(t *testing.T) {
		// Test the error path when rendering a prompt template
	})
}

func TestTemplateContext(t *testing.T) {
	t.Run("TestParseJSON", func(t *testing.T) {
		// Test parsing a JSON string into TemplateContext
	})

	t.Run("TestParseRaw", func(t *testing.T) {
		// Test parsing a raw string into TemplateContext
	})
}
