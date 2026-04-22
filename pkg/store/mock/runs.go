package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Runs Transaction methods
//===========================================================================

func (t *Tx) ListRuns(experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	mustOn("OnListRuns", t.OnListRuns)
	return t.OnListRuns(experimentID, page)
}

func (t *Tx) CreateRun(in *models.Run) error {
	mustOn("OnCreateRun", t.OnCreateRun)
	return t.OnCreateRun(in)
}

func (t *Tx) RetrieveRun(id ulid.ULID) (*models.Run, error) {
	mustOn("OnRetrieveRun", t.OnRetrieveRun)
	return t.OnRetrieveRun(id)
}

func (t *Tx) UpdateRun(in *models.Run) error {
	mustOn("OnUpdateRun", t.OnUpdateRun)
	return t.OnUpdateRun(in)
}

func (t *Tx) DeleteRun(id ulid.ULID) error {
	mustOn("OnDeleteRun", t.OnDeleteRun)
	return t.OnDeleteRun(id)
}

//===========================================================================
// Run tasks Transaction methods
//===========================================================================

func (t *Tx) ListRunTasks(runID ulid.ULID) (out []*models.RunTask, err error) {
	mustOn("OnListRunTasks", t.OnListRunTasks)
	return t.OnListRunTasks(runID)
}

func (t *Tx) CreateRunTask(in *models.RunTask) (err error) {
	mustOn("OnCreateRunTask", t.OnCreateRunTask)
	return t.OnCreateRunTask(in)
}

func (t *Tx) RetrieveRunTask(runID, testCaseID ulid.ULID) (out *models.RunTask, err error) {
	mustOn("OnRetrieveRunTask", t.OnRetrieveRunTask)
	return t.OnRetrieveRunTask(runID, testCaseID)
}

func (t *Tx) LookupRunTask(generationID ulid.ULID) (out *models.RunTask, err error) {
	mustOn("OnLookupRunTask", t.OnLookupRunTask)
	return t.OnLookupRunTask(generationID)
}

func (t *Tx) UpdateRunTask(in *models.RunTask) (err error) {
	mustOn("OnUpdateRunTask", t.OnUpdateRunTask)
	return t.OnUpdateRunTask(in)
}

func (t *Tx) DeleteRunTask(runID, testCaseID ulid.ULID) (err error) {
	mustOn("OnDeleteRunTask", t.OnDeleteRunTask)
	return t.OnDeleteRunTask(runID, testCaseID)
}

//===========================================================================
// Runs Store methods
//===========================================================================

func (s *Store) ListRuns(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	mustOn("OnListRuns", s.OnListRuns)
	return s.OnListRuns(ctx, experimentID, page)
}

func (s *Store) CreateRun(ctx context.Context, in *models.Run) error {
	mustOn("OnCreateRun", s.OnCreateRun)
	return s.OnCreateRun(ctx, in)
}

func (s *Store) RetrieveRun(ctx context.Context, id ulid.ULID) (*models.Run, error) {
	mustOn("OnRetrieveRun", s.OnRetrieveRun)
	return s.OnRetrieveRun(ctx, id)
}

func (s *Store) UpdateRun(ctx context.Context, in *models.Run) error {
	mustOn("OnUpdateRun", s.OnUpdateRun)
	return s.OnUpdateRun(ctx, in)
}

func (s *Store) DeleteRun(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteRun", s.OnDeleteRun)
	return s.OnDeleteRun(ctx, id)
}

//===========================================================================
// Run tasks Store methods
//===========================================================================

func (s *Store) ListRunTasks(ctx context.Context, runID ulid.ULID) (out []*models.RunTask, err error) {
	mustOn("OnListRunTasks", s.OnListRunTasks)
	return s.OnListRunTasks(ctx, runID)
}

func (s *Store) CreateRunTask(ctx context.Context, in *models.RunTask) (err error) {
	mustOn("OnCreateRunTask", s.OnCreateRunTask)
	return s.OnCreateRunTask(ctx, in)
}

func (s *Store) RetrieveRunTask(ctx context.Context, runID, testCaseID ulid.ULID) (out *models.RunTask, err error) {
	mustOn("OnRetrieveRunTask", s.OnRetrieveRunTask)
	return s.OnRetrieveRunTask(ctx, runID, testCaseID)
}

func (s *Store) LookupRunTask(ctx context.Context, generationID ulid.ULID) (out *models.RunTask, err error) {
	mustOn("OnLookupRunTask", s.OnLookupRunTask)
	return s.OnLookupRunTask(ctx, generationID)
}

func (s *Store) UpdateRunTask(ctx context.Context, in *models.RunTask) (err error) {
	mustOn("OnUpdateRunTask", s.OnUpdateRunTask)
	return s.OnUpdateRunTask(ctx, in)
}

func (s *Store) DeleteRunTask(ctx context.Context, runID, testCaseID ulid.ULID) (err error) {
	mustOn("OnDeleteRunTask", s.OnDeleteRunTask)
	return s.OnDeleteRunTask(ctx, runID, testCaseID)
}
