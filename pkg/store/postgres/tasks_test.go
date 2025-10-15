package postgres_test

import (
	"context"
	"strings"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
)

func (s *storeTestSuite) TestSlugifyTask() {
	ctx := context.Background()
	tx, err := s.store.BeginTx(ctx, postgres.WriteOpts)
	s.NoError(err, "could not begin transaction")
	defer tx.Rollback()

	slug, err := tx.SlugifyTask("Identify Vehicles in Movie Frames")
	s.NoError(err, "could not slugify task")
	s.Equal("identify-vehicles-in-movie-frames", slug, "unexpected slug returned, was a task named 'Identify Vehicles in Movie Frames' created before this test?")

	err = tx.CreateTask(&models.Task{
		AgentID: MustParseHexULID("0199ce7eeb587e2e97012aa685ee0534"),
		Name:    "Identify Vehicles in Movie Frames",
		Slug:    "identify-vehicles-in-movie-frames",
	})
	s.NoError(err, "could not create task")

	for range 16 {
		slug, err = tx.SlugifyTask("Identify Vehicles in Movie Frames")
		s.NoError(err, "could not slugify task")
		s.NotEqual("identify-vehicles-in-movie-frames", slug, "expected a different slug since 'identify-vehicles-in-toll-lane' already exists")
		s.True(strings.HasPrefix(slug, "identify-vehicles-in-movie-frames-"), "expected slug to have prefix 'identify-vehicles-in-movie-frames-'")
	}
}
