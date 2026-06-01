package enum

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseWidget(t *testing.T) {
	w, err := ParseWidget("0")
	require.NoError(t, err)
	require.Equal(t, WidgetUnknown, w)
}
