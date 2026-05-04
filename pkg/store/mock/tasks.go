package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Task Transaction methods
//===========================================================================

func (t *Tx) ListTasks(agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error) {
	t.incCall("ListTasks")
	mustOn("OnListTasks", t.OnListTasks)
	return t.OnListTasks(agentID, page)
}

func (t *Tx) CreateTask(in *models.Task) error {
	t.incCall("CreateTask")
	mustOn("OnCreateTask", t.OnCreateTask)
	return t.OnCreateTask(in)
}

func (t *Tx) TaskExists(id any) (ulid.ULID, error) {
	t.incCall("TaskExists")
	mustOn("OnTaskExists", t.OnTaskExists)
	return t.OnTaskExists(id)
}

func (t *Tx) SlugifyTask(title string, agentID ulid.ULID) (string, error) {
	t.incCall("SlugifyTask")
	mustOn("OnSlugifyTask", t.OnSlugifyTask)
	return t.OnSlugifyTask(title, agentID)
}

func (t *Tx) RetrieveTask(id any) (*models.Task, error) {
	t.incCall("RetrieveTask")
	mustOn("OnRetrieveTask", t.OnRetrieveTask)
	return t.OnRetrieveTask(id)
}

func (t *Tx) UpdateTask(in *models.Task) error {
	t.incCall("UpdateTask")
	mustOn("OnUpdateTask", t.OnUpdateTask)
	return t.OnUpdateTask(in)
}

func (t *Tx) DeleteTask(id ulid.ULID) error {
	t.incCall("DeleteTask")
	mustOn("OnDeleteTask", t.OnDeleteTask)
	return t.OnDeleteTask(id)
}

//===========================================================================
// Task Store methods
//===========================================================================

func (s *Store) ListTasks(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error) {
	s.incCall("ListTasks")
	fn, _ := s.takeOn("OnListTasks").(func(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error))
	mustOn("OnListTasks", fn)
	return fn(ctx, agentID, page)
}

func (s *Store) CreateTask(ctx context.Context, in *models.Task) error {
	s.incCall("CreateTask")
	fn, _ := s.takeOn("OnCreateTask").(func(context.Context, *models.Task) error)
	mustOn("OnCreateTask", fn)
	return fn(ctx, in)
}

func (s *Store) CreateCompassAgentTasks(ctx context.Context, in []*models.Task) ([]*models.Task, error) {
	s.incCall("CreateCompassAgentTasks")
	fn, _ := s.takeOn("OnCreateCompassAgentTasks").(func(context.Context, []*models.Task) ([]*models.Task, error))
	mustOn("OnCreateCompassAgentTasks", fn)
	return fn(ctx, in)
}

func (s *Store) TaskExists(ctx context.Context, id any) (ulid.ULID, error) {
	s.incCall("TaskExists")
	fn, _ := s.takeOn("OnTaskExists").(func(context.Context, any) (ulid.ULID, error))
	mustOn("OnTaskExists", fn)
	return fn(ctx, id)
}

func (s *Store) RetrieveTask(ctx context.Context, id any) (*models.Task, error) {
	s.incCall("RetrieveTask")
	fn, _ := s.takeOn("OnRetrieveTask").(func(context.Context, any) (*models.Task, error))
	mustOn("OnRetrieveTask", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateTask(ctx context.Context, in *models.Task) error {
	s.incCall("UpdateTask")
	fn, _ := s.takeOn("OnUpdateTask").(func(context.Context, *models.Task) error)
	mustOn("OnUpdateTask", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteTask(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteTask")
	fn, _ := s.takeOn("OnDeleteTask").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteTask", fn)
	return fn(ctx, id)
}
