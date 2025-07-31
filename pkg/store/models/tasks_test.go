package models_test

import (
	"encoding/json"
	"testing"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/stretchr/testify/require"
)

func TestTemplateArgs(t *testing.T) {
	t.Run("TestMarshalValues", func(t *testing.T) {
		args := models.TemplateContext{
			User: map[string]any{
				"bool_true":  true,
				"bool_false": false,
				"uint":       float64(42),
				"int":        float64(-42),
				"float":      3.14,
				"string":     "hello",
				"date":       "2023-10-01T00:00:00Z",
			},
		}

		data, err := json.Marshal(args)
		require.NoError(t, err, "failed to marshal TemplateArgs to JSON")

		unmarshalled := models.TemplateContext{}
		require.NoError(t, json.Unmarshal(data, &unmarshalled), "failed to unmarshal JSON back to TemplateContext")
		require.Equal(t, args, unmarshalled, "unmarshalled TemplateContext do not match original")
	})

	t.Run("TestMarshalInvalidType", func(t *testing.T) {
		args := models.TemplateContext{
			User: map[string]any{
				"invalid": make(chan int),
			},
		}
		_, err := json.Marshal(args)
		require.Error(t, err, "expected error when marshalling invalid type in TemplateArgs")
	})
}
