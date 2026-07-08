package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListAgentsV1(c *gin.Context) {
	var (
		err    error
		in     *api.AgentListQuery
		cursor *models.ULIDCursor
		page   *models.AgentPage
		out    *api.AgentList
	)
	ctx, _, spanEnd := newSpan(c, "api.listAgents")
	defer func() { spanEnd("listed agents", err) }()

	// Parse the URL parameters from the input request
	in = &api.AgentListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse agent list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of agents from the store
	if page, err = s.store.ListAgents(ctx, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list agents"))
		return
	}

	// Convert the agent page to an API response
	if out, err = api.NewAgentList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process agent list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/agents/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateAgentV1(c *gin.Context) {
	var (
		err   error
		in    *api.Agent
		agent *models.Agent
		out   *api.Agent
	)
	ctx, _, spanEnd := newSpan(c, "api.createAgent")
	defer func() { spanEnd("created agent", err) }()

	// Bind the request body to the agent model
	in = &api.Agent{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse agent data"))
		return
	}

	// Check if this is a Compass request.
	compassRequest := c.Query("compass") != ""

	// Validate the create request
	if err = in.Validate(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API type to the database model
	if agent = in.ToModel(); agent == nil {
		c.JSON(http.StatusBadRequest, api.Error("invalid agent data"))
		return
	}

	// Create the agent in the store
	if err = s.store.CreateAgent(ctx, agent); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("agent already exists"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create agent"))
		return
	}

	// Telemetry metric
	if telemetry.AgentsCreatedCounter != nil {
		telemetry.AgentsCreatedCounter.Add(ctx, 1, metric.WithAttributeSet(attribute.NewSet(
			telemetry.UserAttributes(c)...,
		)))
	}

	// If this is an HTMX request, redirect to the agent detail page.
	if htmx.IsHTMXRequest(c) {
		if compassRequest {
			// Persist the new agent on the session so follow-up Compass HTMX calls
			// (e.g. generate tasks, create tasks) can resolve /v1/agents/:id/tasks.
			s.BindStudioSession(c, StudioViewAgent(agent.ID))
			htmx.TriggerCreateEvent(c, htmx.HTMXAgent)
		} else {
			htmx.Redirect(c, http.StatusSeeOther, "/agents/"+agent.Slug)
		}
		return
	}

	// Else, convert the agent back to the API type.
	if out, err = api.NewAgent(agent); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process created agent"))
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) RetrieveAgentV1(c *gin.Context) {
	var (
		hep *errors.HTTPError
		out *api.Agent
	)
	ctx, _, spanEnd := newSpan(c, "api.retrieveAgent")
	defer func() {
		var e error
		if hep != nil && hep.Err != nil {
			e = hep.Err
		}
		spanEnd("retrieved agent", e)
	}()

	out, hep = s.retrieveAgent(ctx, c)
	if hep != nil {
		if hep.Err != nil {
			c.Error(hep.Err)
		}
		c.JSON(hep.Status, hep.Reply)
		return
	}

	data := scene.New(c).WithAPIData(out)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/dashboard/partials/single.html",
		HTMLData: data,
	})
}

func (s *Server) EditAgentV1(c *gin.Context) {
	var (
		hep *errors.HTTPError
		out *api.Agent
	)
	ctx, _, spanEnd := newSpan(c, "api.editAgent")
	defer func() {
		var e error
		if hep != nil && hep.Err != nil {
			e = hep.Err
		}
		spanEnd("loaded agent for edit", e)
	}()

	out, hep = s.retrieveAgent(ctx, c)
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
		HTMLName: "studio/dashboard/forms/edit.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) retrieveAgent(ctx context.Context, c *gin.Context) (out *api.Agent, _ *errors.HTTPError) {
	var (
		id    ulid.ULID
		err   error
		agent *models.Agent
	)

	// Parse the agent ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusNotFound,
			Reply:  api.Error("agent not found"),
		}
	}
	trace.SpanFromContext(ctx).SetAttributes(attrs.ULID(resource.Agent, id))

	// Fetch the agent from the store
	if agent, err = s.store.RetrieveAgent(ctx, id); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not retrieve agent"),
		}
	}

	if modal := c.Query("modal"); modal != "" && modal == "delete" {
		s.DeleteModalView(c, "agent", agent.Name, "/v1/agents/"+agent.ID.String())
		return nil, nil
	}

	if out, err = api.NewAgent(agent); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not process agent data"),
		}
	}

	return out, nil
}

