package server

// APIv2 model routes and handlers (JSON and HTMX HTML negotiation).

import (
	"context"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	workspaceModelListTemplate = "workspace/registry/partials/list.html"
	studioModelOptionsTemplate = "studio/models/partials/options.html"
)

//=============================================================================
// Model Handlers
//=============================================================================

// ListModels returns a paginated list of models. Does not return restricted
// models unless explicitly requested.
func (s *Server) ListModels(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		query *api.ModelListQuery
		out   *api.ModelList
		err   error
	)

	query = &api.ModelListQuery{}
	if err = c.BindQuery(query); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse model list query")
	}

	if out, herr = s.fetchModelList(ctx, query); herr != nil {
		return herr
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: workspaceModelListTemplate,
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// ListModelOptions returns models as an HTML select for experiment forms.
func (s *Server) ListModelOptions(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		query *api.ModelListQuery
		out   *api.ModelList
		herr  *errors.HTTPError
		err   error
	)

	query = &api.ModelListQuery{}
	if err = c.BindQuery(query); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse model list query")
	}

	if out, herr = s.fetchModelList(ctx, query); herr != nil {
		return herr
	}

	data := scene.New(c).WithAPIData(out)
	data["SelectedModelID"] = query.SelectedModelID

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     data,
		HTMLName: studioModelOptionsTemplate,
		HTMLData: data,
	})
	return nil
}

// Loads models, optionally scoped to a parent provider. The provider identifier
// may be a ULID or slug, or nil. Errors returned are wrapped in [errors.HTTPError]
// response so callers may return them directly to the user.
func (s *Server) fetchModelList(ctx context.Context, query *api.ModelListQuery) (*api.ModelList, *errors.HTTPError) {
	var (
		queryFilter *filter.Filter
		err         error
		modelRows   []*models.Model
	)

	var out *api.ModelList
	if err := s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		queryFilter = query.Filter(DefaultListOrder)

		var cursor tidal.Cursor[*models.Model]
		if cursor, err = tx.ListModels(queryFilter); err != nil {
			return err
		}
		defer cursor.CloseRows()
		if modelRows, err = cursor.List(); err != nil {
			return err
		}
		out = api.NewModelList(modelRows, &query.PageQuery)
		return nil
	}); err != nil {
		return nil, s.ReplyStoreError(err, resource.Model)
	}

	return out, nil
}

// RetrieveModel returns a single model by ID.
func (s *Server) RetrieveModel(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
		out *models.Model
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if out, err = s.store.RetrieveModel(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Model)
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     api.NewModel(out),
		HTMLName: "workspace/registry/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(api.NewModel(out)),
	})
	return nil
}

// ListModelEnvironments returns the enabled environments for a given model.
func (s *Server) ListModelEnvironments(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		in           *api.ModelEnvironmentListQuery
		environments []*models.Environment
		releases     []*models.Release
		out          *api.ModelEnvironments
	)

	in = &api.ModelEnvironmentListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse model environment list query")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusBadRequest, err, "invalid model environment list query")
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		var envCursor tidal.Cursor[*models.Environment]
		if envCursor, err = tx.ListModelEnvironments(in.ModelID); err != nil {
			return err
		}
		defer envCursor.CloseRows()

		if environments, err = envCursor.List(); err != nil {
			return err
		}

		var releaseCursor tidal.Cursor[*models.Release]
		if releaseCursor, err = tx.ListModelReleases(in.ModelID, filter.New()); err != nil {
			return err
		}
		defer releaseCursor.CloseRows()

		if releases, err = releaseCursor.List(); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Environment)
	}

	out = api.NewModelEnvironments(environments, releases)
	c.HTML(http.StatusOK, "workspace/registry/partials/environments.html", scene.New(c).WithAPIData(out))
	return nil
}

// RetrieveModelUsage returns model usage data for a given model.
func (s *Server) RetrieveModelUsage(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		id          any
		model       *models.Model
		experiments []*models.Experiment
		tasks       []*models.Task
		out         *api.ModelUsage
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	// Retrieve model usage and experiments in a single transaction.
	out = &api.ModelUsage{}
	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		if model, err = tx.RetrieveModel(id); err != nil {
			return err
		}

		// List experiments for the model
		experimentFilter := filter.Where("model_id", filter.Eq, model.ID).And("usage_id", filter.IsNot, filter.Null)
		if experiments, err = tx.MaterializeExperiments(experimentFilter); err != nil {
			return err
		}

		// Retrieve the usage information for the experiments
		for _, experiment := range experiments {
			// Retrieve usage for the experiment
			var usage *models.Usage
			if usage, err = tx.RetrieveUsage(experiment.UsageID.ULID); err != nil {
				return err
			}
			experiment.Usage = usage
		}

		// Retrieve the taskIDSet for the specified experiments.
		taskIDSet := make(map[ulid.ULID]struct{})
		for _, experiment := range experiments {
			taskIDSet[experiment.TaskID] = struct{}{}
		}

		// Convert the taskIDSet to a list of task IDs.
		taskIDs := make([]ulid.ULID, 0, len(taskIDSet))
		for taskID := range taskIDSet {
			taskIDs = append(taskIDs, taskID)
		}

		if len(taskIDs) > 0 {
			taskFilter := filter.Where("id", filter.In, taskIDs)
			if tasks, err = tx.MaterializeTasks(taskFilter); err != nil {
				return err
			}

			// Count agents and deployed tasks for the frontend
			agents := make(map[ulid.ULID]struct{})
			for _, task := range tasks {
				agents[task.AgentID] = struct{}{}
				if task.Status == enum.TaskStateDeployed {
					out.DeployedCount++
				}
			}
			out.AgentCount = uint32(len(agents))
		}

		// Sort experiments by usage
		// TODO: Can we do the experiment usage retrieval and sorting in a single query?
		sort.Slice(experiments, func(i, j int) bool {
			return experiments[i].Usage.Compare(experiments[j].Usage) > 0
		})

		// Sort tasks by usage
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].Usage.Compare(tasks[j].Usage) > 0
		})

		return nil
	}); err != nil {
		switch e := err.(type) {
		case *errors.HTTPError:
			return e
		default:
			return s.ReplyStoreError(err, resource.ModelUsage)
		}
	}

	out.Usage = api.NewUsage(model.Usage)
	out.Tasks = api.NewTaskList(tasks, nil)
	out.Experiments = api.NewExperimentList(experiments, nil)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/registry/partials/usage.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}
