package testhelpers

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
)

// LoadFixture deserializes a JSON fixture file into the target value.
func LoadFixture(path string, out any) (err error) {
	var f *os.File
	if f, err = os.Open(path); err != nil {
		return err
	}
	defer f.Close()
	return json.NewDecoder(f).Decode(out)
}

// CheckStatusError asserts a returned error is an APIv2 status error.
func CheckStatusError(t testing.TB, err error, code int, message string) {
	t.Helper()

	require.Error(t, err, "expected an error")

	serr, ok := err.(*api.StatusError)
	require.True(t, ok, "expected error to be a status error")

	require.Equal(t, code, serr.StatusCode, "unexpected status code")
	require.Equal(t, message, serr.Reply.Error, "unexpected status message")
}
