package postgres_test

import (
	"context"
	"strings"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
)

func (s *storeTestSuite) TestSlugifyTask() {
	ctx := context.Background()
	tx, err := s.store.BeginTx(ctx, postgres.WriteOpts)
	s.NoError(err, "could not begin transaction")
	defer tx.Rollback()

	// When the slug does not exist, we should get a simple slug back.
	agentID := MustParseHexULID("0199ce7eeb587e2e97012aa685ee0534")
	slug, err := tx.SlugifyTask("Identify Vehicles in Movie Frames", agentID)
	s.NoError(err, "could not slugify task")
	s.Equal("identify-vehicles-in-movie-frames", slug, "unexpected slug returned, was a task named 'Identify Vehicles in Movie Frames' created before this test?")

	// When the slug exists, it should try to create a unique slug with the agent slug as a prefix.
	err = tx.CreateTask(&models.Task{
		AgentID: agentID,
		Name:    "Identify Vehicles in Movie Frames",
		Slug:    "identify-vehicles-in-movie-frames",
	})
	s.NoError(err, "could not create task")

	slug, err = tx.SlugifyTask("Identify Vehicles in Movie Frames", agentID)
	s.NoError(err, "could not slugify task")
	s.Equal("cinephile-identify-vehicles-in-movie-frames", slug, "expected slug to be prefixed with agent slug 'cinephile-'")

	// Finally, if the agent slug prefix is not unique, it should fall back to random suffixes.
	err = tx.CreateTask(&models.Task{
		AgentID: agentID,
		Name:    "Identify Vehicles in Movie Frames",
		Slug:    "cinephile-identify-vehicles-in-movie-frames",
	})
	s.NoError(err, "could not create task")

	for range 16 {
		slug, err = tx.SlugifyTask("Identify Vehicles in Movie Frames", agentID)
		s.NoError(err, "could not slugify task")
		s.NotEqual("identify-vehicles-in-movie-frames", slug, "expected a different slug since 'identify-vehicles-in-movie-frames' already exists")
		s.True(strings.HasPrefix(slug, "identify-vehicles-in-movie-frames-"), "expected slug to have prefix 'identify-vehicles-in-movie-frames-'")
	}
}
