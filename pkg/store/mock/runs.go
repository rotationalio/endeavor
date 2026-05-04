package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Runs Transaction methods
//===========================================================================

func (t *Tx) ListRuns(experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	t.incCall("ListRuns")
	mustOn("OnListRuns", t.OnListRuns)
	return t.OnListRuns(experimentID, page)
}

func (t *Tx) CreateRun(in *models.Run) error {
	t.incCall("CreateRun")
	mustOn("OnCreateRun", t.OnCreateRun)
	return t.OnCreateRun(in)
}

func (t *Tx) RetrieveRun(id ulid.ULID) (*models.Run, error) {
	t.incCall("RetrieveRun")
	mustOn("OnRetrieveRun", t.OnRetrieveRun)
	return t.OnRetrieveRun(id)
}

func (t *Tx) UpdateRun(in *models.Run) error {
	t.incCall("UpdateRun")
	mustOn("OnUpdateRun", t.OnUpdateRun)
	return t.OnUpdateRun(in)
}

func (t *Tx) DeleteRun(id ulid.ULID) error {
	t.incCall("DeleteRun")
	mustOn("OnDeleteRun", t.OnDeleteRun)
	return t.OnDeleteRun(id)
}

//===========================================================================
// Run tasks Transaction methods
//===========================================================================

func (t *Tx) ListRunTasks(runID ulid.ULID) (out []*models.RunTask, err error) {
	t.incCall("ListRunTasks")
	mustOn("OnListRunTasks", t.OnListRunTasks)
	return t.OnListRunTasks(runID)
}

func (t *Tx) CreateRunTask(in *models.RunTask) (err error) {
	t.incCall("CreateRunTask")
	mustOn("OnCreateRunTask", t.OnCreateRunTask)
	return t.OnCreateRunTask(in)
}

func (t *Tx) RetrieveRunTask(runID, testCaseID ulid.ULID) (out *models.RunTask, err error) {
	t.incCall("RetrieveRunTask")
	mustOn("OnRetrieveRunTask", t.OnRetrieveRunTask)
	return t.OnRetrieveRunTask(runID, testCaseID)
}

func (t *Tx) LookupRunTask(generationID ulid.ULID) (out *models.RunTask, err error) {
	t.incCall("LookupRunTask")
	mustOn("OnLookupRunTask", t.OnLookupRunTask)
	return t.OnLookupRunTask(generationID)
}

func (t *Tx) UpdateRunTask(in *models.RunTask) (err error) {
	t.incCall("UpdateRunTask")
	mustOn("OnUpdateRunTask", t.OnUpdateRunTask)
	return t.OnUpdateRunTask(in)
}

func (t *Tx) DeleteRunTask(runID, testCaseID ulid.ULID) (err error) {
	t.incCall("DeleteRunTask")
	mustOn("OnDeleteRunTask", t.OnDeleteRunTask)
	return t.OnDeleteRunTask(runID, testCaseID)
}

//===========================================================================
// Runs Store methods
//===========================================================================

func (s *Store) ListRuns(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	s.incCall("ListRuns")
	fn, _ := s.takeOn("OnListRuns").(func(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error))
	mustOn("OnListRuns", fn)
	return fn(ctx, experimentID, page)
}

func (s *Store) CreateRun(ctx context.Context, in *models.Run) error {
	s.incCall("CreateRun")
	fn, _ := s.takeOn("OnCreateRun").(func(context.Context, *models.Run) error)
	mustOn("OnCreateRun", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveRun(ctx context.Context, id ulid.ULID) (*models.Run, error) {
	s.incCall("RetrieveRun")
	fn, _ := s.takeOn("OnRetrieveRun").(func(context.Context, ulid.ULID) (*models.Run, error))
	mustOn("OnRetrieveRun", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateRun(ctx context.Context, in *models.Run) error {
	s.incCall("UpdateRun")
	fn, _ := s.takeOn("OnUpdateRun").(func(context.Context, *models.Run) error)
	mustOn("OnUpdateRun", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteRun(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteRun")
	fn, _ := s.takeOn("OnDeleteRun").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteRun", fn)
	return fn(ctx, id)
}

//===========================================================================
// Run tasks Store methods
//===========================================================================

func (s *Store) ListRunTasks(ctx context.Context, runID ulid.ULID) (out []*models.RunTask, err error) {
	s.incCall("ListRunTasks")
	fn, _ := s.takeOn("OnListRunTasks").(func(ctx context.Context, runID ulid.ULID) ([]*models.RunTask, error))
	mustOn("OnListRunTasks", fn)
	return fn(ctx, runID)
}

func (s *Store) CreateRunTask(ctx context.Context, in *models.RunTask) (err error) {
	s.incCall("CreateRunTask")
	fn, _ := s.takeOn("OnCreateRunTask").(func(ctx context.Context, in *models.RunTask) error)
	mustOn("OnCreateRunTask", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveRunTask(ctx context.Context, runID, testCaseID ulid.ULID) (out *models.RunTask, err error) {
	s.incCall("RetrieveRunTask")
	fn, _ := s.takeOn("OnRetrieveRunTask").(func(ctx context.Context, runID, testCaseID ulid.ULID) (*models.RunTask, error))
	mustOn("OnRetrieveRunTask", fn)
	return fn(ctx, runID, testCaseID)
}

func (s *Store) LookupRunTask(ctx context.Context, generationID ulid.ULID) (out *models.RunTask, err error) {
	s.incCall("LookupRunTask")
	fn, _ := s.takeOn("OnLookupRunTask").(func(ctx context.Context, generationID ulid.ULID) (*models.RunTask, error))
	mustOn("OnLookupRunTask", fn)
	return fn(ctx, generationID)
}

func (s *Store) UpdateRunTask(ctx context.Context, in *models.RunTask) (err error) {
	s.incCall("UpdateRunTask")
	fn, _ := s.takeOn("OnUpdateRunTask").(func(ctx context.Context, in *models.RunTask) error)
	mustOn("OnUpdateRunTask", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteRunTask(ctx context.Context, runID, testCaseID ulid.ULID) (err error) {
	s.incCall("DeleteRunTask")
	fn, _ := s.takeOn("OnDeleteRunTask").(func(ctx context.Context, runID, testCaseID ulid.ULID) error)
	mustOn("OnDeleteRunTask", fn)
	return fn(ctx, runID, testCaseID)
}
