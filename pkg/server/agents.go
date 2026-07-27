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
	"go.rtnl.ai/ulid"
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
		// Remove the BAO from the agent if it is present.
		if agent.BAO != nil {
			bao := *agent.BAO
			agent.BAO = nil

			if _, err = tx.CreateAgent(agent); err != nil {
				return err
			}

			bao.AgentID = ulid.NullULID{ULID: agent.ID, Valid: true}
			if _, err = tx.CreateBAO(&bao); err != nil {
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
			htmx.TriggerCreateEvent(c, htmx.HTMXAgent)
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
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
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
	if err = s.store.UpdateAgent(ctx, agent); err != nil {
		return s.ReplyStoreError(err, resource.Agent)
	}

	// Return update trigger event if an HTMX request.
	if htmx.IsHTMXRequest(c) {
		// TODO: Update the agent session.
		htmx.TriggerUpdateEvent(c, htmx.HTMXAgent)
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
	if htmx.TriggerDeleteEvent(c, htmx.HTMXAgent) {
		return
	}

	c.Status(http.StatusNoContent)
	return nil
}
