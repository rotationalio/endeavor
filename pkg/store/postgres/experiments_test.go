package postgres_test

import (
	"context"
	"strings"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/ulid"
)

func (s *storeTestSuite) TestSlugifyExperiment() {
	ctx := context.Background()
	tx, err := s.store.BeginTx(ctx, postgres.WriteOpts)
	s.NoError(err, "could not begin transaction")
	defer tx.Rollback()

	// When the slug does not exist, we should get a simple slug back.
	taskID := MustParseHexULID("0199ce80d70a95f2d7501cc40212c8e7")
	slug, err := tx.SlugifyExperiment("Image Classification with CNNs", taskID)
	s.NoError(err, "could not slugify experiment")
	s.Equal("image-classification-with-cnns", slug, "unexpected slug returned, was an experiment named 'Image Classification with CNNs' created before this test?")

	// When the slug exists, it should try to create a unique slug with the task slug as a prefix.
	err = tx.CreateExperiment(&models.Experiment{
		Name:   "Image Classification with CNNs",
		Slug:   "image-classification-with-cnns",
		Status: enum.ExperimentStatusDraft,
		TaskID: taskID,
		LLMID:  MustParseHexULID("0199ce841f3457c51f75db64ed9e6596"),
	})
	s.NoError(err, "could not create experiment")

	slug, err = tx.SlugifyExperiment("Image Classification with CNNs", taskID)
	s.NoError(err, "could not slugify experiment")
	s.Equal("compute-sentiment-image-classification-with-cnns", slug, "expected slug to be prefixed with task slug 'compute-sentiment-'")

	// Finally, if the agent slug prefix is not unique, it should fall back to random suffixes.
	err = tx.CreateExperiment(&models.Experiment{
		Name:   "Image Classification with CNNs",
		Slug:   "compute-sentiment-image-classification-with-cnns",
		Status: enum.ExperimentStatusDraft,
		TaskID: taskID,
		LLMID:  MustParseHexULID("0199ce841f3457c51f75db64ed9e6596"),
	})
	s.NoError(err, "could not create experiment")

	for range 16 {
		slug, err = tx.SlugifyExperiment("Image Classification with CNNs", taskID)
		s.NoError(err, "could not slugify experiment")
		s.NotEqual("image-classification-with-cnns", slug, "expected a different slug since 'image-classification-with-cnns' already exists")
		s.True(strings.HasPrefix(slug, "image-classification-with-cnns-"), "expected slug to have prefix 'image-classification-with-cnns-'")
	}
}

func (s *storeTestSuite) TestExperimentCapabilitiesSuccess() {
	// Prep
	ctx := context.Background()
	tx, err := s.store.BeginTx(ctx, postgres.WriteOpts)
	s.NoError(err, "could not begin transaction")
	defer tx.Rollback()

	exp := &models.Experiment{
		Name:   "Available Capabilities Experiment",
		Slug:   "available-capabilities-experiment",
		Status: enum.ExperimentStatusDraft,
		TaskID: MustParseHexULID("0199ce80d70a95f2d7501cc40212c8e7"),
		LLMID:  MustParseHexULID("0199ce841f3457c51f75db64ed9e6596"),
		AvailableCapabilities: &models.ExperimentCapabilities{
			Integration: ulid.MakeSecure(),
			Tools:       []ulid.ULID{ulid.MakeSecure(), ulid.MakeSecure(), ulid.MakeSecure()},
			Resources:   []ulid.ULID{ulid.MakeSecure(), ulid.MakeSecure(), ulid.MakeSecure()},
			Prompts:     []ulid.ULID{ulid.MakeSecure(), ulid.MakeSecure(), ulid.MakeSecure()},
		},
	}

	// Create
	err = tx.CreateExperiment(exp)
	s.NoError(err, "could not create experiment")

	// Retrieve
	exp2, err := tx.RetrieveExperiment(exp.ID)
	s.NoError(err, "could not retrieve experiment")
	s.Equal(exp.AvailableCapabilities.Integration, exp2.AvailableCapabilities.Integration)
	s.Len(exp2.AvailableCapabilities.Tools, 3)
	s.Len(exp2.AvailableCapabilities.Resources, 3)
	s.Len(exp2.AvailableCapabilities.Prompts, 3)

	// Add a tool, remove a resource, leave the prompts alone
	exp.AvailableCapabilities.Tools = append(exp.AvailableCapabilities.Tools, ulid.MakeSecure())
	exp.AvailableCapabilities.Resources = exp.AvailableCapabilities.Resources[:2]

	// Update
	err = tx.UpdateExperiment(exp)
	s.NoError(err, "could not update experiment")

	// Retrieve
	exp3, err := tx.RetrieveExperiment(exp.ID)
	s.NoError(err, "could not retrieve experiment")
	s.Equal(exp.AvailableCapabilities.Integration, exp3.AvailableCapabilities.Integration)
	s.Len(exp3.AvailableCapabilities.Tools, 4)
	s.Len(exp3.AvailableCapabilities.Resources, 2)
	s.Len(exp3.AvailableCapabilities.Prompts, 3)

	// Remove all capabilities
	exp.AvailableCapabilities = nil

	// Update
	err = tx.UpdateExperiment(exp)
	s.NoError(err, "could not update experiment")

	// Retrieve
	exp4, err := tx.RetrieveExperiment(exp.ID)
	s.NoError(err, "could not retrieve experiment")
	s.True(exp4.AvailableCapabilities.IsZero())
}
