package bolt

import (
	"context"
	"errors"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// TODO: Implement TaskTemplate store methods
func (s *Store) GetTaskTemplate(ctx context.Context, id ulid.ULID) (out *models.TaskTemplate, err error) {
	return nil, errors.ErrUnsupported
}

func (s *Store) ListTaskTemplates(ctx context.Context, page *models.ULIDCursor) (out *models.TaskTemplatePage, err error) {
	return nil, errors.ErrUnsupported
}

func (s *Store) CreateTaskTemplate(ctx context.Context, template *models.TaskTemplate) (err error) {
	return errors.ErrUnsupported
}

func (s *Store) UpdateTaskTemplate(ctx context.Context, template *models.TaskTemplate) (err error) {
	return errors.ErrUnsupported
}

func (s *Store) DeleteTaskTemplate(ctx context.Context, id ulid.ULID) (err error) {
	return errors.ErrUnsupported
}
