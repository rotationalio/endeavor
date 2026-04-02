package ai_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
)

// Options tests cover ParseOptions and Option helpers: field wiring, defensive copies of inputs,
// and overwrite/chaining rules.

// TestParseOptions_Defaults verifies the default Options value is empty.
func TestParseOptions_Defaults(t *testing.T) {
	o, err := ai.ParseOptions()
	require.NoError(t, err)
	require.False(t, o.ReturnUsage())
	require.Empty(t, o.APIKey())
	require.Nil(t, o.Params())
	require.Nil(t, o.Tools())
	require.Nil(t, o.OutputModalities())
	require.Nil(t, o.ImageConfigJSON())
}

// TestParseOptions_ReturnUsage verifies ReturnUsage flips the flag read by Options.ReturnUsage().
func TestParseOptions_ReturnUsage(t *testing.T) {
	o, err := ai.ParseOptions(ai.ReturnUsage())
	require.NoError(t, err)
	// Expect: flag surfaces on the parsed Options value.
	require.True(t, o.ReturnUsage())
}

// TestParseOptions_WithAPIKey checks the per-request API key override used by HTTP adapters.
func TestParseOptions_WithAPIKey(t *testing.T) {
	o, err := ai.ParseOptions(ai.WithAPIKey("k"))
	require.NoError(t, err)
	// Expect: exact string stored for adapters that read APIKey().
	require.Equal(t, "k", o.APIKey())
}

// TestParseOptions_WithParams ensures params are copied, readable on Options, and match caller values.
func TestParseOptions_WithParams(t *testing.T) {
	m := map[string]any{"temperature": 0.5}
	o, err := ai.ParseOptions(ai.WithParams(m))
	require.NoError(t, err)

	// Identity: Options holds a different map than the caller (no shared map header).
	require.NotEqual(t,
		reflect.ValueOf(m).Pointer(),
		reflect.ValueOf(o.Params()).Pointer(),
		"WithParams must not store the caller's map header",
	)
	// Values: entries are visible for JSON merge / request build.
	require.Contains(t, o.Params(), "temperature")
	require.Equal(t, 0.5, o.Params()["temperature"])
}

// TestParseOptions_WithTools ensures tools are deep-copied: new slice, new *Tool values, same semantics.
func TestParseOptions_WithTools(t *testing.T) {
	tools := []*ai.Tool{{Type: "function"}}
	o, err := ai.ParseOptions(ai.WithTools(tools))
	require.NoError(t, err)
	got := o.Tools()

	// Shape: one tool in, one tool out.
	require.Len(t, got, len(tools))

	// Identity: new slice backing and new *Tool pointers (deep copy).
	require.NotEqual(t,
		reflect.ValueOf(tools).Pointer(),
		reflect.ValueOf(got).Pointer(),
		"WithTools must not reuse the caller's tools slice backing",
	)
	require.NotSame(t, tools[0], got[0], "WithTools must not reuse caller *Tool pointers")

	// Values: wire-format fields match (DeepEqual on *Tool compares pointed-to structs).
	require.Equal(t, tools[0], got[0])
}

// TestParseOptions_InputCopiesAreIndependent checks that mutating caller-owned containers or *Tool
// fields after ParseOptions does not change what Options stores (complements identity asserts above).
func TestParseOptions_InputCopiesAreIndependent(t *testing.T) {
	t.Run("params map", func(t *testing.T) {
		// Mutate caller map after parse; Options should still have the key.
		m := map[string]any{"k": 1}
		o, err := ai.ParseOptions(ai.WithParams(m))
		require.NoError(t, err)
		delete(m, "k")
		p := o.Params()
		require.Contains(t, p, "k")
		require.Equal(t, 1, p["k"])
	})

	t.Run("tools slice", func(t *testing.T) {
		// Replace caller slice element; stored tool unchanged (slice was cloned).
		tools := []*ai.Tool{{Type: "function"}}
		o, err := ai.ParseOptions(ai.WithTools(tools))
		require.NoError(t, err)
		tools[0] = &ai.Tool{Type: "changed"}
		require.Equal(t, "function", o.Tools()[0].Type)
	})

	t.Run("tools deep", func(t *testing.T) {
		// Mutate original *Tool and Parameters bytes; stored copy unchanged.
		orig := &ai.Tool{
			Type: "function",
			Function: ai.ToolFunction{
				Name:        "n",
				Description: "d",
				Parameters:  json.RawMessage(`{"type":"object"}`),
			},
		}
		o, err := ai.ParseOptions(ai.WithTools([]*ai.Tool{orig}))
		require.NoError(t, err)
		orig.Type = "mutated"
		orig.Function.Name = "x"
		orig.Function.Parameters = json.RawMessage(`null`)
		got := o.Tools()[0]
		require.Equal(t, "function", got.Type)
		require.Equal(t, "n", got.Function.Name)
		require.Equal(t, "d", got.Function.Description)
		require.JSONEq(t, `{"type":"object"}`, string(got.Function.Parameters))
	})

	t.Run("output modalities", func(t *testing.T) {
		// Mutate caller slice element; Options keeps the parsed modality list.
		mods := []ai.OutputModality{ai.OutputModalityText}
		o, err := ai.ParseOptions(ai.WithOutputModalities(mods))
		require.NoError(t, err)
		mods[0] = ai.OutputModalityImage
		require.Equal(t, ai.OutputModalityText, o.OutputModalities()[0])
	})

	t.Run("image config JSON", func(t *testing.T) {
		// Mutate caller byte buffer; stored RawMessage unchanged.
		raw := []byte(`{"size":"1024x1024"}`)
		o, err := ai.ParseOptions(ai.WithImageConfigJSON(json.RawMessage(raw)))
		require.NoError(t, err)
		raw[2] = 'X'
		require.JSONEq(t, `{"size":"1024x1024"}`, string(o.ImageConfigJSON()))
	})
}

