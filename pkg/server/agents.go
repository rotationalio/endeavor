package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/x/validation"
)

const (
	agentListTemplate      = "workspace/agents/partials/list.html"
	agentDashboardTemplate = "workspace/dashboard/partials/agents.html"
)

func (s *Server) ListAgents(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err    error
			in     *api.AgentListQuery
			out    *api.AgentList
			agents []*api.Agent
		)

		in = &api.AgentListQuery{}

		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse agent list query")
		}

		// Set page size for the dashboard template to limit the number of agents displayed.
		if htmlName == agentDashboardTemplate {
			in.PageSize = 5
		}

		if agents, err = operations.Agent.List(ctx, s.store, in.Filter(DefaultListOrder)); err != nil {
			return s.ReplyStoreError(err, resource.Agent)
		}

		out = &api.AgentList{Page: paging.NewPage(&in.PageQuery), Agents: agents}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) CreateAgent(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err   error
		in    api.AgentCreate
		agent *api.Agent
	)

	if err = c.BindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse agent data")
	}

	if agent, err = operations.Agent.Create(ctx, s.store, in); err != nil {
		return s.agentOperationError(err, "could not validate agent data")
	}

	// Telemetry metric
	telemetry.IncrAgentsCounter(ctx, telemetry.UserAttributes(c)...)

	// Handle HTMX requests
	if htmx.IsHTMXRequest(c) {
		if c.Query("compass") != "" {
			// Persist the new agent on the session so follow-up Compass HTMX calls
			// (e.g. generate tasks, create tasks) can resolve /v1/agents/:id/tasks.
			s.BindStudioSession(c, StudioViewAgent(agent.ID))
			htmx.TriggerCreateEvent(c, resource.Agent)
		} else {
			htmx.Redirect(c, http.StatusSeeOther, "/agents/"+agent.Slug)
		}
		return nil
	}

	c.JSON(http.StatusCreated, agent)
	return nil
}

const (
	agentDetailTemplate = "studio/dashboard/partials/single.html"
	agentEditTemplate   = "studio/dashboard/forms/edit.html"
	agentDeleteTemplate = "components/modals/delete.html"
)

func (s *Server) RetrieveAgent(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err   error
			agent *api.Agent
		)

		agent, err = operations.Agent.Retrieve(ctx, s.store, c.Param("id"))
		if err != nil {
			return s.ReplyStoreError(err, resource.Agent)
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     agent,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.Agent, agent.Name, agent.URL(true)).WithAPIData(agent),
		})

		return nil
	}
}

func (s *Server) UpdateAgent(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         any
		ulidOrSlug string
		old        *api.Agent
		in         api.AgentUpdate
		agent      *api.Agent
		model      *models.Agent
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}
	ulidOrSlug = fmt.Sprint(id)
	if old, err = operations.Agent.Retrieve(ctx, s.store, ulidOrSlug); err != nil {
		return s.ReplyStoreError(err, resource.Agent)
	}

	if err = c.BindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse agent data")
	}

	if c.Request.Method == http.MethodPut {
		agent, err = operations.Agent.Put(ctx, s.store, ulidOrSlug, in)
	} else {
		agent, err = operations.Agent.Patch(ctx, s.store, ulidOrSlug, in)
	}
	if err != nil {
		return s.agentOperationError(err, "could not validate agent data")
	}

	if model, err = agent.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process agent data")
	}
	// Keep dashboard navigation aligned with the updated agent slug.
	s.UpdateAgentSession(c, model)

	// Return update trigger event if an HTMX request.
	if htmx.IsHTMXRequest(c) {
		if htmx.RedirectOnSlugChange(c, old.Slug, agent.Slug, "/agents/"+agent.Slug) {
			return nil
		}
		htmx.TriggerUpdateEvent(c, resource.Agent)
		return nil
	}
	c.JSON(http.StatusOK, agent)
	return nil
}

func (s *Server) DeleteAgent(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = operations.Agent.Delete(ctx, s.store, fmt.Sprint(id)); err != nil {
		return s.ReplyStoreError(err, resource.Agent)
	}

	// Telemetry metric
	telemetry.DecrAgentsCounter(ctx, telemetry.UserAttributes(c)...)

	// Return delete trigger event if an HTMX request.
	if htmx.TriggerDeleteEvent(c, resource.Agent) {
		return
	}

	c.Status(http.StatusNoContent)
	return nil
}

// agentOperationError maps validation failures to 422 and delegates other errors to the standard store error response.
func (s *Server) agentOperationError(err error, message string) *errors.HTTPError {
	var validationErrors validation.Errors
	if errors.As(err, &validationErrors) {
		return api.Error(http.StatusUnprocessableEntity, err, message)
	}
	return s.ReplyStoreError(err, resource.Agent)
}
