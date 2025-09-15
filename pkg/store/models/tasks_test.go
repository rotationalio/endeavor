package models_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

func TestTemplateArgs(t *testing.T) {
	t.Run("TestMarshalValues", func(t *testing.T) {
		args := models.InputContext{
			Value: map[string]any{
				"bool_true":  true,
				"bool_false": false,
				"uint":       float64(42),
				"int":        float64(-42),
				"float":      3.14,
				"string":     "hello",
				"date":       "2023-10-01T00:00:00Z",
			},
			Mime: enum.MimeTypeApplicationJSON,
		}

		data, err := json.Marshal(args)
		require.NoError(t, err, "failed to marshal TemplateArgs to JSON")

		unmarshalled := models.InputContext{}
		require.NoError(t, json.Unmarshal(data, &unmarshalled), "failed to unmarshal JSON back to TemplateContext")
		require.Equal(t, args, unmarshalled, "unmarshalled TemplateContext do not match original")
	})

	t.Run("TestMarshalInvalidType", func(t *testing.T) {
		args := models.InputContext{
			Value: map[string]any{
				"invalid": make(chan int),
			},
			Mime: enum.MimeTypeApplicationJSON,
		}
		_, err := json.Marshal(args)
		require.Error(t, err, "expected error when marshalling invalid type in TemplateArgs")
	})
}
