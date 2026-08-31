package server

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/tokens"
	"go.rtnl.ai/tidal/fields"
)

func TestCountExperimentPromptTokens(t *testing.T) {
	prompts := horizon.Prompts{
		{
			Index:    0,
			Role:     horizon.RoleSystem,
			Template: "You are helpful.",
			Renderer: render.Go,
		},
		{
			Index:    1,
			Role:     horizon.RoleUser,
			Template: "Hello, {{ .name }}!",
			Renderer: render.Go,
		},
	}
	versions := []*models.TestCaseVersion{
		{Context: fields.NullJSONB{JSONB: fields.JSONB(`{"name":"Ada"}`), Valid: true}},
		{Context: fields.NullJSONB{JSONB: fields.JSONB(`{"name":"Grace"}`), Valid: true}},
	}

	got, err := countExperimentPromptTokens(prompts, versions)
	require.NoError(t, err)

	expected := 0
	for _, content := range []string{"You are helpful.", "Hello, Ada!", "You are helpful.", "Hello, Grace!"} {
		count, err := tokens.TokenCount(content)
		require.NoError(t, err)
		expected += count
	}
	require.Equal(t, expected, got)
}
