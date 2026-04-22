package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Task Transaction methods
//===========================================================================

func (t *Tx) ListTasks(agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error) {
	mustOn("OnListTasks", t.OnListTasks)
	return t.OnListTasks(agentID, page)
}

func (t *Tx) CreateTask(in *models.Task) error {
	mustOn("OnCreateTask", t.OnCreateTask)
	return t.OnCreateTask(in)
}

func (t *Tx) TaskExists(id any) (ulid.ULID, error) {
	mustOn("OnTaskExists", t.OnTaskExists)
	return t.OnTaskExists(id)
}

func (t *Tx) SlugifyTask(title string, agentID ulid.ULID) (string, error) {
	mustOn("OnSlugifyTask", t.OnSlugifyTask)
	return t.OnSlugifyTask(title, agentID)
}

func (t *Tx) RetrieveTask(id any) (*models.Task, error) {
	mustOn("OnRetrieveTask", t.OnRetrieveTask)
	return t.OnRetrieveTask(id)
}

func (t *Tx) UpdateTask(in *models.Task) error {
	mustOn("OnUpdateTask", t.OnUpdateTask)
	return t.OnUpdateTask(in)
}

func (t *Tx) DeleteTask(id ulid.ULID) error {
	mustOn("OnDeleteTask", t.OnDeleteTask)
	return t.OnDeleteTask(id)
}

//===========================================================================
// Task Store methods
//===========================================================================

func (s *Store) ListTasks(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error) {
	mustOn("OnListTasks", s.OnListTasks)
	return s.OnListTasks(ctx, agentID, page)
}

func (s *Store) CreateTask(ctx context.Context, in *models.Task) error {
	mustOn("OnCreateTask", s.OnCreateTask)
	return s.OnCreateTask(ctx, in)
}

func (s *Store) CreateCompassAgentTasks(ctx context.Context, in []*models.Task) ([]*models.Task, error) {
	mustOn("OnCreateCompassAgentTasks", s.OnCreateCompassAgentTasks)
	return s.OnCreateCompassAgentTasks(ctx, in)
}

func (s *Store) TaskExists(ctx context.Context, id any) (ulid.ULID, error) {
	mustOn("OnTaskExists", s.OnTaskExists)
	return s.OnTaskExists(ctx, id)
}

func (s *Store) RetrieveTask(ctx context.Context, id any) (*models.Task, error) {
	mustOn("OnRetrieveTask", s.OnRetrieveTask)
	return s.OnRetrieveTask(ctx, id)
}

func (s *Store) UpdateTask(ctx context.Context, in *models.Task) error {
	mustOn("OnUpdateTask", s.OnUpdateTask)
	return s.OnUpdateTask(ctx, in)
}

func (s *Store) DeleteTask(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteTask", s.OnDeleteTask)
	return s.OnDeleteTask(ctx, id)
}
