// RequestOption tests apply helpers directly to [Options] in this package (not api_test) so
// unexported fields can be asserted without constructing HTTP requests.
package api

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequestOptions(t *testing.T) {
	t.Run("WithData", func(t *testing.T) {
		// WithData snapshots when called: mutating the caller buffer before
		// apply does not change the body stored on Options.
		payload := []byte(`{"x":1}`)
		opt := WithData(payload)
		payload[1] = 'Y'
		o := &Options{}
		require.NoError(t, opt(o))
		require.Equal(t, byte('"'), o.data[1])
	})

	t.Run("WithParams", func(t *testing.T) {
		// Snapshot and distinct map: caller clears the source Values before
		// apply; Options still has the entry and does not alias the caller map.
		params := url.Values{}
		params.Set("foo", "bar")
		opt := WithParams(&params)
		params.Del("foo")
		o := &Options{}
		require.NoError(t, opt(o))
		require.NotSame(t, &params, o.params)
		require.Equal(t, []string{"bar"}, (*o.params)["foo"])

		// Cloned per-key slices: mutating a caller []string row does not change stored values.
		params3 := url.Values{"k": []string{"first", "second"}}
		o3 := &Options{}
		require.NoError(t, WithParams(&params3)(o3))
		params3["k"][0] = "changed"
		require.Equal(t, "first", (*o3.params)["k"][0])
	})

	t.Run("WithAccessToken", func(t *testing.T) {
		// Token is stored on Options for Authorization when building requests.
		o := &Options{}
		require.NoError(t, WithAccessToken("override-token")(o))
		require.Equal(t, "override-token", o.accessToken)
	})
}
