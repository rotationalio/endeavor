package postgres_test

import (
	"context"
	"strings"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
)

func (s *storeTestSuite) TestSlugifyExperiment() {
	ctx := context.Background()
	tx, err := s.store.BeginTx(ctx, postgres.WriteOpts)
	s.NoError(err, "could not begin transaction")
	defer tx.Rollback()

	// When the slug does not exist, we should get a simple slug back.
	slug, err := tx.SlugifyExperiment("Image Classification with CNNs")
	s.NoError(err, "could not slugify experiment")
	s.Equal("image-classification-with-cnns", slug, "unexpected slug returned, was an experiment named 'Image Classification with CNNs' created before this test?")

	// When the slug does exist, we should get a slug with a suffix back.
	err = tx.CreateExperiment(&models.Experiment{
		Name:   "Image Classification with CNNs",
		Slug:   "image-classification-with-cnns",
		Status: enum.ExperimentStatusDraft,
		TaskID: MustParseHexULID("0199ce80d70a95f2d7501cc40212c8e7"),
		LLMID:  MustParseHexULID("0199ce841f3457c51f75db64ed9e6596"),
	})
	s.NoError(err, "could not create experiment")

	for range 16 {
		slug, err = tx.SlugifyExperiment("Image Classification with CNNs")
		s.NoError(err, "could not slugify experiment")
		s.NotEqual("image-classification-with-cnns", slug, "expected a different slug since 'image-classification-with-cnns' already exists")
		s.True(strings.HasPrefix(slug, "image-classification-with-cnns-"), "expected slug to have prefix 'image-classification-with-cnns-'")
	}
}
