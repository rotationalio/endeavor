package sqlite_test

import (
	"context"
)

func (s *storeTestSuite) TestListExperiments() {
	require := s.Require()
	ctx := context.Background()

	// List all experiments
	experiments, err := s.store.ListExperiments(ctx)
	require.NoError(err, "failed to list experiments")
	require.Len(experiments, 3, "expected 3 experiments")
}
