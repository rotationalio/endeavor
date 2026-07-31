package slugify_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/slugify"
)

func TestValidateReserved(t *testing.T) {
	require.ErrorIs(t, slugify.Validate("default"), slugify.ErrReserved)
	require.NoError(t, slugify.Validate("openai"))
}

func TestSlugifyEscapesReserved(t *testing.T) {
	s := slugify.Slugify("Default")
	require.NotEqual(t, "default", s)
	require.NotEmpty(t, s)
}

func TestSlugifyModCustom(t *testing.T) {
	s := slugify.SlugifyMod("Default", func(name string) string { return name + "-custom" })
	require.Equal(t, "default-custom", s)
}

func TestIsReservedCaseInsensitive(t *testing.T) {
	require.True(t, slugify.IsReserved("Default"))
	require.True(t, slugify.IsReserved("TYPES"))
}
