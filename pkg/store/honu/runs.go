//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Runs Transaction Methods
//===========================================================================

func (t *Tx) ListRuns(experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateRun(*models.Run) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveRun(ulid.ULID) (*models.Run, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateRun(*models.Run) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteRun(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Run Tasks Transaction Methods
//===========================================================================

func (t *Tx) ListRunTasks(runID ulid.ULID) (out []*models.RunTask, err error) {
	return out, nil
}

func (t *Tx) CreateRunTask(in *models.RunTask) (err error) {
	return nil
}

func (t *Tx) RetrieveRunTask(runID, testCaseID ulid.ULID) (out *models.RunTask, err error) {
	return out, nil
}

func (t *Tx) LookupRunTask(generationID ulid.ULID) (out *models.RunTask, err error) {
	return out, nil
}

func (t *Tx) UpdateRunTask(in *models.RunTask) (err error) {
	return nil
}

func (t *Tx) DeleteRunTask(runID, testCaseID ulid.ULID) (err error) {
	return nil
}

//===========================================================================
// Runs Store Methods
//===========================================================================

func (s *Store) ListRuns(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateRun(context.Context, *models.Run) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveRun(context.Context, ulid.ULID) (*models.Run, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateRun(context.Context, *models.Run) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteRun(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Run Tasks Store Methods
//===========================================================================

func (s *Store) ListRunTasks(ctx context.Context, runID ulid.ULID) (out []*models.RunTask, err error) {
	return out, nil
}

func (s *Store) CreateRunTask(ctx context.Context, in *models.RunTask) (err error) {
	return nil
}

func (s *Store) RetrieveRunTask(ctx context.Context, runID, testCaseID ulid.ULID) (out *models.RunTask, err error) {
	return out, nil
}

func (s *Store) LookupRunTask(ctx context.Context, generationID ulid.ULID) (out *models.RunTask, err error) {
	return out, nil
}

func (s *Store) UpdateRunTask(ctx context.Context, in *models.RunTask) (err error) {
	return nil
}

func (s *Store) DeleteRunTask(ctx context.Context, runID, testCaseID ulid.ULID) (err error) {
	return nil
}