func (s *Server) UpdateAgentV1(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		in    *api.Agent
		agent *models.Agent
		out   *api.Agent
	)
	ctx, span, spanEnd := newSpan(c, "api.updateAgent")
	defer func() { spanEnd("updated agent", err) }()

	// Parse the agent ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("agent not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Agent, id))

	// Bind the request body to the agent model
	in = &api.Agent{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse agent data"))
		return
	}

	// Validate the agent update
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API type to the database model
	if agent = in.ToModel(); agent == nil {
		c.JSON(http.StatusBadRequest, api.Error("invalid agent data"))
		return
	}
	agent.ID = id

	// Slug used for the HTMX redirect decision (compare to post-update [models.Agent.Slug]).
	// We prefer the studio [scene.Session] when it already points at this agent so
	// a typical in-page update avoids an extra [store.Store.RetrieveAgent] round trip.
	var prevSlug string
	if prevSlug, err = s.previousAgentSlugBeforeUpdate(c, ctx, id); err != nil {
		switch {
		case errors.Is(err, errors.ErrNotFound):
			c.JSON(http.StatusNotFound, api.Error("agent not found"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not load agent"))
		}
		return
	}

	// Update the agent in the store
	if err = s.store.UpdateAgent(ctx, agent); err != nil {
		switch {
		case errors.Is(err, errors.ErrNotFound):
			c.JSON(http.StatusNotFound, api.Error("agent not found"))
		case errors.Is(err, errors.ErrAlreadyExists):
			c.JSON(http.StatusConflict, api.Error("could not update agent, changes conflict with an existing agent"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not update agent"))
		}
		return
	}

	// Handle HTMX requests: when the shell URL is /agents/<slug>, redirect if the
	// canonical slug changed so the location bar matches; otherwise [htmx.TriggerUpdateEvent]
	// matches [UpdateTask] and avoids a full redirect when only names/descriptions change.
	if htmx.IsHTMXRequest(c) {
		s.UpdateAgentSession(c, agent)
		if agent.Slug == prevSlug {
			if htmx.TriggerUpdateEvent(c, htmx.HTMXAgent) {
				return
			}
		}
		htmx.Redirect(c, http.StatusSeeOther, "/agents/"+agent.Slug)
		return
	}

	if out, err = api.NewAgent(agent); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated agent"))
		return
	}

	c.JSON(http.StatusOK, out)
}

// previousAgentSlugBeforeUpdate returns the agent's current slug before a mutating
// [store.Store.UpdateAgent]. It prefers [scene.GetSession] when the session is already
// bound to this agent (typical studio HTMX) to avoid a [store.Store.RetrieveAgent] read.
func (s *Server) previousAgentSlugBeforeUpdate(c *gin.Context, ctx context.Context, id ulid.ULID) (string, error) {
	if se := scene.GetSession(c); se != nil && se.AgentID != nil && *se.AgentID == id && se.AgentSlug != "" {
		return se.AgentSlug, nil
	}
	a, err := s.store.RetrieveAgent(ctx, id)
	if err != nil {
		return "", err
	}
	return a.Slug, nil
}

func (s *Server) DeleteAgentV1(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.deleteAgent")
	defer func() { spanEnd("deleted agent", err) }()

	// Parse the agent ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("agent not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Agent, id))

	// Delete the agent from the store
	if err = s.store.DeleteAgent(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("agent not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete agent"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXAgent) {
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
