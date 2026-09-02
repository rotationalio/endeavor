package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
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
			agents []*models.Agent
		)

		in = &api.AgentListQuery{}

		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse agent list query")
		}

		// Set page size for the dashboard template to limit the number of agents displayed.
		if htmlName == agentDashboardTemplate {
			in.PageSize = 5
		}

		if agents, err = s.store.ListAgents(ctx, in.Filter(DefaultListOrder)); err != nil {
			return s.ReplyStoreError(err, resource.Agent)
		}

		out = api.NewAgentList(agents, &in.PageQuery)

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
		in    *api.Agent
		agent *models.Agent
	)

	in = &api.Agent{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse agent data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate agent data")
	}

	if agent, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process agent data")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if agent.BAO != nil {
			// If this agent includes a BAO, create the agent first then update it with
			// the BAO.
			// FIXME: We should be able to create the agent and BAO in one step, but
			// currently we get a foreign key constraint error.

			bao := *agent.BAO
			agent.BAO = nil

			if _, err = tx.CreateAgent(agent); err != nil {
				return err
			}

			agent.BAO = &bao
			if err = tx.UpdateAgent(agent); err != nil {
				return err
			}
		} else {
			if _, err = tx.CreateAgent(agent); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Agent)
	}

	// Telemetry metric
	telemetry.IncrAgentsCounter(ctx, telemetry.UserAttributes(c)...)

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

	c.JSON(http.StatusCreated, api.NewAgent(agent))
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
			id    any
			agent *models.Agent
			out   *api.Agent
		)

		if id, herr = ParseIdentifier(c, "id"); herr != nil {
			return herr
		}

		if agent, err = s.store.RetrieveAgent(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Agent)
		}

		out = api.NewAgent(agent)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.Agent, out.Name, out.URL(true)).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) UpdateAgent(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err   error
		id    any
		in    *api.Agent
		agent *models.Agent
		old   *models.Agent
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if old, err = s.store.RetrieveAgent(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Agent)
	}

	in = &api.Agent{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse agent data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate agent data")
	}

	if agent, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process agent data")
	}

	// Set the ID to the URL id and update the agent in the store.
	agent.SetIdentifier(id)
	agent.BAOID = old.BAOID
	if err = s.store.UpdateAgent(ctx, agent); err != nil {
		return s.ReplyStoreError(err, resource.Agent)
	}

	// Keep dashboard navigation aligned with the updated agent slug.
	s.UpdateAgentSession(c, agent)

	// Return update trigger event if an HTMX request.
	if htmx.IsHTMXRequest(c) {
		if htmx.RedirectOnSlugChange(c, old.Slug, agent.Slug, "/agents/"+agent.Slug) {
			return nil
		}

		htmx.TriggerUpdateEvent(c, resource.Agent)
		return
	}

	c.JSON(http.StatusOK, api.NewAgent(agent))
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

	if err = s.store.DeleteAgent(ctx, id); err != nil {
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
