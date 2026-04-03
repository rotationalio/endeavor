package ai_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
)

func TestParseOptions(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		// No options: optional fields on Options are empty or nil.
		o, err := ai.ParseOptions()
		require.NoError(t, err)
		require.False(t, o.ReturnUsage())
		require.Empty(t, o.APIKey())
		require.Nil(t, o.Params())
		require.Nil(t, o.Tools())
		require.Nil(t, o.OutputModalities())
		require.Nil(t, o.ImageConfigJSON())
	})

	t.Run("returnUsage", func(t *testing.T) {
		// ReturnUsage alone sets only the usage flag.
		o, err := ai.ParseOptions(ai.ReturnUsage())
		require.NoError(t, err)
		require.True(t, o.ReturnUsage())
	})

	t.Run("withAPIKey", func(t *testing.T) {
		// Single WithAPIKey stores that string on Options.
		o, err := ai.ParseOptions(ai.WithAPIKey("k"))
		require.NoError(t, err)
		require.Equal(t, "k", o.APIKey())

		// Chained WithAPIKey overwrites; the last value wins.
		o2, err := ai.ParseOptions(
			ai.WithAPIKey("first"),
			ai.WithAPIKey("second"),
		)
		require.NoError(t, err)
		require.Equal(t, "second", o2.APIKey())
	})

	t.Run("withParams", func(t *testing.T) {
		// WithParams snapshots when built into a new map: caller clears the
		// source map before parse; Options keeps entries and does not share
		// the map header.
		m := map[string]any{"temperature": 0.5}
		opt := ai.WithParams(m)
		delete(m, "temperature")
		o, err := ai.ParseOptions(opt)
		require.NoError(t, err)
		p := o.Params()
		require.NotEqual(t, reflect.ValueOf(m).Pointer(), reflect.ValueOf(p).Pointer())
		require.Equal(t, 0.5, p["temperature"])

		// Sequential WithParams calls each replace the entire params map.
		o4, err := ai.ParseOptions(
			ai.WithParams(map[string]any{"a": 1}),
			ai.WithParams(map[string]any{"b": 2}),
		)
		require.NoError(t, err)
		p4 := o4.Params()
		require.NotContains(t, p4, "a")
		require.Equal(t, 2, p4["b"])
	})

	t.Run("withTools", func(t *testing.T) {
		// WithTools snapshots and deep-copies: caller replaces a slice slot
		// before parse; stored tool uses a new slice and *Tool
		orig := &ai.Tool{
			Type: "function",
			Function: ai.ToolFunction{
				Name:        "n",
				Description: "d",
				Parameters:  json.RawMessage(`{"type":"object"}`),
			},
		}
		tools := []*ai.Tool{orig}
		callerTools := tools
		opt := ai.WithTools(tools)
		tools[0] = &ai.Tool{Type: "replaced"}
		o, err := ai.ParseOptions(opt)
		require.NoError(t, err)
		got := o.Tools()
		require.Len(t, got, 1)
		require.NotEqual(t, reflect.ValueOf(callerTools).Pointer(), reflect.ValueOf(got).Pointer())
		require.NotSame(t, got[0], callerTools[0])
		require.NotSame(t, got[0], orig)
		require.Equal(t, "function", got[0].Type)
		require.Equal(t, "n", got[0].Function.Name)
		require.JSONEq(t, `{"type":"object"}`, string(got[0].Function.Parameters))

		// Mutating the original *Tool after parse does not change the stored copy (including nested JSON).
		orig.Type = "mutated"
		orig.Function.Name = "x"
		orig.Function.Parameters = json.RawMessage(`null`)
		stored := o.Tools()[0]
		require.Equal(t, "function", stored.Type)
		require.Equal(t, "n", stored.Function.Name)
		require.JSONEq(t, `{"type":"object"}`, string(stored.Function.Parameters))
	})

	t.Run("withOutputModalities", func(t *testing.T) {
		// Snapshot and distinct backing: mutating the caller slice before parse
		// does not change stored modalities.
		want := []ai.OutputModality{ai.OutputModalityText, ai.OutputModalityImage}
		mods := append([]ai.OutputModality(nil), want...)
		opt := ai.WithOutputModalities(mods)
		mods[0] = ai.OutputModalityAudio
		o, err := ai.ParseOptions(opt)
		require.NoError(t, err)
		got := o.OutputModalities()
		require.Equal(t, want, got)
		require.NotEqual(t, reflect.ValueOf(mods).Pointer(), reflect.ValueOf(got).Pointer())
	})

	t.Run("withImageConfigJSON", func(t *testing.T) {
		// Snapshot and distinct bytes: mutating the caller buffer before parse
		// does not change stored JSON; backing is not aliased.
		raw := []byte(`{"size":"1024x1024"}`)
		opt := ai.WithImageConfigJSON(json.RawMessage(raw))
		raw[2] = 'X'
		o, err := ai.ParseOptions(opt)
		require.NoError(t, err)
		stored := o.ImageConfigJSON()
		require.JSONEq(t, `{"size":"1024x1024"}`, string(stored))
		require.NotEqual(t,
			reflect.ValueOf(raw).Pointer(),
			reflect.ValueOf(stored).Pointer(),
		)
	})

	t.Run("chain", func(t *testing.T) {
		tools := []*ai.Tool{{Type: "function"}}
		mods := []ai.OutputModality{ai.OutputModalityText, ai.OutputModalityImage}
		imageCfg := json.RawMessage(`{"size":"512x512"}`)

		// One ParseOptions call with every Option type; each sets an independent field on Options.
		o, err := ai.ParseOptions(
			ai.ReturnUsage(),
			ai.WithAPIKey("chain-key"),
			ai.WithParams(map[string]any{"max_tokens": 99}),
			ai.WithTools(tools),
			ai.WithOutputModalities(mods),
			ai.WithImageConfigJSON(imageCfg),
		)
		require.NoError(t, err)
		require.True(t, o.ReturnUsage())
		require.Equal(t, "chain-key", o.APIKey())
		require.Equal(t, 99, o.Params()["max_tokens"])
		require.Len(t, o.Tools(), 1)
		require.Equal(t, "function", o.Tools()[0].Type)
		require.Equal(t, mods, o.OutputModalities())
		require.JSONEq(t, `{"size":"512x512"}`, string(o.ImageConfigJSON()))
	})
}
