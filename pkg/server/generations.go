package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListGenerationsV1(c *gin.Context) {
	var (
		err          error
		in           *api.GenerationListQuery
		experimentID ulid.ULID
		cursor       *models.ULIDCursor
		page         *models.GenerationPage
		out          *api.GenerationList
	)
	ctx, span, spanEnd := newSpan(c, "api.listGenerations")
	defer func() { spanEnd("listed generations", err) }()

	// Parse the experiment ID from the URL parameters
	if experimentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment run not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Experiment, experimentID))

	// Parse the URL parameters from the input request
	in = &api.GenerationListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse model result list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of model results from the store
	// TODO: need to be able to filter generations by the experiment ID.
	if page, err = s.store.ListGenerations(ctx, experimentID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list model results"))
		return
	}

	// Convert the model result page to an API response
	if out, err = api.NewGenerationList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process model result list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/generations/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) RetrieveGenerationV1(c *gin.Context) {
	var (
		err        error
		id         ulid.ULID
		generation *models.Generation
		out        *api.Generation
	)
	ctx, span, spanEnd := newSpan(c, "api.retrieveGeneration")
	defer func() { spanEnd("retrieved generation", err) }()

	// Parse the generation ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Generation, id))

	// Fetch the generation from the store
	if generation, err = s.store.RetrieveGeneration(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("generation not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get generation"))
		return
	}

	if out, err = api.NewGeneration(generation); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process generation request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/generations/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) UpdateGenerationV1(c *gin.Context) {
	var (
		err        error
		id         ulid.ULID
		in         *api.Generation
		out        *api.Generation
		generation *models.Generation
	)
	ctx, span, spanEnd := newSpan(c, "api.updateGeneration")
	defer func() { spanEnd("updated generation", err) }()

	// Parse the generation ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Generation, id))

	// Bind the request body to the generation input
	in = &api.Generation{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generation data"))
		return
	}

	// ID in the request must match the URL parameter
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate the generation input
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API type to the database model
	if generation, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert generation data"))
		return
	}

	// Update the generation in the store
	if err = s.store.UpdateGeneration(ctx, generation); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("generation not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update generation"))
		return
	}

	// Convert the generation back to the API type
	if out, err = api.NewGeneration(generation); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated generation"))
		return
	}

	c.JSON(http.StatusOK, out)
}

// GenerationMetricsV1 is a front-end only handler that serves the generation
// metrics views. It renders the 'feedback' as HTML controls inside of a form,
// including setting the values of the feedback from the currently logged in
// user. It renders computed metrics in a separate box as number values. If the
// request is not an HTMX request then a Not Acceptable response is returned.
func (s *Server) GenerationMetricsV1(c *gin.Context) {
	var (
		err          error
		tx           txn.Txn
		generationID ulid.ULID
		user         *models.User
		generation   *models.Generation
		experiment   *models.Experiment
		metrics      *models.MetricPage
		feedback     *models.Feedback
		out          *api.MetricList
	)
	ctx, span, spanEnd := newSpan(c, "api.generationMetrics")
	defer func() { spanEnd("retrieved generation metrics", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	// Parse the generation ID from the URL parameters
	if generationID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Generation, generationID))

	// Create a read-write transaction to perform database interactions since a user
	// or feedback may be created in the course of processing the request.
	// TODO: we need foreign-key indexes in Honu to optimize this query
	if tx, err = s.store.Begin(ctx, store.WriteOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not handle generation feedback request"))
		return
	}
	defer tx.Rollback()

	if generation, err = tx.RetrieveGeneration(generationID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("generation not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get generation"))
		return
	}

	// Fetch the experiment to get the task ID ...
	// TODO: we need to be able to join on these fields!
	if experiment, err = tx.RetrieveExperiment(generation.ExperimentID); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list metrics for generation"))
		return
	}

	// Fetch the list of metrics for the specified task
	if metrics, err = tx.ListMetrics(experiment.TaskID, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list metrics for generation"))
		return
	}

	// Convert the metric page to an API response
	if out, err = api.NewMetricList(metrics); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process generation metrics request"))
		return
	}

	// Create the cached user record if it does not exist
	if user, err = s.getOrCreateUser(c, tx); err != nil {
		c.Error(fmt.Errorf("could not identify user for generation metrics request: %w", err))
		c.JSON(http.StatusInternalServerError, api.Error("could not process generation metrics request"))
		return
	}

	// Fetch the feedback for this user and generation
	// NOTE: if feedback does not exist, it is created. The semantics of create feedback
	// must match the semantics of the create feedback API endpoint. It would be better
	// in the future if we could unify this functionality.
	if feedback, err = tx.GenerationFeedback(generationID, user.ID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Create a new feedback object if one does not exist
			feedback = &models.Feedback{
				GenerationID: generationID,
				UserID:       user.ID,
				ExperimentID: ulid.NullULID{ULID: generation.ExperimentID, Valid: true},
				Scores:       make(models.Scores),
			}

			// Create the feedback and review, associated with all related objects.
			if httpErr := ReviewFeedback(tx, feedback); httpErr != nil {
				if httpErr.Err != nil {
					c.Error(httpErr.Err)
				}
				c.JSON(httpErr.Status, httpErr.Reply)
				return
			}

		} else {
			c.Error(fmt.Errorf("could not retrieve user feedback for generation: %w", err))
			c.JSON(http.StatusInternalServerError, api.Error("could not process generation metrics request"))
			return
		}
	}

	// Associate the feedback and generation scores with the metrics
	// Note: do not process metrics if there are no scores
	if len(feedback.Scores) > 0 || len(generation.Scores) > 0 {
		for _, metric := range out.Metrics {
			// Note: A metric is either a feedback or an automated metric, so
			// only one of those lists could have this metric's score
			if score, ok := feedback.Scores[metric.ID]; ok {
				metric.Value = &score
			} else if score, ok := generation.Scores[metric.ID]; ok {
				metric.Value = &score
			}
		}
	}

	// Provide enough context that the form can successfully submit the feedback
	data := scene.New(c).WithAPIData(out)
	data["FeedbackID"] = feedback.ID
	data["GenerationID"] = generation.ID
	data["UserID"] = user.ID

	tx.Commit()
	c.HTML(http.StatusOK, "studio/generations/partials/metrics.html", data)
}
