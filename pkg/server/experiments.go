package server

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	dberr "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListExperiments(c *gin.Context) {
	var (
		err    error
		taskID ulid.ULID
		page   *models.ExperimentPage
		cursor *models.ULIDCursor
		in     *api.ExperimentListQuery
		out    *api.ExperimentList
	)

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Parse the list query
	in = &api.ExperimentListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse experiment list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of experiments from the store
	if page, err = s.store.ListExperiments(c.Request.Context(), taskID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list experiments"))
		return
	}

	if out, err = api.NewExperimentList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process experiments list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/experiments/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateExperiment(c *gin.Context) {
	var (
		err        error
		taskID     ulid.ULID
		in         *api.Experiment
		experiment *models.Experiment
		out        *api.Experiment
	)

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Bind the request body to the experiment model
	in = &api.Experiment{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse experiment data"))
		return
	}

	if err = in.ValidateCreate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Create the experiment from the request model
	if experiment, err = in.Model(); err != nil {
		c.Error(fmt.Errorf("could not deserialize request into model: %w", err))
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}
	experiment.TaskID = taskID

	// Create the experiment in the store
	var tx txn.Txn
	if tx, err = s.store.Begin(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create experiment"))
		return
	}
	defer tx.Rollback()

	if err = tx.CreateExperiment(c.Request.Context(), experiment); err != nil {
		if errors.Is(err, dberr.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("experiment already exists"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create experiment"))
		return
	}

	// Create the run for the experiment
	if err = s.createExperimentRun(c.Request.Context(), tx, experiment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create run for experiment"))
		return
	}
	tx.Commit()

	// If this is an HTMX request, trigger the experiment created event and redirect to the experiment detail page.
	if htmx.IsHTMXRequest(c) {
		htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+experiment.ID.String())
		return
	}

	// Else, convert the experiment back to the API type
	if out, err = api.NewExperiment(experiment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not serialize experiment"))
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) GetExperiment(c *gin.Context) {
	var (
		err        error
		id         ulid.ULID
		experiment *models.Experiment
		out        *api.Experiment
	)

	// Parse the ID from the URL
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}

	modal := c.Query("modal")

	// Fetch the experiment from the store
	if experiment, err = s.store.GetExperiment(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get experiment"))
		return
	}

	if modal != "" && modal == "delete" {
		s.DeleteModalView(c, "experiment", experiment.Name, "/v1/experiments/"+id.String())
		return
	}

	// Convert the experiment to the API type
	if out, err = api.NewExperiment(experiment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve experiment"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/experiments/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) UpdateExperiment(c *gin.Context) {
	var (
		err        error
		id         ulid.ULID
		in         *api.Experiment
		out        *api.Experiment
		experiment *models.Experiment
		status     enum.ExperimentStatus
	)

	// Parse the ID from the URL
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		fmt.Println("error parsing id", err)
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}

	// Bind the request body to the experiment model
	in = &api.Experiment{}
	if err = c.BindJSON(in); err != nil {
		fmt.Println("error binding json", err)
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse experiment data"))
		return
	}

	// ID in the request body should match the ID in the URL
	if err = checkULIDMatch(in.ID, id); err != nil {
		fmt.Println("error checking ulid match", err)
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	var tx txn.Txn
	if tx, err = s.store.Begin(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update experiment"))
		return
	}
	defer tx.Rollback()

	// Fetch the existing experiment from the store
	if experiment, err = tx.GetExperiment(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
	}
	status = experiment.Status

	// Do the partial update
	if err = in.Update(experiment); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	if err = tx.UpdateExperiment(c.Request.Context(), experiment); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update experiment"))
		return
	}

	// If experiment was changed to ready then create a run for it
	if status != enum.ExperimentStatusReady && experiment.Status == enum.ExperimentStatusReady {
		if err = s.createExperimentRun(c.Request.Context(), tx, experiment); err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				c.JSON(http.StatusNotFound, api.Error("resource not found"))
				return
			}
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not update experiment"))
			return
		}
	}

	tx.Commit()

	// Handle HTMX requests
	if htmx.TriggerUpdateEvent(c, htmx.HTMXExperiment) {
		return
	}

	// Convert the experiment back to the API type
	if out, err = api.NewExperiment(experiment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not serialize experiment"))
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteExperiment(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse the ID from the URL
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}

	if err = s.store.DeleteExperiment(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete experiment"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXExperiment) {
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
