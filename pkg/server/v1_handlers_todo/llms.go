//go:build legacy_v1

// FIXME: (v2-store) retained v1 llm handlers for future v2 parity.

package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListLLMs(c *gin.Context) {
	var (
		herr *errors.HTTPError
		out  *api.LLMList
	)
	ctx, _, spanEnd := newSpan(c, "api.listLLMs")
	defer func() {
		var e error
		if herr != nil && herr.Err != nil {
			e = herr.Err
		}
		spanEnd("listed LLMs", e)
	}()

	out, herr = s.fetchLLMList(ctx, c)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/registry/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) ListLLMOptions(c *gin.Context) {
	var (
		herr *errors.HTTPError
		out  *api.LLMList
	)
	ctx, _, spanEnd := newSpan(c, "api.listLLMOptions")
	defer func() {
		var e error
		if herr != nil && herr.Err != nil {
			e = herr.Err
		}
		spanEnd("listed LLM options", e)
	}()

	out, herr = s.fetchLLMList(ctx, c)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

	data := scene.New(c).WithAPIData(out)
	if id, err := ulid.Parse(c.Query("llm_id")); err == nil {
		data["SelectedLLMID"] = id.String()
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/llms/partials/options.html",
		HTMLData: data,
	})
}

// ListLLMOptionsForCompass is for the UI only and returns a partial that will display
// all LLMs added to the registry in Compass. The recommended model will have the
// selected attribute set.
func (s *Server) ListLLMOptionsForCompass(c *gin.Context) {
	var (
		herr *errors.HTTPError
		out  *api.LLMList
	)
	ctx, _, spanEnd := newSpan(c, "api.listLLMOptionsForCompass")
	defer func() {
		var e error
		if herr != nil && herr.Err != nil {
			e = herr.Err
		}
		spanEnd("listed LLM options for Compass", e)
	}()

	if !htmx.IsHTMXRequest(c) {
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	out, herr = s.fetchLLMList(ctx, c)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

	data := scene.New(c).WithAPIData(out)

	// If an LLM ID is provided, set the selected LLM ID in the data.
	if id, err := ulid.Parse(c.Query("llm_id")); err == nil {
		data["SelectedLLMID"] = id.String()
	}

	// If a recommended model is provided, set the slug of the recommended model in the data.
	if slug := c.Query("recommended_model"); slug != "" {
		data["RecommendedModel"] = slug
	}

	// If a pane (the tab index of the column displaying experiment data in Compass)
	// is provided, set the field name and select ID in the data.
	if pane := c.Query("pane"); pane != "" {
		data["FieldName"] = "experiments[" + pane + "].experiments[0].llm_id"
		data["Pane"] = pane
	}

	c.HTML(http.StatusOK, "workspace/compass/partials/llm_options.html", data)
}

func (s *Server) fetchLLMList(ctx context.Context, c *gin.Context) (out *api.LLMList, _ *errors.HTTPError) {
	var (
		err    error
		in     *api.LLMListQuery
		cursor *models.ULIDCursor
		page   *models.LLMPage
	)

	// Parse the URL parameters from the input request
	in = &api.LLMListQuery{}
	if err = c.BindQuery(in); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusBadRequest,
			Reply:  api.Error("could not parse model list query"),
		}
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusUnprocessableEntity,
			Reply:  api.Error("could not parse model list query"),
		}
	}

	// Fetch the list of models from the store
	if page, err = s.store.ListLLMs(ctx, cursor); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not list models"),
		}
	}

	// Convert the model page to an API response
	if out, err = api.NewLLMList(page); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not process model list request"),
		}
	}

	return out, nil
}

