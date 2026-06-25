package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func (s *Server) AgentList(c *gin.Context) {
	var err error

	ctx, _, spanEnd := newSpan(c, "api.v2.listAgents")
	defer func() { spanEnd("listed agents", err) }()

	in := &api.AgentListQuery{}
	if !s.BindQuery(c, in, "could not parse agent list query") {
		return
	}

	agents, err := s.storev2.ListAgents(ctx, in.Filter(DefaultListOrder))
	if err != nil {
		s.ReplyStoreError(c, err, "agent already exists", "could not list agents")
		return
	}

	out := api.NewAgentList(agents, &in.PageQuery)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/agents/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) AgentCreate(c *gin.Context) {
	var err error

	ctx, _, spanEnd := newSpan(c, "api.v2.createAgent")
	defer func() { spanEnd("created agent", err) }()

	in := &api.Agent{}
	if !s.BindJSON(c, in, "could not parse agent data") {
		return
	}

	if err = in.Validate(true); err != nil {
		s.ReplyValidationError(c, err)
		return
	}

	agent, err := in.Model()
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process agent data"))
		return
	}

	if err = s.storev2.CreateAgent(ctx, agent); err != nil {
		s.ReplyStoreError(c, err, "agent already exists", "could not create agent")
		return
	}

	// Return create event if an HTMX request.
	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, htmx.HTMXAgent)
		return
	}

	c.JSON(http.StatusCreated, api.NewAgent(agent))
}

func (s *Server) AgentRetrieve(c *gin.Context) {
	var err error

	ctx, _, spanEnd := newSpan(c, "api.v2.retrieveAgent")
	defer func() { spanEnd("retrieved agent", err) }()

	agentID, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	agent, err := s.storev2.RetrieveAgent(ctx, agentID)
	if err != nil {
		s.ReplyStoreError(c, err, "agent already exists", "could not retrieve agent")
		return
	}

	out := api.NewAgent(agent)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/agents/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) AgentUpdate(c *gin.Context) {
	var err error

	ctx, _, spanEnd := newSpan(c, "api.v2.updateAgent")
	defer func() { spanEnd("updated agent", err) }()

	agentID, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	in := &api.Agent{}
	if !s.BindJSON(c, in, "could not parse agent data") {
		return
	}

	if !s.CheckIDMatch(c, agentID, in.ID) {
		return
	}

	if err = in.Validate(false); err != nil {
		s.ReplyValidationError(c, err)
		return
	}

	agent, err := in.Model()
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process agent data"))
		return
	}

	if err = s.storev2.UpdateAgent(ctx, agent); err != nil {
		s.ReplyStoreError(c, err, "agent already exists", "could not update agent")
		return
	}

	// Return update event if an HTMX request.
	if htmx.IsHTMXRequest(c) {
		htmx.TriggerUpdateEvent(c, htmx.HTMXAgent)
		return
	}

	c.JSON(http.StatusOK, api.NewAgent(agent))
}

func (s *Server) AgentDelete(c *gin.Context) {
	var err error

	ctx, _, spanEnd := newSpan(c, "api.v2.deleteAgent")
	defer func() { spanEnd("deleted agent", err) }()

	agentID, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	if err = s.storev2.DeleteAgent(ctx, agentID); err != nil {
		s.ReplyStoreError(c, err, "agent does not exist", "could not delete agent: resource not found")
		return
	}

	// Return delete event if an HTMX request.
	if htmx.TriggerDeleteEvent(c, htmx.HTMXAgent) {
		return
	}

	c.Status(http.StatusNoContent)
}
