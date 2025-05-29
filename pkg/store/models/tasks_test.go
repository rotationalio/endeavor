package models_test

import (
	"encoding/json"
	"testing"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/stretchr/testify/require"
)

func TestTemplateArgs(t *testing.T) {
	t.Run("TestMarshalValues", func(t *testing.T) {
		args := models.TemplateArgs{
			"bool_true":  &models.TypedValue{Type: enum.DataTypeBoolean, Value: true},
			"bool_false": &models.TypedValue{Type: enum.DataTypeBoolean, Value: false},
			"uint":       &models.TypedValue{Type: enum.DataTypeUInt, Value: uint(42)},
			"int":        &models.TypedValue{Type: enum.DataTypeInt, Value: int(-42)},
			"float":      &models.TypedValue{Type: enum.DataTypeFloat, Value: 3.14},
			"string":     &models.TypedValue{Type: enum.DataTypeString, Value: "hello"},
			"date":       &models.TypedValue{Type: enum.DataTypeDate, Value: "2023-10-01T00:00:00Z"},
		}

		data, err := json.Marshal(args)
		require.NoError(t, err, "failed to marshal TemplateArgs to JSON")

		unmarshalled := models.TemplateArgs{}
		require.NoError(t, json.Unmarshal(data, &unmarshalled), "failed to unmarshal JSON back to TemplateArgs")
		require.Equal(t, args, unmarshalled, "unmarshalled TemplateArgs do not match original")
	})

	t.Run("TestMarshalInvalidType", func(t *testing.T) {
		args := models.TemplateArgs{
			"invalid": &models.TypedValue{Type: enum.DataTypeString, Value: make(chan int)},
		}
		_, err := json.Marshal(args)
		require.Error(t, err, "expected error when marshalling invalid type in TemplateArgs")
	})
}
