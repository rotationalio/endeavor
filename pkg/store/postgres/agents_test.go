package postgres_test

import (
	"context"
	"strings"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
)

func (s *storeTestSuite) TestSlugifyAgent() {
	ctx := context.Background()
	tx, err := s.store.BeginTx(ctx, postgres.WriteOpts)
	s.NoError(err, "could not begin transaction")
	defer tx.Rollback()

	// When the slug does not exist, we should get a simple slug back.
	slug, err := tx.SlugifyAgent("Verdant Skyways")
	s.NoError(err, "could not slugify agent")
	s.Equal("verdant-skyways", slug, "unexpected slug returned, was an agent named 'Verdant Skyways' created before this test?")

	// When the slug does exist, we should get a slug with a suffix back.
	err = tx.CreateAgent(&models.Agent{Name: "Verdant Skyways", Slug: "verdant-skyways"})
	s.NoError(err, "could not create agent")

	for range 16 {
		slug, err = tx.SlugifyAgent("Verdant Skyways")
		s.NoError(err, "could not slugify agent")
		s.NotEqual("verdant-skyways", slug, "expected a different slug since 'verdant-skyways' already exists")
		s.True(strings.HasPrefix(slug, "verdant-skyways-"), "expected slug to have prefix 'verdant-skyways-'")
	}
}