func (s *Server) CreateLLM(c *gin.Context) {
	var (
		err   error
		in    *api.LLM
		model *models.LLM
		out   *api.LLM
	)
	ctx, _, spanEnd := newSpan(c, "api.createLLM")
	defer func() { spanEnd("created LLM", err) }()

	// Bind the request body to the model
	in = &api.LLM{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse model data"))
		return
	}

	// Validate the model input
	if err = in.Validate(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Create the model in the store
	model = in.Model()
	if err = s.store.CreateLLM(ctx, model); err != nil {
		switch {
		case errors.Is(err, errors.ErrNotFound):
			c.JSON(http.StatusNotFound, api.Error("LLM not found"))
		case errors.Is(err, errors.ErrAlreadyExists):
			c.JSON(http.StatusConflict, api.Error("LLM already exists"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not create LLM"))
		}
		return
	}

	// Convert the LLM info to the API type
	if out, err = api.NewLLM(model); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process model data"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerCreateEvent(c, htmx.HTMXLLM) {
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) RetrieveLLM(c *gin.Context) {
	var (
		hep *errors.HTTPError
		out *api.LLM
	)
	ctx, _, spanEnd := newSpan(c, "api.retrieveLLM")
	defer func() {
		var e error
		if hep != nil && hep.Err != nil {
			e = hep.Err
		}
		spanEnd("retrieved LLM", e)
	}()

	out, hep = s.fetchLLM(ctx, c)
	if hep != nil {
		if hep.Err != nil {
			c.Error(hep.Err)
		}
		c.JSON(hep.Status, hep.Reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/registry/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) PreviewLLM(c *gin.Context) {
	var (
		hep *errors.HTTPError
		out *api.LLM
	)
	ctx, _, spanEnd := newSpan(c, "api.previewLLM")
	defer func() {
		var e error
		if hep != nil && hep.Err != nil {
			e = hep.Err
		}
		spanEnd("previewed LLM", e)
	}()

	out, hep = s.fetchLLM(ctx, c)
	if hep != nil {
		if hep.Err != nil {
			c.Error(hep.Err)
		}
		c.JSON(hep.Status, hep.Reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/llms/partials/preview.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) fetchLLM(ctx context.Context, c *gin.Context) (out *api.LLM, _ *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
		llm *models.LLM
	)

	// Parse the model ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		return nil, &errors.HTTPError{
			Status: http.StatusNotFound,
			Reply:  api.Error("llm not found"),
		}
	}
	trace.SpanFromContext(ctx).SetAttributes(attrs.ULID(resource.Model, id))

	// Fetch the model from the store
	if llm, err = s.store.RetrieveLLM(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return nil, &errors.HTTPError{
				Status: http.StatusNotFound,
				Reply:  api.Error("LLM not found"),
			}
		}

		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not retrieve LLM"),
		}
	}

	if modal := c.Query("modal"); modal != "" && modal == "delete" {
		s.DeleteModalView(c, "llm", llm.Name, "/v1/llms/"+llm.ID.String())
		return nil, nil
	}

	if out, err = api.NewLLM(llm); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not process model data"),
		}
	}

	return out, nil
}

func (s *Server) UpdateLLM(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		in    *api.LLM
		out   *api.LLM
		model *models.LLM
	)
	ctx, span, spanEnd := newSpan(c, "api.updateLLM")
	defer func() { spanEnd("updated LLM", err) }()

	// Parse the model ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("model not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Model, id))

	// Bind the request body to the model input
	in = &api.LLM{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse model data"))
		return
	}

	// ID in the request must match the URL parameter
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate the model input
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Update the model in the store
	model = in.Model()
	if err = s.store.UpdateLLM(ctx, model); err != nil {
		switch {
		case errors.Is(err, errors.ErrNotFound):
			c.JSON(http.StatusNotFound, api.Error("LLM not found"))
		case errors.Is(err, errors.ErrAlreadyExists):
			c.JSON(http.StatusConflict, api.Error("could not update LLM, changes conflict with an existing LLM"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not update LLM"))
		}
		return
	}

	// Convert the LLM info to the API type
	if out, err = api.NewLLM(model); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process model data"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerUpdateEvent(c, htmx.HTMXLLM) {
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteLLM(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.deleteLLM")
	defer func() { spanEnd("deleted LLM", err) }()

	// Parse the model ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("model not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Model, id))

	// Delete the model from the store
	if err = s.store.DeleteLLM(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("model not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete model"))
		return
	}

	if htmx.TriggerDeleteEvent(c, htmx.HTMXLLM) {
		return
	}

	c.JSON(http.StatusOK, api.Reply{Success: true})
}
