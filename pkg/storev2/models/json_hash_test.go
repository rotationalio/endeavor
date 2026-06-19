package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
)

func TestJSONBytesForHash_keyOrderStable(t *testing.T) {
	a := []byte(`{"z":1,"a":2}`)
	b := []byte(`{"a":2,"z":1}`)
	ha := JSONBytesForHash(a)
	hb := JSONBytesForHash(b)
	require.Equalf(t, ha, hb, "expected equal canonical bytes:\n%q\n%q", ha, hb)
}

func TestJSONBytesForHash_empty(t *testing.T) {
	require.Nil(t, JSONBytesForHash(nil), "nil input want nil")
	require.Nil(t, JSONBytesForHash([]byte{}), "empty input want nil")
}
