package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListLLMs(c *gin.Context) {
	ctx, span := Span(c, "api.listLLMs")
	defer span.End()

	out, err := s.fetchLLMList(ctx, c)
	if err != nil {
		if err.err != nil {
			c.Error(err.err)
		}
		c.JSON(err.code, err.reply)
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
	ctx, span := Span(c, "api.listLLMOptions")
	defer span.End()

	out, err := s.fetchLLMList(ctx, c)
	if err != nil {
		if err.err != nil {
			c.Error(err.err)
		}
		c.JSON(err.code, err.reply)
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

func (s *Server) fetchLLMList(ctx context.Context, c *gin.Context) (out *api.LLMList, _ *HTTPError) {
	var (
		err    error
		in     *api.LLMListQuery
		cursor *models.ULIDCursor
		page   *models.LLMPage
	)

	// Parse the URL parameters from the input request
	in = &api.LLMListQuery{}
	if err = c.BindQuery(in); err != nil {
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusBadRequest,
			reply: api.Error("could not parse model list query"),
		}
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusUnprocessableEntity,
			reply: api.Error("could not parse model list query"),
		}
	}

	// Fetch the list of models from the store
	if page, err = s.store.ListLLMs(ctx, cursor); err != nil {
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not list models"),
		}
	}

	// Convert the model page to an API response
	if out, err = api.NewLLMList(page); err != nil {
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not process model list request"),
		}
	}

	return out, nil
}

func (s *Server) CreateLLM(c *gin.Context) {
	ctx, span := Span(c, "api.createLLM")
	defer span.End()

	var (
		err   error
		in    *api.LLM
		model *models.LLM
		out   *api.LLM
	)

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
	ctx, span := Span(c, "api.retrieveLLM")
	defer span.End()

	out, err := s.fetchLLM(ctx, c)
	if err != nil {
		if err.err != nil {
			c.Error(err.err)
		}
		c.JSON(err.code, err.reply)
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
	ctx, span := Span(c, "api.previewLLM")
	defer span.End()

	out, err := s.fetchLLM(ctx, c)
	if err != nil {
		if err.err != nil {
			c.Error(err.err)
		}
		c.JSON(err.code, err.reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/llms/partials/preview.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) fetchLLM(ctx context.Context, c *gin.Context) (out *api.LLM, _ *HTTPError) {
	var (
		err error
		id  ulid.ULID
		llm *models.LLM
	)

	// Parse the model ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		return nil, &HTTPError{
			code:  http.StatusNotFound,
			reply: api.Error("llm not found"),
		}
	}

	// Fetch the model from the store
	if llm, err = s.store.RetrieveLLM(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return nil, &HTTPError{
				code:  http.StatusNotFound,
				reply: api.Error("LLM not found"),
			}
		}

		return nil, &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not retrieve LLM"),
		}
	}

	if modal := c.Query("modal"); modal != "" && modal == "delete" {
		s.DeleteModalView(c, "llm", llm.Name, "/v1/llms/"+llm.ID.String())
		return nil, nil
	}

	if out, err = api.NewLLM(llm); err != nil {
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not process model data"),
		}
	}

	return out, nil
}

func (s *Server) UpdateLLM(c *gin.Context) {
	ctx, span := Span(c, "api.updateLLM")
	defer span.End()

	var (
		err   error
		id    ulid.ULID
		in    *api.LLM
		out   *api.LLM
		model *models.LLM
	)

	// Parse the model ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("model not found"))
		return
	}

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
	ctx, span := Span(c, "api.deleteLLM")
	defer span.End()

	var (
		err error
		id  ulid.ULID
	)

	// Parse the model ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("model not found"))
		return
	}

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
