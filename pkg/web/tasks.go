package web

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/rotationalio/endeavor/pkg/web/htmx"
	"github.com/rotationalio/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListTasks(c *gin.Context) {
	var (
		err          error
		experimentID ulid.ULID
		tasks        []*models.Task
		out          *api.TaskList
	)

	// Parse the experiment ID from the URL parameters
	if experimentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}

	if tasks, err = s.store.ListTasks(c.Request.Context(), experimentID); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list tasks"))
		return
	}

	if out, err = api.NewTaskList(tasks); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process tasks list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/tasks/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateTask(c *gin.Context) {
	var (
		err          error
		in           *api.Task
		experimentID ulid.ULID
		task         *models.Task
		out          *api.Task
	)

	// Parse the experiment ID from the URL parameters
	if experimentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}

	// Bind the request body to the task model
	in = &api.Task{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse task data"))
		return
	}

	// Validate the task input
	if err = in.Validate(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API task to a store model
	if task, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert task data"))
		return
	}
	task.ExperimentID = experimentID

	// Create the task in the store
	if err = s.store.CreateTask(c.Request.Context(), task); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create task"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerCreateEvent(c, htmx.HTMXTask) {
		return
	}

	// Convert the task to the API type
	if out, err = api.NewTask(task); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process task creation request"))
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) GetTask(c *gin.Context) {
	var (
		err  error
		id   ulid.ULID
		task *models.Task
		out  *api.Task
	)

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	modal := c.Query("modal")

	// Get the task from the store
	if task, err = s.store.GetTask(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("task not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve task"))
		return
	}

	if modal != "" && modal == "delete" {
		s.DeleteModalView(c, "task", task.Name, "/v1/tasks/"+id.String())
		return
	}

	// Convert the task to the API type
	if out, err = api.NewTask(task); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process task retrieval request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/tasks/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) UpdateTask(c *gin.Context) {
	var (
		err  error
		id   ulid.ULID
		in   *api.Task
		task *models.Task
		out  *api.Task
	)

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Bind the request body to the task model
	in = &api.Task{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse task data"))
		return
	}

	// ID in the request must match the URL parameter
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate the task input
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API task to a store model
	if task, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert task data"))
		return
	}

	// Update the task in the store
	if err = s.store.UpdateTask(c.Request.Context(), task); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("task not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update task"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerUpdateEvent(c, htmx.HTMXTask) {
		return
	}

	// Convert the task back to the API type
	if out, err = api.NewTask(task); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated task data"))
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteTask(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Delete the task from the store
	if err = s.store.DeleteTask(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("task not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete task"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXTask) {
		return
	}

	c.JSON(http.StatusOK, api.Reply{Success: true})
}
