// RequestOption tests apply helpers directly to [Options] in this package (not api_test) so
// unexported fields can be asserted without constructing HTTP requests.
package api

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestWithData_copiesByteSlice ensures WithData clones []byte payloads so mutating the caller’s
// slice after applying the option does not change stored body bytes.
func TestWithData_copiesByteSlice(t *testing.T) {
	o := &Options{}
	payload := []byte(`{"x":1}`)
	require.NoError(t, WithData(payload)(o))

	payload[1] = 'Y'

	stored := o.data.([]byte)
	require.Equal(t, byte('{'), stored[0])
	require.Equal(t, byte('"'), stored[1])
}

// TestWithParams_copiesURLValues ensures WithParams does not alias the caller’s map or value
// slices: deleting keys or mutating []string elements on the caller must leave Options.params
// unchanged.
func TestWithParams_copiesURLValues(t *testing.T) {
	o := &Options{}
	params := url.Values{}
	params.Set("foo", "bar")
	require.NoError(t, WithParams(&params)(o))

	require.NotSame(t, &params, o.params, "stored *url.Values must not alias caller map")

	params.Del("foo")
	require.Equal(t, []string{"bar"}, (*o.params)["foo"])

	params2 := url.Values{"k": []string{"first", "second"}}
	o2 := &Options{}
	require.NoError(t, WithParams(&params2)(o2))
	params2["k"][0] = "changed"
	require.Equal(t, "first", (*o2.params)["k"][0])
}

// TestWithAccessToken_setsField checks WithAccessToken assigns the token read by NewRequest when
// building the Authorization header.
func TestWithAccessToken_setsField(t *testing.T) {
	o := &Options{}
	require.NoError(t, WithAccessToken("override-token")(o))
	require.Equal(t, "override-token", o.accessToken)
}
