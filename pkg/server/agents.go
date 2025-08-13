package server

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	dberr "go.rtnl.ai/endeavor/pkg/store/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListAgents(c *gin.Context) {
	var (
		err    error
		in     *api.AgentListQuery
		cursor *models.ULIDCursor
		page   *models.AgentPage
		out    *api.AgentList
	)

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
	if page, err = s.store.ListAgents(c.Request.Context(), cursor); err != nil {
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
		HTMLName: "partials/agents/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateAgent(c *gin.Context) {
	var (
		err   error
		in    *api.Agent
		agent *models.Agent
		out   *api.Agent
	)

	// Bind the request body to the agent model
	in = &api.Agent{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse agent data"))
		return
	}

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
	if err = s.store.CreateAgent(c.Request.Context(), agent); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create agent"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerCreateEvent(c, htmx.HTMXAgent) {
		return
	}

	if out, err = api.NewAgent(agent); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process created agent"))
		return
	}

	c.Negotiate(http.StatusCreated, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/agents/detail.html",
	})
}

func (s *Server) GetAgent(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		agent *models.Agent
		out   *api.Agent
	)

	// Parse the agent ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("agent not found"))
		return
	}

	modal := c.Query("modal")

	// Fetch the agent from the store
	if agent, err = s.store.GetAgent(c.Request.Context(), id); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get agent"))
		return
	}

	if modal != "" && modal == "delete" {
		s.DeleteModalView(c, "agent", agent.Name, "/v1/agents/"+id.String())
		return
	}

	if out, err = api.NewAgent(agent); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process agent data"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/agents/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) UpdateAgent(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		in    *api.Agent
		agent *models.Agent
		out   *api.Agent
	)

	// Parse the agent ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("agent not found"))
		return
	}

	// Bind the request body to the agent model
	in = &api.Agent{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse agent data"))
		return
	}

	// ID in the request must match the URL parameter
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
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

	// Update the agent in the store
	if err = s.store.UpdateAgent(c.Request.Context(), agent); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update agent"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerUpdateEvent(c, htmx.HTMXAgent) {
		return
	}

	if out, err = api.NewAgent(agent); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated agent"))
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteAgent(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse the agent ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("agent not found"))
		return
	}

	// Delete the agent from the store
	if err = s.store.DeleteAgent(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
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