// TestParseOptions_WithOutputModalities records requested output channels and clones the slice.
func TestParseOptions_WithOutputModalities(t *testing.T) {
	mods := []ai.OutputModality{ai.OutputModalityText, ai.OutputModalityImage}
	o, err := ai.ParseOptions(ai.WithOutputModalities(mods))
	require.NoError(t, err)
	got := o.OutputModalities()

	// Values: order and enum values preserved.
	require.Equal(t, mods, got)
	// Identity: not the caller's slice backing.
	require.NotEqual(t,
		reflect.ValueOf(mods).Pointer(),
		reflect.ValueOf(got).Pointer(),
		"WithOutputModalities must not reuse the caller's slice backing",
	)
}

// TestParseOptions_WithImageConfigJSON preserves raw JSON and clones the byte slice.
func TestParseOptions_WithImageConfigJSON(t *testing.T) {
	raw := json.RawMessage(`{"size":"1024x1024"}`)
	o, err := ai.ParseOptions(ai.WithImageConfigJSON(raw))
	require.NoError(t, err)
	stored := o.ImageConfigJSON()

	// Values: JSON content equivalent.
	require.JSONEq(t, string(raw), string(stored))
	// Identity: not the caller's RawMessage backing array.
	require.NotEqual(t,
		reflect.ValueOf(raw).Pointer(),
		reflect.ValueOf(stored).Pointer(),
		"WithImageConfigJSON must not alias the caller's RawMessage bytes",
	)
}

// TestParseOptions_ChainsLastWinsForSameField documents that later options overwrite earlier ones
// when they target the same backing field (here, apiKey).
func TestParseOptions_ChainsLastWinsForSameField(t *testing.T) {
	o, err := ai.ParseOptions(
		ai.WithAPIKey("first"),
		ai.WithAPIKey("second"),
	)
	require.NoError(t, err)
	// Expect: last WithAPIKey wins.
	require.Equal(t, "second", o.APIKey())
}

// TestParseOptions_CombinesIndependentFields shows unrelated options accumulate on one Options value.
func TestParseOptions_CombinesIndependentFields(t *testing.T) {
	o, err := ai.ParseOptions(
		ai.ReturnUsage(),
		ai.WithAPIKey("x"),
		ai.WithParams(map[string]any{"max_tokens": 10}),
	)
	require.NoError(t, err)
	// Expect: each field set by a different Option is present together.
	require.True(t, o.ReturnUsage())
	require.Equal(t, "x", o.APIKey())
	p := o.Params()
	require.Contains(t, p, "max_tokens")
	require.Equal(t, 10, p["max_tokens"])
}

// TestParseOptions_WithParamsReplacesMap checks that each WithParams replaces the entire params map
// (no deep merge with prior WithParams).
func TestParseOptions_WithParamsReplacesMap(t *testing.T) {
	o, err := ai.ParseOptions(
		ai.WithParams(map[string]any{"a": 1}),
		ai.WithParams(map[string]any{"b": 2}),
	)
	require.NoError(t, err)
	// Expect: second map only; first map's keys gone.
	p := o.Params()
	require.NotContains(t, p, "a")
	require.Contains(t, p, "b")
	require.Equal(t, 2, p["b"])
}
