package postgres

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Runs Transaction Methods
//===========================================================================

func (t *Tx) ListRuns(experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	return nil, nil
}

func (t *Tx) CreateRun(*models.Run) error {
	return nil
}

func (t *Tx) RetrieveRun(ulid.ULID) (*models.Run, error) {
	return nil, nil
}

func (t *Tx) UpdateRun(*models.Run) error {
	return nil
}

func (t *Tx) DeleteRun(ulid.ULID) error {
	return nil
}

//===========================================================================
// Runs Store Methods
//===========================================================================

func (s *Store) ListRuns(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	return nil, nil
}

func (s *Store) CreateRun(context.Context, *models.Run) error {
	return nil
}

func (s *Store) RetrieveRun(context.Context, ulid.ULID) (*models.Run, error) {
	return nil, nil
}

func (s *Store) UpdateRun(context.Context, *models.Run) error {
	return nil
}

func (s *Store) DeleteRun(context.Context, ulid.ULID) error {
	return nil
}
