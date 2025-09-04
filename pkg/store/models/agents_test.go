package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func TestAgentSlug(t *testing.T) {
	t.Run("UniqueSlugs", func(t *testing.T) {
		// Create two slugs with the same name but different IDs
		name := "Test Agent"
		agents := []*models.Agent{
			{
				BaseModel: models.BaseModel{
					ID: ulid.Make(),
				},
				Name: name,
			},
			{
				BaseModel: models.BaseModel{
					ID: ulid.Make(),
				},
				Name: name,
			},
		}
		for _, agent := range agents {
			agent.MakeSlug()
			require.NotEmpty(t, agent.Slug, "expected non-empty slug")
		}

		require.NotEqual(t, agents[0].Slug, agents[1].Slug, "expected different slugs for different IDs")
	})
}
